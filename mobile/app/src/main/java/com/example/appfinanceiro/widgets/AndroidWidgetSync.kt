package com.example.appfinanceiro.widgets

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.AtomicFile
import androidx.work.*
import br.com.sobraai.app.BuildConfig
import com.example.appfinanceiro.core.data.ApiResponseException
import com.example.appfinanceiro.core.network.*
import com.example.appfinanceiro.core.widgets.*
import com.google.firebase.FirebaseApp
import com.google.firebase.FirebaseOptions
import com.google.firebase.messaging.FirebaseMessaging
import com.google.firebase.messaging.FirebaseMessagingService
import com.google.firebase.messaging.RemoteMessage
import kotlinx.coroutines.*
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import org.json.JSONObject
import org.json.JSONArray
import java.io.File
import java.security.KeyStore
import java.security.MessageDigest
import java.util.Calendar
import java.util.UUID
import java.util.concurrent.TimeUnit
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

internal object AndroidWidgetSync {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    internal val stateLock = Any()
    internal var cacheRevision = 0L
    private val refreshLock = Mutex()
    private val authorizationLock = Mutex()
    private var session: String? = null
    private var generation = 0L
    private val api by lazy { WidgetSyncApi(ApiTransport(lazy(::createPlatformHttpClient), ApiConfiguration(BuildConfig.API_BASE_URL))) }
    private fun file(context: Context) = AtomicFile(File(context.noBackupFilesDir, "widget_access.enc"))
    private fun key(): SecretKey {
        val store = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        return store.getKey("sobraai-widget-sync", null) as? SecretKey ?: KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore").apply {
            init(KeyGenParameterSpec.Builder("sobraai-widget-sync", KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT)
                .setBlockModes(KeyProperties.BLOCK_MODE_GCM).setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE).build())
        }.generateKey()
    }
    private fun read(context: Context): JSONObject = try {
        val bytes = file(context).openRead().use { it.readBytes() }
        val cipher = Cipher.getInstance("AES/GCM/NoPadding")
        cipher.init(Cipher.DECRYPT_MODE, key(), GCMParameterSpec(128, bytes.copyOfRange(0, 12)))
        JSONObject(String(cipher.doFinal(bytes.copyOfRange(12, bytes.size)), Charsets.UTF_8))
    } catch (_: Exception) { JSONObject() }
    private fun save(context: Context, state: JSONObject) {
        val cipher = Cipher.getInstance("AES/GCM/NoPadding").apply { init(Cipher.ENCRYPT_MODE, key()) }
        val target = file(context)
        val stream = target.startWrite()
        try { stream.write(cipher.iv + cipher.doFinal(state.toString().toByteArray())); target.finishWrite(stream) }
        catch (error: Exception) { target.failWrite(stream); throw error }
    }
    private fun fingerprint(value: String) = MessageDigest.getInstance("SHA-256").digest(value.toByteArray()).joinToString("") { "%02x".format(it) }
    private fun retire(state: JSONObject) {
        val active = state.optJSONObject("active") ?: return
        val revoked = state.optJSONArray("revoked") ?: JSONArray()
        revoked.put(active.getString("token")); state.put("revoked", revoked); state.remove("active")
    }
    fun authorize(context: Context, token: String?) {
        val app = context.applicationContext
        val request: Long
        synchronized(stateLock) {
            val state = read(app)
            val active = state.optJSONObject("active")
            if (token == session && (token == null && active == null || token != null && active != null &&
                System.currentTimeMillis() - active.optLong("registeredAt") < 86_400_000)) return
            session = token; request = ++generation
            if (token == null || active?.optString("owner") != fingerprint(token)) retire(state)
            save(app, state)
        }
        schedule(app)
        scope.launch {
            authorizationLock.withLock {
                if (synchronized(stateLock) { request != generation }) return@withLock
                drainRevoked(app)
                if (token == null) return@withLock
                try {
                    configureFirebase(app)
                    val registration = synchronized(stateLock) {
                        val state = read(app)
                        val installation = state.optString("installation").ifBlank { UUID.randomUUID().toString().also { state.put("installation", it); save(app, state) } }
                        WidgetRegistration(installation, "android", state.optString("push"))
                    }
                    val grant = api.register(token, registration)
                    synchronized(stateLock) {
                        val state = read(app)
                        if (request != generation) {
                            val revoked = state.optJSONArray("revoked") ?: JSONArray(); revoked.put(grant.token); state.put("revoked", revoked)
                        } else {
                            state.put("active", JSONObject().put("token", grant.token).put("owner", fingerprint(token)).put("registeredAt", System.currentTimeMillis()))
                        }
                        save(app, state)
                    }
                    enqueue(app)
                } catch (cancel: CancellationException) { throw cancel }
                catch (_: Exception) { }
            }
        }
    }
    private suspend fun drainRevoked(context: Context): Boolean {
        val tokens = synchronized(stateLock) { val a = read(context).optJSONArray("revoked") ?: JSONArray(); (0 until a.length()).map(a::getString) }
        var success = true
        for (token in tokens) {
            try { api.revoke(token) }
            catch (error: ApiResponseException) { if (error.statusCode != 401) { success = false; continue } }
            catch (cancel: CancellationException) { throw cancel }
            catch (_: Exception) { success = false; continue }
            synchronized(stateLock) {
                val state = read(context); val previous = state.optJSONArray("revoked") ?: JSONArray()
                state.put("revoked", JSONArray((0 until previous.length()).map(previous::getString).filterNot { it == token })); save(context, state)
            }
        }
        return success
    }
    suspend fun refresh(context: Context): Boolean = refreshLock.withLock {
        val drained = drainRevoked(context)
        val token = synchronized(stateLock) { read(context).optJSONObject("active")?.optString("token") } ?: return@withLock drained
        val revision = synchronized(stateLock) { cacheRevision }
        val calendar = Calendar.getInstance(); val month = calendar.get(Calendar.MONTH) + 1; val year = calendar.get(Calendar.YEAR)
        try {
            val push = synchronized(stateLock) { read(context).optString("push") }
            if (push.isNotBlank()) api.updatePush(token, push)
            val snapshot = api.snapshot(token, month, year)
            require(snapshot.version == 1 && snapshot.status == "ready" && snapshot.belongsTo(month, year))
            synchronized(stateLock) {
                if (read(context).optJSONObject("active")?.optString("token") == token && cacheRevision == revision) AndroidFinanceWidgetStore(context).write(snapshot)
            }
            drained
        } catch (cancel: CancellationException) { throw cancel }
        catch (error: ApiResponseException) {
            if (error.statusCode in listOf(401, 403)) synchronized(stateLock) {
                val state = read(context)
                if (state.optJSONObject("active")?.optString("token") == token) { retire(state); save(context, state); AndroidFinanceWidgetStore(context).write(FinanceWidgetSnapshot()) }
            }
            false
        } catch (_: Exception) { false }
    }
    private fun schedule(context: Context) {
        WorkManager.getInstance(context).enqueueUniquePeriodicWork("widget-recovery", ExistingPeriodicWorkPolicy.KEEP,
            PeriodicWorkRequestBuilder<WidgetRefreshWorker>(30, TimeUnit.MINUTES)
                .setConstraints(Constraints.Builder().setRequiredNetworkType(NetworkType.CONNECTED).build()).build())
    }
    fun enqueue(context: Context) {
        WorkManager.getInstance(context).enqueueUniqueWork("widget-refresh", ExistingWorkPolicy.APPEND_OR_REPLACE,
            OneTimeWorkRequestBuilder<WidgetRefreshWorker>().setConstraints(Constraints.Builder().setRequiredNetworkType(NetworkType.CONNECTED).build())
                .setBackoffCriteria(BackoffPolicy.EXPONENTIAL, 30, TimeUnit.SECONDS).build())
    }
    fun pushChanged(context: Context, token: String) {
        val changed = synchronized(stateLock) {
            val state = read(context)
            if (state.optString("push") == token) false else { state.put("push", token); save(context, state); true }
        }
        if (changed) enqueue(context)
    }
    fun configureFirebase(context: Context) {
        if (BuildConfig.WIDGET_FIREBASE_APPLICATION_ID.isBlank() || BuildConfig.WIDGET_FIREBASE_API_KEY.isBlank() || BuildConfig.WIDGET_FIREBASE_PROJECT_ID.isBlank()) return
        if (FirebaseApp.getApps(context).isEmpty()) FirebaseApp.initializeApp(context, FirebaseOptions.Builder()
            .setApplicationId(BuildConfig.WIDGET_FIREBASE_APPLICATION_ID).setApiKey(BuildConfig.WIDGET_FIREBASE_API_KEY)
            .setProjectId(BuildConfig.WIDGET_FIREBASE_PROJECT_ID).setGcmSenderId(BuildConfig.WIDGET_FIREBASE_SENDER_ID).build())
        FirebaseMessaging.getInstance().token.addOnSuccessListener { pushChanged(context, it) }
    }
}

class WidgetRefreshWorker(context: Context, parameters: WorkerParameters) : CoroutineWorker(context, parameters) {
    override suspend fun doWork(): Result = if (AndroidWidgetSync.refresh(applicationContext)) Result.success() else Result.retry()
}

class WidgetMessagingService : FirebaseMessagingService() {
    override fun onNewToken(token: String) { AndroidWidgetSync.pushChanged(applicationContext, token) }
    override fun onMessageReceived(message: RemoteMessage) { if (message.data["type"] == "widget_refresh") AndroidWidgetSync.enqueue(applicationContext) }
}

class WidgetSyncApplication : android.app.Application() {
    override fun onCreate() {
        super.onCreate()
        runCatching { AndroidWidgetSync.configureFirebase(this) }
    }
}

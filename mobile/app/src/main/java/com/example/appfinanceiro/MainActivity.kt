package com.example.appfinanceiro

import android.os.Bundle
import androidx.activity.compose.setContent
import androidx.core.splashscreen.SplashScreen.Companion.installSplashScreen
import androidx.fragment.app.FragmentActivity
import androidx.lifecycle.lifecycleScope
import br.com.sobraai.app.BuildConfig
import br.com.sobraai.ui.AppController
import br.com.sobraai.ui.AppRoute
import br.com.sobraai.ui.SobraAiApp
import br.com.sobraai.ui.runtime.UiServices
import com.example.appfinanceiro.core.data.*
import com.example.appfinanceiro.core.network.*
import com.example.appfinanceiro.core.security.PlayIntegrityProtection
import com.example.appfinanceiro.platform.*
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.launch

/** Android host: native services and system lifecycle only. All application screens are common. */
class MainActivity : FragmentActivity() {
    private lateinit var controller: AppController
    private lateinit var native: AndroidNativeFeatures
    private var playCheckout: AndroidPlayPremiumCheckout? = null
    private var windowActive = false
    private val fileClient = lazy(::createPlatformHttpClient)
    override fun onCreate(savedInstanceState: Bundle?) {
        installSplashScreen()
        super.onCreate(savedInstanceState)
        PlayIntegrityProtection.initialize(applicationContext)
        val session = SessionManager(this)
        val auth = AuthRepository()
        val finance = FinanceRepository()
        native = AndroidNativeFeatures(this)
        controller = AppController(auth::login, session, AndroidBiometrics(this), lifecycleScope,
            premiumRequest = finance::getPremiumAccess,
            canRevealUnlockedSession = { windowActive })
        val billing = AndroidApiClient.premiumBilling
        if (!BuildConfig.USE_HOSTED_PREMIUM_CHECKOUT) {
            val play = AndroidPlayPremiumCheckout(this, billing)
            playCheckout = play
            lifecycleScope.launch {
                val route = controller.state.map { it.route }.distinctUntilChanged()
                combine(session.token, controller.foregroundRevision, route) { token, _, currentRoute ->
                    token.takeIf { currentRoute == AppRoute.Home }
                }.collectLatest { token ->
                    if (token == null || !windowActive) return@collectLatest
                    try {
                        if (play.restore(token)) controller.refreshPremiumAccess()
                    } catch (canceled: CancellationException) {
                        throw canceled
                    } catch (_: Exception) {
                        // A foreground retry and provider notifications can recover the purchase.
                    }
                }
            }
        }
        val services = UiServices(session, finance, auth,
            KtorFinanceFiles(fileClient, ApiConfiguration(BuildConfig.API_BASE_URL)), native, controller, native, BuildConfig.API_BASE_URL,
            installationHint = "Atualize ou instale o app pela Google Play.", updates = AndroidAppUpdates(native), patrimony = AndroidApiClient.patrimony,
            investmentCategories = AndroidApiClient.patrimony,
            premiumBilling = billing, playPremiumCheckout = playCheckout)
        setContent { SobraAiApp(services) }
    }
    override fun onResume() {
        super.onResume()
        windowActive = true
        if (::controller.isInitialized) controller.enterForeground()
    }
    override fun onPause() {
        windowActive = false
        super.onPause()
    }
    override fun onStop() {
        if (::native.isInitialized && !native.externalInteraction) {
            native.cancelInteractions()
            controller.enterBackground()
        }
        super.onStop()
    }
    override fun onDestroy() {
        playCheckout?.close()
        if (::native.isInitialized) native.cancelInteractions()
        if (fileClient.isInitialized()) fileClient.value.close()
        super.onDestroy()
    }
}

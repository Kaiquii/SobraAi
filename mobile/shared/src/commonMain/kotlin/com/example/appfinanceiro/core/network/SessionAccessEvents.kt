package com.example.appfinanceiro.core.network

import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.asSharedFlow

object SessionAccessEvents {
    private val _accessRevoked = MutableSharedFlow<String>(extraBufferCapacity = 1)
    val accessRevoked: SharedFlow<String> = _accessRevoked.asSharedFlow()
    private val _premiumRequired = MutableSharedFlow<Unit>(extraBufferCapacity = 1)
    val premiumRequired: SharedFlow<Unit> = _premiumRequired.asSharedFlow()

    fun notifyAccessRevoked(message: String) {
        _accessRevoked.tryEmit(message)
    }

    fun reportForbidden(details: ApiErrorDetails) {
        val message = details.message
        when {
            details.code == "premium_required" -> _premiumRequired.tryEmit(Unit)
            message?.contains("Acesso revogado", ignoreCase = true) == true -> notifyAccessRevoked(message)
        }
    }
}

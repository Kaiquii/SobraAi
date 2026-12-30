@file:OptIn(kotlinx.cinterop.ExperimentalForeignApi::class)

package br.com.sobraai.ui

import com.example.appfinanceiro.core.widgets.FinanceWidgetSnapshot
import com.example.appfinanceiro.core.widgets.FinanceWidgetStore
import platform.Foundation.NSNotificationCenter

internal class IosFinanceWidgetStore : FinanceWidgetStore {
    override fun authorize(sessionToken: String?) {
        NSNotificationCenter.defaultCenter.postNotificationName("SobraAiWidgetAuthorization", sessionToken)
    }

    override fun write(snapshot: FinanceWidgetSnapshot) {
        NSNotificationCenter.defaultCenter.postNotificationName("SobraAiWidgetSnapshot", snapshot.encode())
    }
}

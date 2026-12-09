package com.example.appfinanceiro.core.designsystem.components

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.AccountBalanceWallet
import androidx.compose.material.icons.filled.Star
import androidx.compose.material3.Icon
import androidx.compose.material3.Surface
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import com.example.appfinanceiro.core.designsystem.theme.PrimaryBlue

@Composable
fun PatrimonyAccessButton(onClick: () -> Unit, modifier: Modifier = Modifier, showPremiumIndicator: Boolean = false) {
    Surface(onClick = onClick, modifier = modifier.semantics { role = Role.Button },
        shape = RoundedCornerShape(16.dp), color = PrimaryBlue, contentColor = Color.White,
        shadowElevation = 4.dp) {
        Box(Modifier.size(48.dp), contentAlignment = Alignment.Center) {
            val description = if (showPremiumIndicator) "Abrir patrimônio, recurso Premium" else "Abrir patrimônio"
            Icon(Icons.Default.AccountBalanceWallet, description, Modifier.size(24.dp))
            if (showPremiumIndicator) {
                Icon(Icons.Default.Star, null, Modifier.align(Alignment.TopEnd).padding(4.dp).size(9.dp))
            }
        }
    }
}

package br.com.sobraai.ui.runtime

import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.union

fun notificationInsets(safeArea: WindowInsets, bottomBarHeightPx: Int): WindowInsets =
    safeArea.union(WindowInsets(bottom = bottomBarHeightPx.coerceAtLeast(0)))

package br.com.sobraai.ui

import com.example.appfinanceiro.core.network.PremiumAccess
import kotlin.test.Test
import kotlin.test.assertEquals

class PremiumNavigationTest {
    @Test fun premiumIndicatorOnlyAppearsAfterConfirmingFreeAccess() {
        val cases = listOf(
            PremiumAccessState.Checking to false,
            PremiumAccessState.Unavailable to false,
            PremiumAccessState.Verified(PremiumAccess(false, "free")) to true,
            PremiumAccessState.Verified(PremiumAccess(true, "subscription")) to false,
            PremiumAccessState.Verified(PremiumAccess(true, "courtesy")) to false,
            PremiumAccessState.Verified(PremiumAccess(true, "admin")) to false
        )
        for ((access, expected) in cases) {
            assertEquals(expected, access.showPremiumIndicator, access.toString())
        }
    }

    @Test fun unpaidAndUnverifiedSessionsKeepTheDailyScreensAndHideExclusiveData() {
        for (access in listOf(PremiumAccessState.Checking, PremiumAccessState.Unavailable,
            PremiumAccessState.Verified(PremiumAccess(false, "free")))) {
            for (screen in listOf(Screen.Home, Screen.Expenses, Screen.Profile, Screen.PremiumSubscription)) {
                assertEquals(screen, visibleScreen(screen, Screen.Home, access))
            }
            assertEquals(Screen.Home, visibleScreen(Screen.Reports, Screen.Profile, access))
            assertEquals(Screen.Home, visibleScreen(Screen.Commitments, Screen.Reports, access))
            assertEquals(Screen.Profile, visibleScreen(Screen.Patrimony, Screen.Profile, access))
            assertEquals(Screen.Home, visibleScreen(Screen.Assistant, Screen.Home, access))
        }
    }

    @Test fun accessCardIdentifiesAdminAndCourtesyWithoutShowingTheFreeOffer() {
        val admin = PremiumAccess(true, "admin")
        assertEquals("Acesso de administrador", admin.accessTitle)
        assertEquals("Sua conta tem acesso a todos os recursos do SobraAí, incluindo o Premium.", admin.accessDescription)
        assertEquals("Cortesia permanente", PremiumAccess(true, "courtesy").accessTitle)
        assertEquals("Assinatura Premium", PremiumAccess(true, "subscription").accessTitle)
        assertEquals("Plano gratuito", PremiumAccess(false, "free").accessTitle)
        assertEquals(false, PremiumAccessState.Verified(admin).showPremiumIndicator)
    }

    @Test fun allVerifiedAccessSourcesCanOpenExclusiveScreens() {
        for (source in listOf("subscription", "courtesy", "admin")) {
            val access = PremiumAccessState.Verified(PremiumAccess(true, source))
            for (screen in listOf(Screen.Reports, Screen.Commitments, Screen.Patrimony, Screen.Assistant)) {
                assertEquals(screen, visibleScreen(screen, Screen.Home, access))
            }
        }
    }
}

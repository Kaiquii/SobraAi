import type { BillingOverview, CheckoutAttempt, CheckoutResult, PremiumAccess, PremiumPlanId } from "@/features/premium/types/premium";
import type { PremiumOrigin } from "@/features/premium/utils/premiumNavigation";
import { apiClient } from "@/lib/api";

export const premiumApi = {
  async getAccess() {
    const { data } = await apiClient.get<PremiumAccess>("/api/premium/access", { timeout: 12_000 });
    return data;
  },
  async getBilling(signal: AbortSignal) {
    const { data } = await apiClient.get<BillingOverview>("/api/premium/billing", { signal, timeout: 12_000 });
    return data;
  },
  async startCheckout(plan: PremiumPlanId, origin: PremiumOrigin, openAssistant: boolean, channel: "web" | "pwa") {
    const { data } = await apiClient.post<CheckoutAttempt>("/api/premium/checkout", {
      plan, origin, open_assistant: openAssistant, channel,
    }, { timeout: 35_000 });
    return data;
  },
  async resumeCheckout(id: string, origin: PremiumOrigin, openAssistant: boolean, channel: "web" | "pwa") {
    const { data } = await apiClient.post<CheckoutAttempt>(`/api/premium/checkout/${encodeURIComponent(id)}/resume`, {
      origin, open_assistant: openAssistant, channel,
    }, { timeout: 12_000 });
    return data;
  },
  async getCheckout(id: string, signal: AbortSignal) {
    const { data } = await apiClient.get<CheckoutResult>(`/api/premium/checkout/${encodeURIComponent(id)}`, { signal, timeout: 12_000 });
    return data;
  },
  async cancelCheckout(id: string) {
    const { data } = await apiClient.post<CheckoutResult>(`/api/premium/checkout/${encodeURIComponent(id)}/cancel`, undefined, { timeout: 15_000 });
    return data;
  },
};

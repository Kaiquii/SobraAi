import type { PremiumOrigin } from "@/features/premium/utils/premiumNavigation";

export type PremiumPlanId = "monthly" | "yearly";

export type PremiumAccess = {
  has_access: boolean;
  source: "free" | "admin" | "courtesy" | "subscription";
  courtesy_active: boolean;
  subscription: {
    plan: PremiumPlanId;
    status: string;
    provider: string;
    paid_from: string | null;
    paid_until: string | null;
  } | null;
};

export type PremiumPlan = {
  id: PremiumPlanId;
  amount_cents: number;
  months: number;
  currency: "BRL";
};

export type CheckoutAttempt = {
  id: string;
  plan: PremiumPlanId;
  origin: PremiumOrigin;
  open_assistant: boolean;
  channel: "web" | "pwa";
  status: "creating" | "pending" | "active" | "paused" | "canceled" | "failed";
  checkout_url?: string;
};

export type CheckoutResult = {
  checkout: CheckoutAttempt;
  access: PremiumAccess;
  state: "pending" | "confirmed" | "canceled" | "failed" | "rejected" | "refunded" | "charged_back";
};

export type BillingOverview = {
  access: PremiumAccess;
  available: boolean;
  checkout: CheckoutAttempt | null;
  plans: PremiumPlan[];
};

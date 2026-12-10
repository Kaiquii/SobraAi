"use client";

import { ArrowRight, LockKeyhole } from "lucide-react";
import Link from "next/link";
import { useRef, useState } from "react";

import { PageHeader } from "@/components/layout/page-header";
import { Alert } from "@/components/ui/alert";
import { Button, buttonClassName } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { premiumApi } from "@/features/premium/api/premiumApi";
import { PremiumBenefits } from "@/features/premium/components/PremiumBenefits";
import { useBillingOverview } from "@/features/premium/hooks/useBillingOverview";
import type { PremiumPlanId } from "@/features/premium/types/premium";
import { hostedCheckoutHref, premiumOriginHref, premiumReturnHref, type PremiumOrigin } from "@/features/premium/utils/premiumNavigation";
import { getApiErrorStatus } from "@/lib/api-errors";
import { getBrowserAuthSessionEpoch } from "@/lib/auth-cookie";
import { formatMoney } from "@/lib/formatters";
import { cn } from "@/lib/utils";

const planNames: Record<PremiumPlanId, string> = { monthly: "Mensal", yearly: "Anual" };

function checkoutChannel() {
  const appleNavigator = window.navigator as Navigator & { standalone?: boolean };
  return window.matchMedia("(display-mode: standalone)").matches || appleNavigator.standalone === true ? "pwa" : "web";
}

export function PremiumPlansView({ origin, openAssistant }: { origin: PremiumOrigin; openAssistant: boolean }) {
  const { overview, error, refresh } = useBillingOverview();
  const requestPending = useRef(false);
  const [submitting, setSubmitting] = useState<PremiumPlanId | null>(null);
  const [checkoutError, setCheckoutError] = useState<string | null>(null);
  const [blockedCheckoutHref, setBlockedCheckoutHref] = useState<string | null>(null);
  const current = overview?.checkout;
  const hasAccess = overview?.access.has_access;
  const subscription = overview?.access.subscription;
  const playPurchaseOpen = subscription?.provider === "google_play" && ["pending", "active", "paused", "grace_period"].includes(subscription.status);
  const canPurchase = overview?.available && !hasAccess &&
    !playPurchaseOpen && current?.status !== "creating" && current?.status !== "active" && current?.status !== "paused";
  const monthlyPlan = overview?.plans.find((plan) => plan.id === "monthly" && plan.months === 1);

  async function startCheckout(plan: PremiumPlanId) {
    if (requestPending.current) return;
    requestPending.current = true;
    setSubmitting(plan);
    setCheckoutError(null);
    setBlockedCheckoutHref(null);
    const epoch = getBrowserAuthSessionEpoch();
    let checkoutTab: Window | null = null;
    try {
      // Reserve the tab during the click, before the API request loses user activation.
      checkoutTab = window.open("about:blank", "_blank");
      if (checkoutTab) checkoutTab.opener = null;

      const checkout = await premiumApi.startCheckout(plan, origin, openAssistant, checkoutChannel());
      if (epoch !== getBrowserAuthSessionEpoch()) {
        checkoutTab?.close();
        return;
      }
      const hostedHref = checkout.status === "pending" ? hostedCheckoutHref(checkout.checkout_url) : null;
      const destination = hostedHref ?? premiumReturnHref(checkout.id);
      if (!checkoutTab) {
        setBlockedCheckoutHref(destination);
      } else if (!checkoutTab.closed) {
        checkoutTab.location.replace(new URL(destination, window.location.origin).href);
      }
    } catch (failure) {
      checkoutTab?.close();
      if (epoch !== getBrowserAuthSessionEpoch()) return;
      if (getApiErrorStatus(failure) === 409) {
        setCheckoutError("Confira Minha assinatura antes de escolher outro plano.");
      } else {
        setCheckoutError("Não foi possível abrir a compra. Confira o estado antes de tentar novamente.");
      }
      refresh();
    } finally {
      requestPending.current = false;
      setSubmitting(null);
    }
  }

  return (
    <div className="mx-auto grid max-w-4xl gap-4">
      <div className="hidden sm:block">
        <PageHeader title="Planos Premium" backHref={premiumOriginHref(origin, openAssistant)} />
      </div>

      {error ? <Alert variant="error" className="flex flex-wrap items-center justify-between gap-2">Não foi possível consultar os planos.<Button variant="secondary" onClick={refresh}>Tentar novamente</Button></Alert> : null}
      {!error && !overview ? <p role="status" className="text-sm text-slate-600 dark:text-slate-300">Carregando planos…</p> : null}
      {checkoutError ? <Alert variant="error">{checkoutError}</Alert> : null}
      {blockedCheckoutHref && !hasAccess ? (
        <Alert className="flex flex-wrap items-center justify-between gap-2">
          O navegador bloqueou a abertura automática do checkout.
          <a
            className={buttonClassName({ variant: "secondary" })}
            href={blockedCheckoutHref}
            target="_blank"
            rel="noopener noreferrer"
            onClick={() => setBlockedCheckoutHref(null)}
          >
            Abrir checkout em nova guia
          </a>
        </Alert>
      ) : null}
      {overview && !hasAccess && !overview.available ? <Alert>As assinaturas estão temporariamente indisponíveis.</Alert> : null}
      {hasAccess ? <Alert variant="success">Sua conta já tem acesso Premium.</Alert> : null}
      {playPurchaseOpen && !hasAccess ? <Alert>Confira sua assinatura no Google Play antes de iniciar outra compra.</Alert> : null}
      {current?.status === "creating" ? (
        <Alert className="flex flex-wrap items-center justify-between gap-2">
          O Mercado Pago está preparando a página de pagamento.
          <Link className={buttonClassName({ variant: "secondary" })} href={premiumReturnHref(current.id)}>Consultar checkout</Link>
        </Alert>
      ) : null}

      {overview && !hasAccess && overview.plans.length > 0 ? (
        <section aria-label="Escolha do plano" className="grid gap-4">
          <p id="premium-payment-terms" className="flex items-start gap-2 text-sm leading-relaxed text-slate-600 dark:text-slate-300">
            <LockKeyhole aria-hidden="true" className="mt-0.5 shrink-0 text-violet-700 dark:text-violet-300" size={17} />
            <span>O pagamento abre em uma nova guia do Mercado Pago. A renovação é automática e pode ser cancelada em Minha assinatura.</span>
          </p>
          <div className="grid gap-4 sm:grid-cols-2">
            {overview.plans.map((plan) => {
              const name = planNames[plan.id];
              const isAnnual = plan.id === "yearly" && plan.months === 12;
              const savingsCents = isAnnual && monthlyPlan?.currency === plan.currency
                ? monthlyPlan.amount_cents * plan.months - plan.amount_cents
                : 0;
              const priceId = `premium-price-${plan.id}`;
              return (
                <Card key={plan.id} className={cn("flex min-w-0 flex-col gap-4 p-5 sm:p-6", savingsCents > 0 && "ring-1 ring-violet-500/45 dark:ring-violet-400/50")}>
                  <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
                    <h3 className="font-semibold text-slate-950 dark:text-slate-50">{name}</h3>
                    {savingsCents > 0 ? (
                      <span className="rounded-full bg-violet-100 px-2.5 py-1 text-xs font-semibold text-violet-800 dark:bg-violet-500/15 dark:text-violet-200">
                        Economize {formatMoney(savingsCents / 100)}
                      </span>
                    ) : null}
                  </div>
                  <div className="flex-1">
                    <p id={priceId} className="flex flex-wrap items-baseline gap-x-2 font-semibold text-slate-950 dark:text-slate-50">
                      <span className="text-3xl tabular-nums">{formatMoney(plan.amount_cents / 100)}</span>{" "}
                      <span className="text-sm font-medium text-slate-600 dark:text-slate-300">
                        {plan.months === 1 ? "por mês" : isAnnual ? "por ano" : `a cada ${plan.months} meses`}
                      </span>
                    </p>
                    {savingsCents > 0 ? <p className="mt-2 text-sm text-slate-600 dark:text-slate-300">Comparado com 12 pagamentos mensais.</p> : null}
                  </div>
                  {canPurchase ? (
                    <Button
                      aria-describedby={`${priceId} premium-payment-terms`}
                      disabled={submitting !== null}
                      onClick={() => void startCheckout(plan.id)}
                    >
                      {submitting === plan.id ? "Abrindo Mercado Pago…" : `Assinar plano ${name.toLowerCase()}`}
                      <ArrowRight aria-hidden="true" size={16} />
                    </Button>
                  ) : null}
                </Card>
              );
            })}
          </div>
        </section>
      ) : null}

      {canPurchase && overview?.plans.length === 0 ? <Alert>Nenhum plano está disponível no momento.</Alert> : null}

      {overview && !hasAccess ? <PremiumBenefits /> : null}

      <Link className={buttonClassName({ className: "justify-self-start", variant: "secondary" })} href="/premium/minha-assinatura">Minha assinatura</Link>
    </div>
  );
}

"use client";

import { ArrowRight, Check, Diamond, LockKeyhole } from "lucide-react";
import Link from "next/link";
import { useRef, useState } from "react";

import { PageHeader } from "@/components/layout/page-header";
import { Alert } from "@/components/ui/alert";
import { Button, buttonClassName } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { premiumApi } from "@/features/premium/api/premiumApi";
import { useBillingOverview } from "@/features/premium/hooks/useBillingOverview";
import type { CheckoutAttempt, PremiumPlanId } from "@/features/premium/types/premium";
import { hostedCheckoutHref, premiumOriginHref, premiumReturnHref, type PremiumOrigin } from "@/features/premium/utils/premiumNavigation";
import { getApiErrorStatus } from "@/lib/api-errors";
import { getBrowserAuthSessionEpoch } from "@/lib/auth-cookie";
import { formatMoney } from "@/lib/formatters";
import { cn } from "@/lib/utils";

const benefits = ["Relatórios e exportações", "Projeção de compromissos parcelados", "Patrimônio, FGTS e investimentos", "Assistente de IA"];
const planNames: Record<PremiumPlanId, string> = { monthly: "Mensal", yearly: "Anual" };

function checkoutChannel() {
  const appleNavigator = window.navigator as Navigator & { standalone?: boolean };
  return window.matchMedia("(display-mode: standalone)").matches || appleNavigator.standalone === true ? "pwa" : "web";
}

export function PremiumPlansView({ origin, openAssistant }: { origin: PremiumOrigin; openAssistant: boolean }) {
  const { overview, error, refresh } = useBillingOverview();
  const requestPending = useRef(false);
  const [submitting, setSubmitting] = useState<PremiumPlanId | "resume" | null>(null);
  const [checkoutError, setCheckoutError] = useState<string | null>(null);
  const current = overview?.checkout;
  const hasAccess = overview?.access.has_access;
  const canPurchase = overview?.available && !hasAccess &&
    (!current || current.status === "canceled" || current.status === "failed");
  const monthlyPlan = overview?.plans.find((plan) => plan.id === "monthly" && plan.months === 1);

  async function navigateToCheckout(
    action: () => Promise<CheckoutAttempt>,
    operation: PremiumPlanId | "resume",
    continueOnProvider: boolean,
  ) {
    if (requestPending.current) return;
    requestPending.current = true;
    setSubmitting(operation);
    setCheckoutError(null);
    const epoch = getBrowserAuthSessionEpoch();
    try {
      const checkout = await action();
      if (epoch !== getBrowserAuthSessionEpoch()) return;
      const href = continueOnProvider && checkout.status === "pending" ? hostedCheckoutHref(checkout.checkout_url) : null;
      window.location.assign(href ?? premiumReturnHref(checkout.id));
    } catch (failure) {
      if (epoch !== getBrowserAuthSessionEpoch()) return;
      if (getApiErrorStatus(failure) === 409) {
        setCheckoutError("Já existe uma compra ou uma assinatura associada à conta. Confira o estado antes de tentar novamente.");
      } else {
        setCheckoutError("Não foi possível abrir a compra. Confira o estado antes de tentar novamente.");
      }
      refresh();
    } finally {
      requestPending.current = false;
      setSubmitting(null);
    }
  }

  function startCheckout(plan: PremiumPlanId) {
    return navigateToCheckout(() => premiumApi.startCheckout(plan, origin, openAssistant, checkoutChannel()), plan, true);
  }

  function resumeCheckout(id: string, continueOnProvider: boolean) {
    return navigateToCheckout(() => premiumApi.resumeCheckout(id, origin, openAssistant, checkoutChannel()), "resume", continueOnProvider);
  }

  const pendingCheckout = current?.status === "creating" || current?.status === "pending";
  const resume = current && hostedCheckoutHref(current.checkout_url);

  return (
    <div className="mx-auto grid max-w-4xl gap-4">
      <div className="hidden sm:block">
        <PageHeader title="Planos Premium" backHref={premiumOriginHref(origin, openAssistant)} />
      </div>

      {error ? <Alert variant="error" className="flex flex-wrap items-center justify-between gap-2">Não foi possível consultar os planos.<Button variant="secondary" onClick={refresh}>Tentar novamente</Button></Alert> : null}
      {!error && !overview ? <p role="status" className="text-sm text-slate-600 dark:text-slate-300">Carregando planos…</p> : null}
      {checkoutError ? <Alert variant="error">{checkoutError}</Alert> : null}
      {overview && !hasAccess && !overview.available ? <Alert>As assinaturas estão temporariamente indisponíveis.</Alert> : null}
      {hasAccess ? <Alert variant="success">Sua conta já tem acesso Premium.</Alert> : null}
      {pendingCheckout && current ? <Alert className="flex flex-wrap items-center justify-between gap-2">
        <div>
          <p className="font-semibold">Compra em andamento</p>
          <p>{current.status === "creating" ? "O Mercado Pago está preparando a página de pagamento." : "O Mercado Pago ainda não confirmou o pagamento."}</p>
        </div>
        <div className="flex flex-wrap gap-2">
          {resume && overview?.available ? (
            <Button disabled={submitting !== null} onClick={() => void resumeCheckout(current.id, true)}>Continuar no Mercado Pago</Button>
          ) : null}
          <Button variant="secondary" disabled={submitting !== null} onClick={() => void resumeCheckout(current.id, false)}>Consultar compra</Button>
        </div>
      </Alert> : null}

      {overview && !hasAccess && overview.plans.length > 0 ? (
        <section aria-label="Escolha do plano" className="grid gap-4">
          <p id="premium-payment-terms" className="flex items-start gap-2 text-sm leading-relaxed text-slate-600 dark:text-slate-300">
            <LockKeyhole aria-hidden="true" className="mt-0.5 shrink-0 text-violet-700 dark:text-violet-300" size={17} />
            <span>Pagamento pelo Mercado Pago. A renovação é automática e pode ser cancelada em Minha assinatura.</span>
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

      {!hasAccess ? (
        <Card className="grid gap-3 p-5 sm:p-6">
          <h2 className="flex items-center gap-2 font-semibold"><Diamond aria-hidden="true" className="text-violet-600 dark:text-violet-300" size={19} />Incluído nos dois planos</h2>
          <ul className="grid gap-2 sm:grid-cols-2">
            {benefits.map((benefit) => <li key={benefit} className="flex items-start gap-2 text-sm text-slate-700 dark:text-slate-300"><Check aria-hidden="true" className="mt-0.5 shrink-0 text-emerald-600 dark:text-emerald-400" size={15} />{benefit}</li>)}
          </ul>
        </Card>
      ) : null}

      <Link className={buttonClassName({ className: "justify-self-start", variant: "secondary" })} href="/premium/minha-assinatura">Minha assinatura</Link>
    </div>
  );
}

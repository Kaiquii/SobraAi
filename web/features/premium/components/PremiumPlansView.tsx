"use client";

import { Check, Diamond } from "lucide-react";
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

const benefits = ["Relatórios e exportações", "Projeção de compromissos parcelados", "Patrimônio, FGTS e investimentos", "Assistente de IA"];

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
  const canPurchase = overview?.available && !overview.access.has_access &&
    (!current || current.status === "canceled" || current.status === "failed");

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
      <PageHeader title="Planos Premium" backHref={premiumOriginHref(origin, openAssistant)} />

      <Card className="grid gap-4 p-5 sm:p-6">
        <h2 className="flex items-center gap-2 font-semibold"><Diamond aria-hidden="true" className="text-violet-600 dark:text-violet-300" size={19} />Incluído nos dois planos</h2>
        <ul className="grid gap-2 sm:grid-cols-2">
          {benefits.map((benefit) => <li key={benefit} className="flex items-start gap-2 text-sm text-slate-700 dark:text-slate-300"><Check aria-hidden="true" className="mt-0.5 shrink-0 text-emerald-600 dark:text-emerald-400" size={15} />{benefit}</li>)}
        </ul>
      </Card>

      {error ? <Alert variant="error" className="flex flex-wrap items-center justify-between gap-2">Não foi possível consultar os planos.<Button variant="secondary" onClick={refresh}>Tentar novamente</Button></Alert> : null}
      {!error && !overview ? <p role="status" className="text-sm text-slate-600 dark:text-slate-300">Carregando planos…</p> : null}
      {checkoutError ? <Alert variant="error">{checkoutError}</Alert> : null}
      {overview && !overview.available ? <Alert>O checkout está temporariamente indisponível.</Alert> : null}
      {overview?.access.has_access ? <Alert variant="success">Sua conta já tem acesso Premium.</Alert> : null}
      {pendingCheckout && current ? <Alert className="flex flex-wrap items-center justify-between gap-2">
        {current.status === "creating" ? "Aguardando a criação do checkout." : "Você tem uma compra pendente."}
        <div className="flex flex-wrap gap-2">
          {resume && overview?.available ? (
            <Button disabled={submitting !== null} onClick={() => void resumeCheckout(current.id, true)}>Continuar no Mercado Pago</Button>
          ) : null}
          <Button variant="secondary" disabled={submitting !== null} onClick={() => void resumeCheckout(current.id, false)}>Consultar compra</Button>
        </div>
      </Alert> : null}

      {overview ? (
        <div className="grid gap-3 sm:grid-cols-2">
          {overview.plans.map((plan) => {
            const name = plan.id === "monthly" ? "Mensal" : "Anual";
            const price = new Intl.NumberFormat("pt-BR", { style: "currency", currency: plan.currency }).format(plan.amount_cents / 100);
            return (
              <Card key={plan.id} className="grid gap-3 p-5 sm:p-6">
                <h2 className="font-semibold">{name}</h2>
                <p className="text-2xl font-semibold">{price} <span className="text-sm font-medium text-slate-600 dark:text-slate-300">{plan.months === 1 ? "por mês" : "por ano"}</span></p>
                <p className="text-sm text-slate-600 dark:text-slate-300">Renovação automática. O Mercado Pago processa a cobrança.</p>
                {canPurchase ? <Button disabled={submitting !== null} onClick={() => void startCheckout(plan.id)}>{submitting === plan.id ? "Abrindo checkout…" : `Assinar plano ${name.toLowerCase()}`}</Button> : null}
              </Card>
            );
          })}
        </div>
      ) : null}

      <Link className={buttonClassName({ className: "justify-self-start", variant: "secondary" })} href="/premium/minha-assinatura">Minha assinatura</Link>
    </div>
  );
}

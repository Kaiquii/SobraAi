"use client";

import { ArrowRight, ShieldCheck } from "lucide-react";
import Link from "next/link";
import { useRef, useState } from "react";

import { PageHeader } from "@/components/layout/page-header";
import { Alert } from "@/components/ui/alert";
import { Button, buttonClassName } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { ConfirmationDialog } from "@/components/ui/confirmation-dialog";
import { premiumApi } from "@/features/premium/api/premiumApi";
import { PremiumBenefits } from "@/features/premium/components/PremiumBenefits";
import { useBillingOverview } from "@/features/premium/hooks/useBillingOverview";
import { usePremiumAccessStore } from "@/features/premium/store/usePremiumAccessStore";
import { premiumPlansHref, premiumReturnHref } from "@/features/premium/utils/premiumNavigation";
import { getBrowserAuthSessionEpoch } from "@/lib/auth-cookie";

const accessLabels = {
  free: "Plano gratuito",
  courtesy: "Cortesia permanente",
  admin: "Acesso de administrador",
  subscription: "Assinatura Premium",
};
const subscriptionLabels = new Map([
  ["active", "Ativa"], ["paused", "Pausada"], ["grace_period", "Em período de tolerância"], ["expired", "Encerrada"],
  ["canceled", "Renovação cancelada"], ["rejected", "Pagamento recusado"], ["past_due", "Pagamento em atraso"],
  ["refunded", "Pagamento estornado"], ["charged_back", "Pagamento em contestação"], ["disputed", "Pagamento em contestação"],
]);

export function PremiumSubscriptionView() {
  const { overview, error, refresh } = useBillingOverview();
  const busy = useRef(false);
  const [confirming, setConfirming] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [actionError, setActionError] = useState(false);
  const [canceled, setCanceled] = useState(false);
  const access = overview?.access;
  const subscription = access?.subscription;
  const googlePlay = subscription?.provider === "google_play";
  const hasSubscriptionDetails = subscription && subscription.status !== "pending" &&
    (subscription.status !== "canceled" || Boolean(subscription.paid_until));
  const checkout = overview?.checkout;
  const isAdmin = access?.source === "admin";
  const canChoosePlan = overview?.available && !access?.has_access &&
    checkout?.status !== "creating" && checkout?.status !== "active" && checkout?.status !== "paused";
  const canCancel = overview?.available && checkout && ["active", "paused"].includes(checkout.status);
  const canCheckStatus = checkout && (checkout.status === "creating" || (checkout.status === "active" && !subscription?.paid_until));

  async function cancelRenewal() {
    if (busy.current || !canCancel) return;
    busy.current = true;
    setSubmitting(true);
    setActionError(false);
    const epoch = getBrowserAuthSessionEpoch();
    try {
      const result = await premiumApi.cancelCheckout(checkout.id);
      if (epoch !== getBrowserAuthSessionEpoch()) return;
      usePremiumAccessStore.getState().accept(result.access, epoch);
      setCanceled(true);
      setConfirming(false);
      refresh();
    } catch {
      if (epoch === getBrowserAuthSessionEpoch()) setActionError(true);
    } finally {
      busy.current = false;
      setSubmitting(false);
    }
  }

  return (
    <div className="mx-auto grid max-w-3xl gap-4">
      <div className="hidden sm:block">
        <PageHeader title="Minha assinatura" backHref="/perfil" />
      </div>
      {error ? <Alert variant="error" className="flex flex-wrap items-center justify-between gap-2">Não foi possível consultar seu acesso.<Button variant="secondary" onClick={refresh}>Tentar novamente</Button></Alert> : null}
      {!overview && !error ? <p role="status" className="text-sm text-slate-600 dark:text-slate-300">Consultando seu acesso…</p> : null}
      {canceled ? <Alert variant="success">Recorrência cancelada. Períodos já pagos continuam válidos.</Alert> : null}
      {access ? (
        <Card className="grid gap-4 p-5 sm:p-6">
          <div className="flex items-start gap-3">
            {isAdmin ? (
              <span className="grid size-10 shrink-0 place-items-center rounded-md bg-amber-100 text-amber-800 dark:bg-amber-500/15 dark:text-amber-300">
                <ShieldCheck aria-hidden="true" size={21} />
              </span>
            ) : null}
            <div>
              <h2 className="font-semibold text-slate-950 dark:text-slate-50">{accessLabels[access.source]}</h2>
              {isAdmin ? <p className="mt-1 text-sm leading-relaxed text-slate-600 dark:text-slate-300">Sua conta tem acesso a todos os recursos do SobraAí, incluindo o Premium.</p> : null}
              {access.source === "courtesy" ? <p className="mt-1 text-sm leading-relaxed text-slate-600 dark:text-slate-300">Sua cortesia libera todos os recursos Premium.</p> : null}
            </div>
          </div>
          {subscription && hasSubscriptionDetails ? <dl className="grid grid-cols-2 gap-3 border-t border-slate-200 pt-4 text-sm dark:border-slate-800">
            <div><dt className="text-slate-600 dark:text-slate-300">Plano</dt><dd className="font-semibold">{subscription.plan === "monthly" ? "Mensal" : "Anual"}</dd></div>
            <div><dt className="text-slate-600 dark:text-slate-300">Status</dt><dd className="font-semibold">{subscriptionLabels.get(subscription.status) ?? subscription.status}</dd></div>
            <div><dt className="text-slate-600 dark:text-slate-300">Canal de cobrança</dt><dd className="font-semibold">{googlePlay ? "Google Play" : subscription.provider === "mercado_pago" ? "Mercado Pago" : subscription.provider}</dd></div>
            <div><dt className="text-slate-600 dark:text-slate-300">Fim do período pago</dt><dd className="font-semibold">{subscription.paid_until ? (
              <time dateTime={subscription.paid_until}>{new Intl.DateTimeFormat("pt-BR", { dateStyle: "short", timeStyle: "short" }).format(new Date(subscription.paid_until))}</time>
            ) : "Sem período pago"}</dd></div>
          </dl> : null}

          {checkout?.status === "creating" ? <Alert>O Mercado Pago ainda está confirmando a criação do checkout.</Alert> : null}
          {hasSubscriptionDetails && !googlePlay && !overview?.available ? <Alert>O gerenciamento da assinatura está temporariamente indisponível.</Alert> : null}
          {googlePlay && subscription.status !== "expired" ? (
            <a className={buttonClassName({ variant: "secondary" })} href="https://play.google.com/store/account/subscriptions?sku=premium&package=br.com.sobraai.app">Gerenciar no Google Play</a>
          ) : null}
          {canCheckStatus || canCancel || !access.has_access ? <div className="flex flex-wrap gap-2">
            {canCheckStatus ? <Link className={buttonClassName({ variant: "secondary" })} href={premiumReturnHref(checkout.id)}>Consultar checkout</Link> : null}
            {canCancel ? <Button variant="secondary" onClick={() => { setActionError(false); setConfirming(true); }}>Cancelar renovação</Button> : null}
            {!access.has_access ? (
              <Link
                className={buttonClassName({ className: "w-full sm:w-auto", variant: canChoosePlan ? "primary" : "secondary" })}
                href={premiumPlansHref("profile")}
              >
                Ver planos e preços
                <ArrowRight aria-hidden="true" size={16} />
              </Link>
            ) : null}
          </div> : null}
        </Card>
      ) : null}
      {access && !access.has_access ? <PremiumBenefits /> : null}
      <ConfirmationDialog
        nativeModal
        isOpen={confirming}
        isSubmitting={submitting}
        title="Cancelar no Mercado Pago?"
        description="A renovação será encerrada. Se houver um período já pago, você mantém o acesso Premium até o fim desse período."
        confirmLabel="Confirmar cancelamento"
        cancelLabel="Manter assinatura"
        onConfirm={() => void cancelRenewal()}
        onClose={() => setConfirming(false)}
      >
        {actionError ? <Alert variant="error">Não foi possível confirmar o cancelamento. Confira sua conexão e tente novamente.</Alert> : null}
      </ConfirmationDialog>
    </div>
  );
}

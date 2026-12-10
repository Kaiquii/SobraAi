"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";

import { PageHeader } from "@/components/layout/page-header";
import { Alert } from "@/components/ui/alert";
import { Button, buttonClassName } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { useAuthStore } from "@/features/auth/store/useAuthStore";
import { premiumApi } from "@/features/premium/api/premiumApi";
import { usePremiumAccessStore } from "@/features/premium/store/usePremiumAccessStore";
import type { CheckoutResult } from "@/features/premium/types/premium";
import { parsePremiumOrigin, premiumLoginHref, premiumOriginHref, premiumPlansHref } from "@/features/premium/utils/premiumNavigation";
import { getApiErrorStatus } from "@/lib/api-errors";
import { getBrowserAuthSessionEpoch } from "@/lib/auth-cookie";

const stateMessages: Record<CheckoutResult["state"], string> = {
  pending: "O Mercado Pago ainda não confirmou o pagamento. Você pode voltar à área de origem e consultar a compra mais tarde.",
  confirmed: "Pagamento confirmado. Abrindo sua tela de origem…",
  canceled: "Este checkout foi encerrado.",
  failed: "Não foi possível concluir a compra.",
  rejected: "O pagamento foi recusado pelo Mercado Pago. Consulte Minha assinatura para acompanhar a cobrança.",
  refunded: "O pagamento foi estornado.",
  charged_back: "O pagamento está em contestação.",
};

export function PremiumReturnView({ checkoutId }: { checkoutId: string | null }) {
  const router = useRouter();
  const [result, setResult] = useState<CheckoutResult | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [revision, setRevision] = useState(0);
  const [notFound, setNotFound] = useState(false);

  useEffect(() => {
    if (!checkoutId) return;
    const id = checkoutId;
    const controller = new AbortController();
    const epoch = getBrowserAuthSessionEpoch();
    const isCurrent = () => !controller.signal.aborted && epoch === getBrowserAuthSessionEpoch();
    let timer: number | undefined;
    let polls = 0;

    async function checkStatus() {
      try {
        const response = await premiumApi.getCheckout(id, controller.signal);
        if (!isCurrent()) return;
        setResult(response);
        usePremiumAccessStore.getState().accept(response.access, epoch);
        if (response.state === "confirmed") {
          router.replace(premiumOriginHref(response.checkout.origin, response.checkout.open_assistant));
        } else if (response.state === "pending" && ++polls < 12) {
          timer = window.setTimeout(() => void checkStatus(), 5_000);
        }
      } catch (failure) {
        if (!isCurrent()) return;
        const status = getApiErrorStatus(failure);
        if (status === 401) {
          useAuthStore.getState().logout();
          router.replace(premiumLoginHref(id));
          return;
        }
        setNotFound(status === 404);
        setError(status === 404 ? "Esta compra não foi encontrada na conta atual." : "Não foi possível consultar a compra. Tente novamente.");
      }
    }
    void checkStatus();

    return () => {
      controller.abort();
      window.clearTimeout(timer);
    };
  }, [checkoutId, revision, router]);

  function retry() {
    setError(null);
    setNotFound(false);
    setRevision((value) => value + 1);
  }

  function switchAccount() {
    if (!checkoutId) return;
    useAuthStore.getState().logout();
    router.replace(premiumLoginHref(checkoutId));
  }

  const origin = result && premiumOriginHref(result.checkout.origin, result.checkout.open_assistant);
  const isOpenCheckout = result?.state === "pending" && result.checkout.status === "pending";

  return (
    <div className="mx-auto grid max-w-3xl gap-4">
      <PageHeader title="Retorno do checkout" />
      <Card className="grid gap-4 p-5 sm:p-6">
        {!checkoutId ? <Alert variant="error">O identificador da compra está ausente ou inválido.</Alert> : null}
        {error ? <Alert variant="error">{error}</Alert> : null}
        {result && !error ? <Alert variant={result.state === "confirmed" ? "success" : "info"}>{isOpenCheckout ? "Sua assinatura ainda não foi concluída. Você pode voltar aos planos quando quiser." : stateMessages[result.state]}</Alert> : null}
        {checkoutId && !result && !error ? <p role="status" className="text-sm text-slate-600 dark:text-slate-300">Consultando a compra…</p> : null}
        <div className="flex flex-wrap gap-2">
          {origin ? <Link className={buttonClassName({})} href={origin}>Voltar à tela de origem</Link> : null}
          {checkoutId && !notFound && (error || result?.state === "pending" || result?.state === "rejected") ? (
            <Button variant="secondary" onClick={retry}>Consultar novamente</Button>
          ) : null}
          {result && !error && (isOpenCheckout || result.state === "failed" || result.state === "canceled") ? (
            <Link className={buttonClassName({ variant: "secondary" })} href={premiumPlansHref(parsePremiumOrigin(result.checkout.origin), result.checkout.open_assistant)}>Ver planos Premium</Link>
          ) : null}
          {notFound ? <Button variant="secondary" onClick={switchAccount}>Entrar com outra conta</Button> : null}
          <Link className={buttonClassName({ variant: "secondary" })} href="/premium/minha-assinatura">Minha assinatura</Link>
        </div>
      </Card>
    </div>
  );
}

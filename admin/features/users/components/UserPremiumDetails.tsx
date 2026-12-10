import { Crown } from "lucide-react";
import type { ReactNode } from "react";

import { LoadErrorState } from "@/components/ui/LoadErrorState";
import type { PremiumAccess, PremiumDetailsState } from "@/features/users/types/user";
import { formatUserLastActiveAt } from "@/features/users/utils/userFormatters";

const accessSources: Record<PremiumAccess["source"], string> = {
  admin: "Administrador",
  courtesy: "Cortesia permanente",
  subscription: "Assinatura",
  free: "Gratuito",
};

const subscriptionStatuses = new Map([
  ["active", "Ativa"],
  ["pending", "Pendente"],
  ["paused", "Pausada"],
  ["grace_period", "Em período de tolerância"],
  ["canceled", "Cancelada"],
  ["expired", "Expirada"],
  ["past_due", "Pagamento em atraso"],
  ["refunded", "Estornada"],
  ["disputed", "Em contestação"],
]);

const providers = new Map([
  ["google_play", "Google Play"],
  ["mercado_pago", "Mercado Pago"],
  ["mercadopago", "Mercado Pago"],
  ["asaas", "Asaas"],
]);

function PremiumField({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="min-w-0">
      <dt className="text-xs font-medium text-slate-600 dark:text-slate-400">{label}</dt>
      <dd className="mt-0.5 text-sm font-semibold break-words text-slate-950 dark:text-white">{children}</dd>
    </div>
  );
}

export function UserPremiumDetails({
  details,
  onRetry,
}: {
  details: PremiumDetailsState | null;
  onRetry: () => void;
}) {
  const access = details?.status === "loaded" ? details.access : null;
  const subscription = access?.subscription;

  return (
    <section aria-label="Acesso Premium" className="mt-3 rounded-2xl border border-slate-200 bg-slate-50/70 p-4 dark:border-slate-700 dark:bg-slate-950/45">
      <h3 className="flex items-center gap-2 text-sm font-bold text-slate-950 dark:text-white">
        <Crown className="size-4 shrink-0 text-violet-700 dark:text-violet-300" aria-hidden="true" />
        Acesso Premium
      </h3>

      {details?.status === "error" ? (
        <LoadErrorState
          className="mt-3 min-h-0 p-3"
          title="Acesso Premium indisponível"
          description={details.message}
          onRetry={onRetry}
        />
      ) : access ? (
        <>
          <dl className="mt-3 grid grid-cols-2 gap-x-4 gap-y-2">
            <PremiumField label="Origem do acesso">{accessSources[access.source]}</PremiumField>
            <PremiumField label="Status do Premium">{access.has_access ? "Ativo" : "Inativo"}</PremiumField>
          </dl>

          {subscription && (
            <dl aria-label="Assinatura" className="mt-3 grid grid-cols-2 gap-x-4 gap-y-2 border-t border-slate-200 pt-3 dark:border-slate-800">
              <PremiumField label="Plano da assinatura">{subscription.plan === "monthly" ? "Mensal" : "Anual"}</PremiumField>
              <PremiumField label="Status da assinatura">{subscriptionStatuses.get(subscription.status) ?? subscription.status}</PremiumField>
              <PremiumField label="Canal de cobrança">{providers.get(subscription.provider) ?? subscription.provider}</PremiumField>
              <PremiumField label="Fim do período pago">
                {subscription.paid_until ? (
                  <time dateTime={subscription.paid_until}>{formatUserLastActiveAt(subscription.paid_until)}</time>
                ) : "Sem período pago"}
              </PremiumField>
            </dl>
          )}
        </>
      ) : (
        <p role="status" className="mt-3 text-sm text-slate-600 dark:text-slate-400">
          Consultando acesso Premium…
        </p>
      )}
    </section>
  );
}

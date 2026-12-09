"use client";

import { Diamond } from "lucide-react";
import Link from "next/link";
import type { ReactNode } from "react";

import { Alert } from "@/components/ui/alert";
import { Button, buttonClassName } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { ModalPanel } from "@/components/ui/modal-panel";
import { usePremiumAccess } from "@/features/premium/store/usePremiumAccessStore";
import { premiumPlansHref, type PremiumOrigin } from "@/features/premium/utils/premiumNavigation";

const features = {
  reports: { title: "Relatórios", description: "Veja gastos por categoria, comparativos, gráficos e exporte seus relatórios." },
  installments: { title: "Compromissos parcelados", description: "Veja quanto dos próximos meses já está comprometido com parcelas." },
  patrimony: { title: "Patrimônio", description: "Acompanhe seu FGTS e gerencie seus investimentos." },
  assistant: { title: "Assistente de IA", description: "Converse com o Assistente para entender suas finanças e organizar seus gastos." },
};

export function PremiumGate({ feature, origin, children, onClose }: {
  feature: keyof typeof features;
  origin: PremiumOrigin;
  children: ReactNode;
  onClose?: () => void;
}) {
  const { access, error, check } = usePremiumAccess();
  if (access?.has_access) return children;

  const { title, description } = features[feature];
  const plansHref = premiumPlansHref(origin, feature === "assistant");
  const content = error ? (
    <div className="grid gap-3">
      <Alert variant="error">Não foi possível consultar o acesso Premium.</Alert>
      <Button variant="secondary" className="justify-self-start" onClick={() => void check()}>Tentar novamente</Button>
    </div>
  ) : access ? (
    <div className="grid gap-4">
      <p className="text-sm text-slate-600 dark:text-slate-300">{description}</p>
      {onClose ? (
        // Replace the modal's history entry so its dismissal cannot undo this navigation.
        <Button className="justify-self-start" onClick={() => window.location.replace(plansHref)}>Ver planos Premium</Button>
      ) : (
        <Link className={buttonClassName({ className: "justify-self-start" })} href={plansHref}>Ver planos Premium</Link>
      )}
    </div>
  ) : (
    <p role="status" className="text-sm text-slate-600 dark:text-slate-300">Consultando acesso Premium…</p>
  );

  if (onClose) {
    return <ModalPanel title={title} onClose={onClose} icon={<Diamond aria-hidden="true" size={18} />}><div className="p-4">{content}</div></ModalPanel>;
  }
  return (
    <Card className="mx-auto grid max-w-3xl gap-3 p-5 sm:p-7">
      <h1 className="flex items-center gap-2 text-xl font-semibold"><Diamond aria-hidden="true" className="text-violet-600 dark:text-violet-300" size={20} />{title}</h1>
      {content}
    </Card>
  );
}

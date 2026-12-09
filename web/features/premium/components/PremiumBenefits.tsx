import { CalendarDays, ChartPie, Diamond, Sparkles, Wallet } from "lucide-react";

import { Card } from "@/components/ui/card";

export const premiumBenefits = {
  reports: {
    icon: ChartPie,
    title: "Relatórios e exportações",
    areaTitle: "Relatórios",
    description: "Veja onde mais gasta, compare períodos e exporte seus relatórios.",
  },
  installments: {
    icon: CalendarDays,
    title: "Compromissos parcelados",
    areaTitle: "Compromissos parcelados",
    description: "Saiba quanto do orçamento dos próximos meses já está comprometido com parcelas.",
  },
  patrimony: {
    icon: Wallet,
    title: "Patrimônio",
    areaTitle: "Patrimônio",
    description: "Acompanhe seu FGTS e seus investimentos no mesmo lugar.",
  },
  assistant: {
    icon: Sparkles,
    title: "Assistente de IA",
    areaTitle: "Assistente de IA",
    description: "Tire dúvidas sobre suas finanças e organize seus gastos em uma conversa.",
  },
};

export function PremiumBenefits() {
  return (
    <Card className="grid gap-4 p-5 ring-1 ring-violet-500/25 sm:p-6 dark:ring-violet-400/35">
      <h2 className="flex items-center gap-2.5 text-lg font-semibold text-slate-950 dark:text-slate-50">
        <Diamond aria-hidden="true" className="shrink-0 text-violet-700 dark:text-violet-300" size={22} />
        O que o Premium libera
      </h2>
      <ul className="grid gap-3 sm:grid-cols-2">
        {Object.values(premiumBenefits).map(({ icon: Icon, title, description }) => (
          <li key={title} className="flex items-start gap-3 rounded-md bg-slate-50 p-3 dark:bg-slate-900">
            <span className="grid size-9 shrink-0 place-items-center rounded-md bg-violet-100 text-violet-800 dark:bg-violet-500/15 dark:text-violet-300">
              <Icon aria-hidden="true" size={19} />
            </span>
            <div className="min-w-0">
              <h3 className="text-sm font-semibold text-slate-950 dark:text-slate-50">{title}</h3>
              <p className="mt-1 text-sm leading-relaxed text-slate-600 dark:text-slate-300">{description}</p>
            </div>
          </li>
        ))}
      </ul>
    </Card>
  );
}

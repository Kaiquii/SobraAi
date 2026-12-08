import { ReportsView } from "@/features/reports/components/ReportsView";
import { PremiumGate } from "@/features/premium/components/PremiumGate";

export default function RelatoriosPage() {
  return <PremiumGate feature="reports" origin="reports"><ReportsView /></PremiumGate>;
}

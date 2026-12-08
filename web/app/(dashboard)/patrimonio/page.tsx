import { PatrimonyView } from "@/features/patrimony/components/PatrimonyView";
import { PremiumGate } from "@/features/premium/components/PremiumGate";

export default function PatrimonyPage() {
  return <PremiumGate feature="patrimony" origin="patrimony"><PatrimonyView /></PremiumGate>;
}

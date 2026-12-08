import { PremiumPlansView } from "@/features/premium/components/PremiumPlansView";
import { parsePremiumOrigin } from "@/features/premium/utils/premiumNavigation";

export default async function PremiumPlansPage({ searchParams }: {
  searchParams: Promise<{ origem?: string | string[]; assistente?: string | string[] }>;
}) {
  const params = await searchParams;
  return <PremiumPlansView origin={parsePremiumOrigin(params.origem)} openAssistant={params.assistente === "1"} />;
}

import { PremiumReturnView } from "@/features/premium/components/PremiumReturnView";
import { parseCheckoutId } from "@/features/premium/utils/premiumNavigation";

export default async function PremiumReturnPage({ searchParams }: {
  searchParams: Promise<{ compra?: string | string[] }>;
}) {
  const { compra } = await searchParams;
  const id = parseCheckoutId(compra);
  return <PremiumReturnView checkoutId={id} key={id ?? "invalid"} />;
}

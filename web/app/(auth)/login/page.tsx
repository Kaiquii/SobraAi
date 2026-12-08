import { LoginShell } from "@/features/auth/components/LoginShell";
import { LoginForm } from "@/features/auth/components/LoginForm";
import { parseCheckoutId } from "@/features/premium/utils/premiumNavigation";

export default async function LoginPage({ searchParams }: { searchParams: Promise<{ compra?: string | string[] }> }) {
  const { compra } = await searchParams;
  return (
    <LoginShell
      description="Entre para acompanhar saldo, despesas, salário e relatórios em um só lugar."
      title="Acesse seu painel financeiro."
    >
      <LoginForm checkoutId={parseCheckoutId(compra)} />
    </LoginShell>
  );
}

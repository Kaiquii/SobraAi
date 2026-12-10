"use client";

import { useRouter } from "next/navigation";
import { useEffect } from "react";

import { useAuthStore } from "@/features/auth/store/useAuthStore";
import { parseCheckoutId, premiumLoginHref, premiumPlansLoginHref } from "@/features/premium/utils/premiumNavigation";

export function AuthGuard({ children }: Readonly<{ children: React.ReactNode }>) {
  const hasHydrated = useAuthStore((state) => state.hasHydrated);
  const isAuthenticated = useAuthStore((state) => state.isAuthenticated);
  const router = useRouter();

  useEffect(() => {
    if (hasHydrated && !isAuthenticated) {
      const { pathname, searchParams } = new URL(window.location.href);
      const checkout = pathname === "/premium/retorno" ? parseCheckoutId(searchParams.get("compra")) : null;
      const target = pathname === "/premium/planos" ? premiumPlansLoginHref : "/login";
      router.replace(checkout ? premiumLoginHref(checkout) : target);
    }
  }, [hasHydrated, isAuthenticated, router]);

  if (!hasHydrated || !isAuthenticated) {
    return (
      <main className="flex min-h-screen items-center justify-center bg-slate-100 text-sm text-slate-600 dark:bg-slate-950 dark:text-slate-300">
        Carregando...
      </main>
    );
  }

  return children;
}

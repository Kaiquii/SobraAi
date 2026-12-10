"use client";

import { ArrowRight, Mail } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import type { FormEvent } from "react";
import { useEffect, useState } from "react";

import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { PasswordInput } from "@/components/ui/password-input";
import { useAuthStore } from "@/features/auth/store/useAuthStore";
import { premiumPlansHref, premiumReturnHref } from "@/features/premium/utils/premiumNavigation";
import { getApiErrorStatus } from "@/lib/api-errors";

const LOGIN_COOLDOWN_SECONDS = 5 * 60;

function formatCooldown(seconds: number) {
  const minutes = Math.floor(seconds / 60);
  const remainingSeconds = seconds % 60;

  return `${minutes}:${String(remainingSeconds).padStart(2, "0")}`;
}

function afterLogin(checkoutId: string | null, openPremiumPlans: boolean) {
  if (checkoutId) return premiumReturnHref(checkoutId);
  if (openPremiumPlans) return premiumPlansHref("profile");
  return window.matchMedia("(max-width: 639px)").matches ? "/inicio" : "/home";
}

export function LoginForm({
  checkoutId = null,
  openPremiumPlans = false,
}: { checkoutId?: string | null; openPremiumPlans?: boolean }) {
  const router = useRouter();
  const {
    clearFeedback,
    error,
    hasHydrated,
    isAuthenticated,
    isLoading,
    login,
  } = useAuthStore();
  const [email, setEmail] = useState("");
  const [loginCooldown, setLoginCooldown] = useState(0);
  const [password, setPassword] = useState("");

  useEffect(() => {
    if (hasHydrated && isAuthenticated) {
      router.replace(afterLogin(checkoutId, openPremiumPlans));
    }
  }, [checkoutId, hasHydrated, isAuthenticated, openPremiumPlans, router]);

  useEffect(() => {
    if (!loginCooldown) {
      return;
    }

    const timeoutId = window.setTimeout(() => {
      setLoginCooldown((current) => Math.max(current - 1, 0));
    }, 1000);

    return () => window.clearTimeout(timeoutId);
  }, [loginCooldown]);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();

    if (loginCooldown > 0) {
      return;
    }

    try {
      await login({ email: email.trim(), password: password.trim() });
      router.replace(afterLogin(checkoutId, openPremiumPlans));
    } catch (loginError) {
      if (getApiErrorStatus(loginError) === 429) {
        setLoginCooldown(LOGIN_COOLDOWN_SECONDS);
      }
    }
  }

  return (
    <Card className="w-full rounded-3xl border-emerald-500/20 bg-white/95 shadow-2xl shadow-slate-200/70 ring-1 ring-emerald-500/10 dark:border-emerald-400/15 dark:bg-slate-950/90 dark:shadow-black/25 dark:ring-emerald-400/10">
      <CardHeader className="p-5 pb-3 sm:p-6 sm:pb-3">
        <CardTitle className="text-2xl">Entrar</CardTitle>
        <CardDescription className="leading-6">
          {checkoutId || openPremiumPlans
            ? "Entre com a mesma conta do SobraAí para acessar o Premium."
            : "Use seu e-mail e senha para acessar o painel."}
        </CardDescription>
      </CardHeader>

      <CardContent className="px-5 pb-5 pt-0 sm:px-6 sm:pb-6">
        <form className="space-y-4" onSubmit={handleSubmit}>
          <div className="space-y-2">
            <Label htmlFor="email">E-mail</Label>
            <div className="relative">
              <Mail className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />
              <Input
                autoComplete="email"
                className="h-10 bg-slate-50/80 pl-10 dark:bg-slate-900/70"
                disabled={isLoading}
                id="email"
                name="email"
                onChange={(event) => {
                  clearFeedback();
                  setEmail(event.target.value);
                }}
                placeholder="voce@email.com"
                required
                type="email"
                value={email}
              />
            </div>
          </div>

          <div className="space-y-2">
            <div className="flex items-center justify-between gap-4">
              <Label htmlFor="password">Senha</Label>
              <Link
                className="text-sm font-semibold text-emerald-700 underline-offset-4 hover:underline dark:text-emerald-300"
                href="/forget-password"
              >
                Recuperar acesso
              </Link>
            </div>
            <PasswordInput
              autoComplete="current-password"
              className="h-10 bg-slate-50/80 dark:bg-slate-900/70"
              disabled={isLoading}
              id="password"
              name="password"
              onChange={(event) => {
                clearFeedback();
                setPassword(event.target.value);
              }}
              placeholder="Sua senha"
              required
              value={password}
            />
          </div>

          {error ? <Alert variant="error">{error}</Alert> : null}

          {loginCooldown > 0 ? (
            <Alert variant="info">
              O bloqueio é temporário. Você pode ajustar seus dados, mas aguarde{" "}
              {formatCooldown(loginCooldown)} para tentar novamente.
            </Alert>
          ) : null}

          <Button
            className="h-10 w-full rounded-xl"
            disabled={isLoading || loginCooldown > 0}
            type="submit"
          >
            {isLoading
              ? "Entrando..."
              : loginCooldown > 0
                ? `Tente novamente em ${formatCooldown(loginCooldown)}`
                : "Entrar"}
            <ArrowRight className="h-4 w-4" />
          </Button>
        </form>

        <p className="mt-5 text-center text-sm text-slate-600 dark:text-slate-400">
          Ainda não tem conta?{" "}
          <Link
            className="font-semibold text-emerald-700 underline-offset-4 hover:underline dark:text-emerald-300"
            href="/register"
          >
            Criar conta
          </Link>
        </p>
      </CardContent>
    </Card>
  );
}

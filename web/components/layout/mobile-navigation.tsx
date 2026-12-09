"use client";

import { Diamond, Plus, Wallet } from "lucide-react";
import { useEffect, useRef } from "react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { dashboardNavigation } from "@/components/layout/navigation";
import { useExpenseComposerStore } from "@/features/expenses/store/useExpenseComposerStore";
import { cn } from "@/lib/utils";

export function MobileNavigation({ showPremiumIndicator }: { showPremiumIndicator: boolean }) {
  const pathname = usePathname();
  const router = useRouter();
  const open = useExpenseComposerStore((state) => state.open);
  const navRef = useRef<HTMLElement>(null);

  useEffect(() => {
    const nav = navRef.current;
    if (!nav) return;
    const update = () => {
      const shortcut = nav.querySelector<HTMLElement>("[data-patrimony-access]");
      const top = shortcut?.getBoundingClientRect().top ?? nav.getBoundingClientRect().top;
      document.documentElement.style.setProperty("--mobile-content-bottom", `${Math.max(100, window.innerHeight - top + 8)}px`);
    };
    const observer = new ResizeObserver(update);
    observer.observe(nav);
    update();
    window.addEventListener("resize", update);
    return () => { observer.disconnect(); window.removeEventListener("resize", update); document.documentElement.style.removeProperty("--mobile-content-bottom"); };
  }, [pathname]);

  if (pathname === "/patrimonio") return null;

  return (
    <nav
      ref={navRef}
      aria-label="Navegação principal"
      className="fixed inset-x-3 bottom-[max(10px,env(safe-area-inset-bottom))] z-30 mx-auto grid h-17 max-w-lg grid-cols-5 items-center rounded-[26px] border border-slate-200 bg-white/95 px-1 shadow-lg backdrop-blur dark:border-slate-800 dark:bg-slate-950/95 sm:hidden"
    >
      {pathname === "/inicio" ? (
        <Link data-patrimony-access href="/patrimonio?origem=inicio" aria-label={showPremiumIndicator ? "Abrir patrimônio, recurso Premium" : "Abrir patrimônio"} title="Patrimônio" className="absolute -top-14 right-1 flex h-12 w-12 items-center justify-center rounded-2xl bg-brand text-white shadow-md hover:bg-brand-hover focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand">
          <Wallet aria-hidden="true" size={24} />
          {showPremiumIndicator ? <Diamond aria-hidden="true" className="absolute top-1.5 right-1.5" size={10} /> : null}
        </Link>
      ) : null}
      {dashboardNavigation.map((item, index) => {
        const active =
          pathname === item.href ||
          pathname.startsWith(`${item.href}/`) ||
          (item.href === "/perfil" && (pathname === "/salario" || pathname === "/premium/minha-assinatura"));
        const Icon = item.icon;
        return (
          <Link
            key={item.href}
            href={item.href}
            aria-label={item.premium && showPremiumIndicator ? `${item.label}, recurso Premium` : undefined}
            aria-current={active ? "page" : undefined}
            className={cn(
              "flex h-full min-w-0 flex-col items-center justify-center gap-1 rounded-2xl text-[10px] font-semibold focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand",
              index === 2 && "col-start-4",
              active ? "text-brand" : "text-slate-500 dark:text-slate-400",
            )}
          >
            <span
              className={cn(
                "relative flex h-8 w-12 items-center justify-center rounded-full",
                active && "bg-brand/10",
              )}
            >
              <Icon aria-hidden="true" size={22} />
              {item.premium && showPremiumIndicator ? <Diamond aria-hidden="true" className="absolute top-0 right-1 text-violet-600 dark:text-violet-300" size={9} /> : null}
            </span>
            {item.label}
          </Link>
        );
      })}
      <button
        type="button"
        aria-label="Adicionar despesa"
        title="Adicionar despesa"
        onClick={() => {
          open();
          router.push("/despesas");
        }}
        className="absolute left-1/2 -top-3 flex h-14 w-14 -translate-x-1/2 cursor-pointer items-center justify-center rounded-full border-4 border-white bg-brand text-white shadow-md hover:bg-brand-hover focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand dark:border-slate-950"
      >
        <Plus aria-hidden="true" size={28} />
      </button>
    </nav>
  );
}

const originPaths = {
  home: "/home",
  summary: "/inicio",
  profile: "/perfil",
  "profile-edit": "/perfil/editar",
  "profile-help": "/perfil/ajuda",
  categories: "/perfil/categorias",
  reports: "/relatorios",
  installments: "/relatorios/compromissos-parcelados",
  patrimony: "/patrimonio",
  expenses: "/despesas",
  salary: "/salario",
} as const;

export type PremiumOrigin = keyof typeof originPaths;

export function parsePremiumOrigin(value: unknown): PremiumOrigin {
  return typeof value === "string" && Object.hasOwn(originPaths, value) ? value as PremiumOrigin : "summary";
}

export function getPremiumOrigin(pathname: string): PremiumOrigin {
  const path = pathname.replace(/\/$/, "");
  const match = Object.entries(originPaths).find(([, route]) => route === path);
  return parsePremiumOrigin(match?.[0]);
}

export function premiumPlansHref(origin: PremiumOrigin, openAssistant = false) {
  return `/premium/planos?origem=${origin}${openAssistant ? "&assistente=1" : ""}`;
}

export function premiumOriginHref(origin: unknown, openAssistant = false) {
  const path = originPaths[parsePremiumOrigin(origin)];
  return openAssistant ? `${path}?assistente=1` : path;
}

export function parseCheckoutId(value: unknown): string | null {
  if (typeof value !== "string") return null;
  // Mercado Pago can append its reference with a second question mark.
  return /^([a-f0-9]{32})(?:\?preapproval_id=[a-f0-9]{32})?$/.exec(value)?.[1] ?? null;
}

export function premiumReturnHref(id: string) {
  return `/premium/retorno?compra=${encodeURIComponent(id)}`;
}

export const premiumPlansLoginHref = "/login?planos=1";

export function premiumLoginHref(id: string) {
  return `/login?compra=${encodeURIComponent(id)}`;
}

export function hostedCheckoutHref(value: string | undefined): string | null {
  if (!value) return null;
  try {
    const url = new URL(value);
    const hosts = ["www.mercadopago.com.br", "www.mercadopago.com", "www.mercadopago.com.ar"];
    return url.protocol === "https:" && hosts.includes(url.hostname) && !url.username && !url.password && !url.port &&
      ["/subscriptions/checkout", "/subscriptions/checkout/"].includes(url.pathname) ? url.href : null;
  } catch {
    return null;
  }
}

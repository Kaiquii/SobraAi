import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { createRequire } from "node:module";
import test from "node:test";
import { runInNewContext } from "node:vm";

import ts from "typescript";

const loadDependency = createRequire(import.meta.url);

function loadSource(path, dependencies = {}, globals = {}) {
  const text = readFileSync(new URL(path, import.meta.url), "utf8");
  const { outputText } = ts.transpileModule(text, {
    compilerOptions: { module: ts.ModuleKind.CommonJS, jsx: ts.JsxEmit.ReactJSX },
  });
  const exports = {};
  runInNewContext(outputText, {
    URL,
    exports,
    require: (name) => dependencies[name] ?? loadDependency(name),
    ...globals,
  });
  return exports;
}

const navigation = loadSource("../features/premium/utils/premiumNavigation.ts");
const { getProfileAccessBadge } = loadSource("../features/profile/utils/profileAccessBadge.ts");
const card = { Card: "section" };
const { PremiumBenefits } = loadSource("../features/premium/components/PremiumBenefits.tsx", {
  "@/components/ui/card": card,
});

function loadBillingView(name, overview, premiumApi, globals) {
  return loadSource(`../features/premium/components/${name}.tsx`, {
    "next/link": { default: "a" },
    react: {
      useRef: (current) => ({ current }),
      useState: (initial) => [initial, () => {}],
    },
    "@/components/layout/page-header": { PageHeader: "header" },
    "@/components/ui/alert": { Alert: "aside" },
    "@/components/ui/button": { Button: "button", buttonClassName: () => "" },
    "@/components/ui/card": card,
    "@/components/ui/confirmation-dialog": { ConfirmationDialog: "dialog" },
    "@/features/premium/api/premiumApi": { premiumApi },
    "@/features/premium/components/PremiumBenefits": { PremiumBenefits },
    "@/features/premium/hooks/useBillingOverview": { useBillingOverview: () => ({ overview, refresh: () => {} }) },
    "@/features/premium/store/usePremiumAccessStore": {},
    "@/features/premium/utils/premiumNavigation": navigation,
    "@/lib/api-errors": { getApiErrorStatus: () => 0 },
    "@/lib/auth-cookie": { getBrowserAuthSessionEpoch: () => 1 },
    "@/lib/formatters": loadSource("../lib/formatters.ts"),
    "@/lib/utils": loadSource("../lib/utils.ts"),
  }, globals)[name];
}

function collectText(node) {
  if (typeof node === "string") return node;
  if (!node || typeof node !== "object") return "";
  if (node.type === PremiumBenefits) return collectText(PremiumBenefits());
  return [node.props?.children].flat().map(collectText).join(" ");
}

test("selo do perfil acompanha o acesso confirmado da conta", () => {
  for (const source of ["subscription", "courtesy"]) {
    assert.equal(getProfileAccessBadge("user", { source, has_access: true }).label, "Premium");
  }
  assert.equal(getProfileAccessBadge("premium", { source: "free", has_access: false }).label, "Usuário");
  assert.equal(getProfileAccessBadge("premium", null).label, "Usuário");
  assert.equal(getProfileAccessBadge("user", { source: "admin", has_access: true }).label, "Administrador");
  assert.equal(getProfileAccessBadge("admin", null).label, "Administrador");
});

test("Premium retorna apenas a uma área interna conhecida e reabre o Assistente quando solicitado", () => {
  assert.equal(navigation.premiumOriginHref("patrimony"), "/patrimonio");
  assert.equal(navigation.premiumOriginHref("installments"), "/relatorios/compromissos-parcelados");
  assert.equal(navigation.premiumOriginHref("expenses", true), "/despesas?assistente=1");
  assert.equal(navigation.getPremiumOrigin("/perfil/editar"), "profile-edit");
  for (const bad of ["https://outro.example", "//outro.example", "__proto__", "constructor", ["patrimony"]]) {
    assert.equal(navigation.premiumOriginHref(bad), "/inicio");
  }
});

test("checkout só aceita a página HTTPS do Mercado Pago", () => {
  const correct = "https://www.mercadopago.com.br/subscriptions/checkout?preapproval_id=fixture";
  assert.equal(navigation.hostedCheckoutHref(correct), correct);
  for (const bad of [
    "http://www.mercadopago.com.br/subscriptions/checkout",
    "https://www.mercadopago.com.br.example/subscriptions/checkout",
    "https://www.mercadopago.com.br/outro",
    "https://usuario@www.mercadopago.com.br/subscriptions/checkout",
    "javascript:alert(1)",
  ]) assert.equal(navigation.hostedCheckoutHref(bad), null);
});

test("proxy preserva somente uma referência de compra válida entre o retorno e o login", () => {
  const { proxy } = loadSource("../proxy.ts", {
    "next/server": { NextResponse: { redirect: (url) => url, next: () => null } },
    "@/lib/auth-cookie": { AUTH_TOKEN_COOKIE: "token" },
    "@/features/premium/utils/premiumNavigation": navigation,
  });
  const request = (path, authenticated) => {
    const url = new URL(path, "https://app.example.test");
    return proxy({ url: url.href, nextUrl: url, cookies: { get: () => authenticated ? { value: "fixture" } : undefined } });
  };
  const id = "3".repeat(32);
  const providerId = "4".repeat(32);
  assert.equal(request(`/premium/retorno?compra=${id}&status=approved`, false).pathname, "/login");
  assert.equal(request(`/premium/retorno?compra=${id}&status=approved`, false).search, `?compra=${id}`);
  assert.equal(request(`/premium/retorno?compra=${id}?preapproval_id=${providerId}`, false).href, `https://app.example.test/login?compra=${id}`);
  assert.equal(navigation.parseCheckoutId(`${id}?preapproval_id=${providerId}`), id);
  assert.equal(navigation.parseCheckoutId(`${id}?outro=${providerId}`), null);
  assert.equal(request(`/login?compra=${id}&origem=https://outro.example`, true).href, `https://app.example.test/premium/retorno?compra=${id}`);
  assert.equal(request("/premium/retorno?compra=//outro.example", false).href, "https://app.example.test/login");
  assert.equal(request("/login", true).href, "https://app.example.test/home");
  assert.equal(request("/premium/planos?origem=profile", false).href, "https://app.example.test/login?planos=1");
  assert.equal(request("/login?planos=1", true).href, "https://app.example.test/premium/planos?origem=profile");
  assert.equal(request("/login?planos=https://outro.example", true).href, "https://app.example.test/home");
});

test("checkout abandonado mantém a ação Assinar no desktop e no PWA e ignora toque duplo", async (t) => {
  const id = "a".repeat(32);
  const hosted = "https://www.mercadopago.com.br/subscriptions/checkout?preapproval_id=existing";
  const checkout = { id, status: "pending", checkout_url: hosted };
  const findButton = (node, label) => {
    if (!node || typeof node !== "object") return undefined;
    if (node.type === "button" && collectText(node).trim() === label) return node;
    const children = node.props?.children;
    return [children].flat().map((child) => findButton(child, label)).find(Boolean);
  };

  for (const channel of ["web", "pwa"]) {
    await t.test(channel, async () => {
      let reply;
      let reject;
      const destinations = [];
      const posted = [];
      const opened = [];
      const { premiumApi } = loadSource("../features/premium/api/premiumApi.ts", {
        "@/lib/api": { apiClient: {
          post: (url, payload) => {
            posted.push([url, JSON.stringify(payload)]);
            return new Promise((resolve, rejectRequest) => { reply = resolve; reject = rejectRequest; });
          },
        } },
      });
      const plans = [
        { id: "monthly", amount_cents: 1490, months: 1, currency: "BRL" },
        { id: "yearly", amount_cents: 14990, months: 12, currency: "BRL" },
      ];
      const PremiumPlansView = loadBillingView("PremiumPlansView", { available: true, access: { has_access: false }, checkout, plans }, premiumApi, {
        window: {
          navigator: { standalone: channel === "pwa" },
          matchMedia: () => ({ matches: false }),
          location: { origin: "https://app.example.test" },
          open: (...args) => {
            assert.equal(posted.length, opened.length);
            const tab = {
              opener: {},
              closed: false,
              close() { this.closed = true; },
              location: { replace: (href) => destinations.push(href) },
            };
            opened.push({ args, tab });
            return tab;
          },
        },
      });

      const view = PremiumPlansView({ origin: "expenses", openAssistant: true });
      assert.doesNotMatch(collectText(view), /Continuar no Mercado Pago|Compra em andamento/);
      assert.ok(findButton(view, "Assinar plano anual"));
      const control = findButton(view, "Assinar plano mensal");
      assert.ok(control);
      control.props.onClick();
      control.props.onClick();
      assert.equal(opened.length, 1);
      assert.deepEqual(opened[0].args, ["about:blank", "_blank"]);
      assert.equal(opened[0].tab.opener, null);
      assert.deepEqual(posted, [["/api/premium/checkout",
        JSON.stringify({ plan: "monthly", origin: "expenses", open_assistant: true, channel })]]);
      reply({ data: checkout });
      await new Promise(setImmediate);
      assert.deepEqual(destinations, [hosted]);

      const annual = "https://www.mercadopago.com.br/subscriptions/checkout?preapproval_id=annual";
      findButton(view, "Assinar plano anual").props.onClick();
      assert.equal(opened.length, 2);
      assert.deepEqual(JSON.parse(posted[1][1]), { plan: "yearly", origin: "expenses", open_assistant: true, channel });
      reply({ data: { ...checkout, checkout_url: annual } });
      await new Promise(setImmediate);
      assert.deepEqual(destinations, [hosted, annual]);

      findButton(view, "Assinar plano anual").props.onClick();
      reject(new Error("fixture checkout unavailable"));
      await new Promise(setImmediate);
      assert.equal(opened[2].tab.closed, true);
      assert.deepEqual(destinations, [hosted, annual]);
    });
  }
});

test("planos mostram o total recorrente e calculam a economia anual com os valores do catálogo", () => {
  const monthly = { id: "monthly", amount_cents: 1490, months: 1, currency: "BRL" };
  const yearly = { id: "yearly", amount_cents: 14990, months: 12, currency: "BRL" };
  const overview = { available: true, access: { has_access: false }, checkout: null, plans: [monthly, yearly] };
  const viewText = (data) => collectText(loadBillingView("PremiumPlansView", data)({ origin: "profile", openAssistant: false })).replace(/\s+/g, " ");

  const text = viewText(overview);
  assert.match(text, /R\$ 14,90 por mês Assinar plano mensal/);
  assert.match(text, /Economize R\$ 28,90 R\$ 149,90 por ano Comparado com 12 pagamentos mensais\. Assinar plano anual/);
  assert.doesNotMatch(viewText({ ...overview, plans: [monthly, { ...yearly, amount_cents: 18000 }] }), /Economize/);
  assert.doesNotMatch(viewText({ ...overview, plans: [yearly] }), /Economize/);
  assert.doesNotMatch(viewText({ ...overview, available: false }), /Assinar plano/);
  assert.match(text, /O que o Premium libera/);
  assert.doesNotMatch(viewText(null), /O que o Premium libera/);
  assert.doesNotMatch(viewText({ ...overview, access: { has_access: true } }), /Assinar plano|R\$ 149,90|O que o Premium libera/);
});

test("Minha assinatura explica o acesso Admin e exibe os benefícios somente para quem está no Gratuito", () => {
  const render = (access, checkout = null) => {
    const view = loadBillingView("PremiumSubscriptionView", { available: true, access, checkout, plans: [] });
    return collectText(view()).replace(/\s+/g, " ");
  };
  const admin = { has_access: true, source: "admin", subscription: null };
  const adminText = render(admin);
  assert.match(adminText, /Acesso de administrador.*acesso a todos os recursos do SobraAí, incluindo o Premium/);
  assert.doesNotMatch(adminText, /não tem uma assinatura|Ver planos e preços|O que o Premium libera/);

  const courtesyText = render({ ...admin, source: "courtesy" });
  assert.match(courtesyText, /Cortesia permanente.*Sua cortesia libera todos os recursos Premium/);
  assert.doesNotMatch(courtesyText, /Ver planos e preços|O que o Premium libera/);

  const adminWithSubscription = render({
    ...admin,
    subscription: { plan: "yearly", status: "active", provider: "mercado_pago", paid_until: "2027-01-09T13:30:00Z" },
  }, { status: "active" });
  assert.match(adminWithSubscription, /Acesso de administrador.*Anual.*Ativa.*Fim do período pago.*Cancelar renovação/);

  const freeText = render({ has_access: false, source: "free", subscription: null });
  assert.match(freeText, /Plano gratuito.*Ver planos e preços.*O que o Premium libera/);
  assert.match(freeText, /Relatórios e exportações.*Compromissos parcelados.*Patrimônio.*Assistente de IA/);

  for (const status of ["pending", "canceled"]) {
    const unfinished = render({
      has_access: false, source: "free",
      subscription: { plan: "monthly", status, provider: "mercado_pago", paid_until: null },
    }, { status });
    assert.match(unfinished, /Plano gratuito.*Ver planos e preços/);
    assert.doesNotMatch(unfinished, /Aguardando pagamento|Continuar no Mercado Pago|Cancelar compra|Renovação cancelada|Sem período pago/);
  }
  const expiredWithNewCheckout = render({
    has_access: false, source: "free",
    subscription: { plan: "monthly", status: "pending", provider: "mercado_pago", paid_until: "2026-11-09T13:30:00Z" },
  }, { status: "pending" });
  assert.doesNotMatch(expiredWithNewCheckout, /Aguardando pagamento|Fim do período pago/);
});

test("consulta antiga não substitui o estado confirmado nem contamina outra sessão", async () => {
  let epoch = 1;
  const requests = [];
  const { usePremiumAccessStore } = loadSource("../features/premium/store/usePremiumAccessStore.ts", {
    "@/features/premium/api/premiumApi": { premiumApi: { getAccess: () => new Promise((resolve) => requests.push(resolve)) } },
    "@/lib/auth-cookie": { getBrowserAuthSessionEpoch: () => epoch, getBrowserAuthToken: () => "test" },
  });
  const { check, accept } = usePremiumAccessStore.getState();
  const pending = check();
  assert.equal(check(), pending);
  const paid = { has_access: true, source: "subscription" };
  const free = { has_access: false, source: "free" };
  accept(paid, epoch);
  requests[0](free);
  await pending;
  assert.equal(usePremiumAccessStore.getState().access, paid);

  const firstAccount = check();
  epoch = 2;
  const secondAccount = check();
  requests[2](free);
  await secondAccount;
  requests[1](paid);
  await firstAccount;
  assert.equal(usePremiumAccessStore.getState().epoch, 2);
  assert.equal(usePremiumAccessStore.getState().access, free);
});

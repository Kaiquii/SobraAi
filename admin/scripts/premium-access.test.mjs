import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { createRequire } from "node:module";
import test from "node:test";
import { runInNewContext } from "node:vm";

import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import ts from "typescript";

const loadDependency = createRequire(import.meta.url);

function loadSource(path, dependencies = {}) {
  const { outputText } = ts.transpileModule(readFileSync(new URL(path, import.meta.url), "utf8"), {
    compilerOptions: { module: ts.ModuleKind.CommonJS, jsx: ts.JsxEmit.ReactJSX },
  });
  const exports = {};
  runInNewContext(outputText, {
    AbortController,
    exports,
    require: (name) => dependencies[name] ?? loadDependency(name),
  });
  return exports;
}

function loadUsersStore(usersApi) {
  return loadSource("../features/users/store/useUsersStore.ts", {
    "@/features/users/api/usersApi": { usersApi },
    "@/features/auth/utils/handleProtectedApiError": { clearSessionIfUnauthorized: async () => {} },
    "@/lib/apiErrors": { getApiErrorStatus: () => undefined, getApiErrorMessage: (_, fallback) => fallback },
    "@/lib/assetUrl": { appendAssetCacheKey: (url) => url },
    "@/lib/pagination": { DEFAULT_PAGE: 1, USERS_PAGE_LIMIT: 10 },
  }).useUsersStore;
}

const subscription = {
  plan: "yearly",
  status: "canceled",
  provider: "mercado_pago",
  paid_from: "2030-05-01T18:30:00Z",
  paid_until: "2031-05-01T18:30:00Z",
};
const paidAccess = { source: "subscription", has_access: true, courtesy_active: false, subscription };
const freeAccess = { source: "free", has_access: false, courtesy_active: false, subscription: null };

test("ao revogar a cortesia, o painel informa o acesso que a API confirmou", async () => {
  for (const [access, expectedMessage] of [
    [paidAccess, "Cortesia revogada. O acesso Premium continua pela assinatura."],
    [freeAccess, "Cortesia Premium revogada."],
  ]) {
    const user = { id: 42, role: "user", name: "Teste", email: "teste@example.test", avatar_url: "" };
    const store = loadUsersStore({
      async revokePremium(userId) {
        assert.equal(userId, user.id);
        return { user: { ...user, premium_access: access } };
      },
      async getUsers() { return { users: [user] }; },
      async getMetrics() { return { premium: 0 }; },
    });
    store.setState({ users: [{ ...user, role: "premium" }] });

    assert.equal(await store.getState().revokePremium(user.id), true);
    assert.equal(store.getState().successMessage, expectedMessage);
    assert.equal(store.getState().users[0].role, "user");
    assert.equal(store.getState().metrics.premium, 0);
  }
});

test("detalhes descartam respostas antigas e permitem repetir uma consulta com erro", async () => {
  const requests = new Map();
  const store = loadUsersStore({
    getPremiumAccess: (id, signal) => new Promise((resolve, reject) => {
      requests.set(id, { resolve, reject, signal });
    }),
  });
  const first = store.getState().loadPremiumDetails(1);
  const second = store.getState().loadPremiumDetails(2);
  assert.equal(requests.get(1).signal.aborted, true);
  requests.get(1).resolve(paidAccess);
  await first;
  assert.equal(store.getState().premiumDetails.userId, 2);
  assert.equal(store.getState().premiumDetails.status, "loading");

  requests.get(2).reject(new Error("Falha de rede"));
  await second;
  assert.equal(store.getState().premiumDetails.status, "error");
  const retry = store.getState().loadPremiumDetails(2);
  requests.get(2).resolve(freeAccess);
  await retry;
  assert.equal(store.getState().premiumDetails.access, freeAccess);

  const closed = store.getState().loadPremiumDetails(3);
  store.getState().clearPremiumDetails();
  assert.equal(requests.get(3).signal.aborted, true);
  requests.get(3).resolve(paidAccess);
  await closed;
  assert.equal(store.getState().premiumDetails, null);
});

test("detalhes mostram a assinatura e o fim pago mesmo com cortesia ativa", () => {
  const { UserPremiumDetails } = loadSource("../features/users/components/UserPremiumDetails.tsx", {
    "@/components/ui/LoadErrorState": { LoadErrorState: () => null },
    "@/features/users/utils/userFormatters": loadSource("../features/users/utils/userFormatters.ts"),
  });
  const renderAccess = (access) => renderToStaticMarkup(createElement(UserPremiumDetails, {
    details: { userId: 42, status: "loaded", access },
    onRetry: () => {},
  }));

  const html = renderAccess({ ...paidAccess, source: "courtesy", courtesy_active: true });
  assert.match(html, /Cortesia permanente/);
  assert.match(html, /Status do Premium<\/dt><dd[^>]*>Ativo/);
  assert.match(html, /Anual/);
  assert.match(html, /Cancelada/);
  assert.match(html, /Mercado Pago/);
  assert.match(html, /Fim do período pago/);
  assert.match(html, /datetime="2031-05-01T18:30:00Z"/i);

  const afterRevocation = renderAccess(paidAccess);
  assert.match(afterRevocation, /Origem do acesso<\/dt><dd[^>]*>Assinatura/);
  assert.match(afterRevocation, /Status do Premium<\/dt><dd[^>]*>Ativo/);
  assert.doesNotMatch(renderAccess(freeAccess), /Fim do período pago/);
});

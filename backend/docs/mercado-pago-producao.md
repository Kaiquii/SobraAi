# Mercado Pago em produção

Use o Access Token e a assinatura secreta do webhook da aplicação de Assinaturas vinculada à conta vendedora real. Preencha as credenciais apenas no ambiente privado da API.

```env
MERCADO_PAGO_ACCESS_TOKEN=
MERCADO_PAGO_WEBHOOK_SECRET=
PREMIUM_WEB_ORIGIN=https://sobra-ai.netlify.app
PREMIUM_CHECKOUT_ENABLED=false
```

Configure a URL pública do webhook no modo de produção do Mercado Pago e selecione **Planos e assinaturas** e **Pagamentos**. Com o checkout pausado, confirme que a API rejeita notificações sem assinatura e aceita um envio assinado pelo provedor. Depois da verificação, use `PREMIUM_CHECKOUT_ENABLED=true` para aceitar novas compras.

Para pausar novas compras, volte a definir `PREMIUM_CHECKOUT_ENABLED=false`. Mantenha as credenciais para receber webhooks e gerenciar as assinaturas existentes.

[Configuração de cobrança do Premium](premium-billing.md)

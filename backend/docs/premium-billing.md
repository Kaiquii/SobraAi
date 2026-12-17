# Cobrança Premium na Web e no PWA

O [Google Play Billing no Android](google-play-billing.md) usa o mesmo acesso Premium da conta, com confirmação e gerenciamento pelo Google Play.

O catálogo do backend oferece o Premium mensal por R$ 14,90 a cada mês e o anual por R$ 149,90 a cada 12 meses. Cada tentativa registra o plano, o preço, a conta autenticada, o canal e uma origem interna reconhecida. Durante 30 minutos, um novo clique em **Assinar** para a mesma oferta reutiliza o checkout existente. Ao escolher outro plano ou depois desse prazo, a API só substitui a tentativa se confirmar que o checkout anterior não tem fatura e se seu encerramento for confirmado pelo Mercado Pago. Nenhuma tentativa é encerrada ao consultar a tela ou sair do navegador. Uma assinatura autorizada, uma fatura em andamento ou acesso Premium vigente bloqueiam uma nova compra.

A mesma verificação de encerramento é aplicada ao trocar um checkout pendente
da Web/PWA por uma compra no Google Play. A API consulta as faturas novamente
depois do cancelamento confirmado para não liberar outra compra quando já há
uma cobrança em andamento. Se houver falha ou dúvida, mantém o bloqueio até
reconciliar o estado. Não apaga históricos nem cancela automaticamente uma
assinatura autorizada. [Retomada no Google Play](google-play-billing.md#retomada-de-compra-e-troca-de-canal)

## Configuração

1. Aplique as migrations pendentes pelo [procedimento do backend](../README.md#como-atualizar-a-api-com-migration-na-vm). A versão 12 acrescenta as tentativas e as faturas. A versão 13 registra o e-mail usado para conciliar a tentativa até que ela seja vinculada ao provedor ou abandonada. Faça backup antes da migração e coordene a reversão com um binário que reconheça a versão 13 ou com a restauração pré-migração, considerando novas gravações e cobranças.
2. Configure `MERCADO_PAGO_ACCESS_TOKEN`, `MERCADO_PAGO_WEBHOOK_SECRET` e `PREMIUM_WEB_ORIGIN` no backend. A origem é o domínio HTTPS do frontend, sem caminho, consulta ou fragmento. O [Compose de exemplo](../docker-compose.example.yml) repassa essas três variáveis ao contêiner da API. O checkout fica indisponível quando a configuração está incompleta.
3. Na aplicação de Assinaturas do Mercado Pago, aponte o webhook para `/api/premium/webhooks/mercado-pago` da API. Selecione **Planos e assinaturas** e **Pagamentos**. A API de assinaturas retorna o checkout hospedado. A compra é criada com o e-mail da conta SobraAí. [Assinaturas com pagamento pendente](https://www.mercadopago.com.br/developers/pt/docs/subscriptions/integration-configuration/subscription-no-associated-plan/pending-payments) · [Tópicos e assinatura de webhooks](https://www.mercadopago.com.br/developers/pt/docs/checkout-api-payments/additional-content/your-integrations/notifications/webhooks)
4. Para homologar o fluxo de assinatura sem plano associado com status pendente, crie contas de teste de vendedor e comprador. O Mercado Pago orienta usar o Access Token da seção **Credenciais de produção** da aplicação criada na **conta de teste do vendedor**. Use o segredo do webhook dessa aplicação e a origem HTTPS da Web de homologação, com a API e o banco isolados. Crie a conta SobraAí de teste com o e-mail da conta de teste do comprador, pois a API usa esse endereço para criar a assinatura. Abra o checkout com a conta de teste do comprador no Mercado Pago e use os dados de pagamento de teste. [Roteiro de testes de Assinaturas do Mercado Pago](https://www.mercadopago.com.br/developers/pt/news/2023/11/16/Questions-on-how-to-test-your-integration--)

   Ao usar essa credencial, configure o campo **URL de produção** na aplicação que pertence ao vendedor fictício para apontar ao webhook da homologação. Se o túnel HTTPS mudar, atualize o webhook e `HOMOLOGACAO_WEB_ORIGIN` na API isolada antes de criar novos checkouts.
5. Confira os dois ciclos, o retorno à conta correta, o cancelamento, a renovação, a recusa e o estorno. Verifique a tarifação efetiva da conta e o custo da IA antes de publicar.

Em produção, use `PREMIUM_CHECKOUT_ENABLED=false` ao instalar as credenciais. Com isso, é possível conferir a recepção do webhook em HTTPS com novas compras pausadas. Depois da conferência, use `true` para abrir novas compras. Sem a variável, o comportamento anterior é preservado. A pausa mantém a consulta de acesso, o processamento dos webhooks e o cancelamento das assinaturas existentes. Checkouts já emitidos no Mercado Pago continuam sob controle do provedor.

O Mercado Pago exige que vendedor e comprador estejam no mesmo ambiente. Para uma compra de homologação, use no cadastro do SobraAí o e-mail exato da conta de comprador de teste. O nome de usuário exibido na lista de contas de teste serve para o login no Mercado Pago. A tentativa usando um e-mail de conta real e credencial de vendedor de teste foi recusada na criação da assinatura.

## Homologação local com retorno HTTPS

O [Compose de homologação](../docker-compose.homologacao.yml) cria um PostgreSQL próprio, aplica as migrações antes de iniciar a API e captura os códigos de cadastro no Mailpit. A API fica em `127.0.0.1:18080` e a caixa de e-mail em `http://127.0.0.1:18025`. O projeto Docker e os volumes são exclusivos da homologação. O cadastro usa dados de teste e o ambiente tem proteção anti-bot desativada.

1. Reserve origens HTTPS distintas para a Web e a API. Encaminhe a origem da Web para `127.0.0.1:13000` e a origem da API para `127.0.0.1:18080`. Restrinja o acesso às equipes de teste e deixe o caminho do webhook acessível ao Mercado Pago. Mantenha o Mailpit no acesso local.
2. Em `backend/`, crie o arquivo ignorado `.env.homologacao` com `HOMOLOGACAO_JWT_SECRET` (gere um valor exclusivo). A API pode subir com o checkout desabilitado enquanto você configura o webhook. Para subir a API de homologação, execute:

   ```powershell
   docker compose --env-file .env.homologacao -f docker-compose.homologacao.yml up --build -d
   ```

3. A partir de `web/`, configure a origem HTTPS da API em `NEXT_PUBLIC_API_BASE_URL`, sem acrescentar `/api`. Para os formulários de cadastro, use o sitekey de teste em `NEXT_PUBLIC_TURNSTILE_SITE_KEY`. Instale as dependências, gere o build com essas variáveis no processo e inicie a Web na porta 13000. [Chaves de teste do Turnstile](https://developers.cloudflare.com/turnstile/troubleshooting/testing/)

   ```powershell
   $env:NEXT_PUBLIC_API_BASE_URL = "https://api-homologacao.example.com"
   $env:NEXT_PUBLIC_TURNSTILE_SITE_KEY = "1x00000000000000000000AA"
   npm ci
   npm run build
   npm start -- --hostname 127.0.0.1 --port 13000
   ```

4. Aponte o webhook da aplicação de teste para a origem HTTPS da API e o caminho da etapa 3 da configuração acima. Em `.env.homologacao`, preencha `HOMOLOGACAO_MERCADO_PAGO_ACCESS_TOKEN` (da aplicação do vendedor de teste), `HOMOLOGACAO_MERCADO_PAGO_WEBHOOK_SECRET` (da mesma aplicação) e `HOMOLOGACAO_WEB_ORIGIN` (a origem HTTPS da Web). Reaplique o Compose para atualizar a API com essas três variáveis.
5. Abra a Web pelo domínio HTTPS, crie a conta SobraAí com o e-mail do comprador de teste e copie o OTP da caixa local. Antes de avançar para renovação e cancelamento, confira se o primeiro pagamento gera um webhook aceito, libera o Premium na conta certa e reabre a origem da compra.

## Confirmação e acesso

- A verificação da notificação usa HMAC. O backend consulta a assinatura, a fatura e o pagamento usando as credenciais da aplicação. Ele confere as referências, a periodicidade, o valor e a moeda. Só um pagamento aprovado e sem estorno habilita o período correspondente. A autorização da assinatura e os parâmetros da volta do navegador não são confirmação de pagamento.
- Cada fatura tem uma única entrada que só aceita atualizações do provedor recentes. O período pago usa a data de débito da fatura e o ciclo contratado. Períodos confirmados adjacentes ou sobrepostos são consolidados. Se uma vigência registrada expirar, a consulta reconhece o próximo período aprovado a partir do início dele, inclusive após uma lacuna e sem novo webhook. Renovação recusada, cancelamento e encerramento da recorrência preservam o tempo já pago. Estornos e contestações notificadas na atualização do pagamento retiram o período afetado. A cortesia tem vigência independente.
- Cancelar pela Web atualiza a recorrência no provedor. A exclusão administrativa de uma conta exige que suas compras ou assinaturas em andamento estejam encerradas para impedir cobranças sem conta vinculada.
- Uma criação inconclusiva reserva a tentativa enquanto a resposta pode chegar. Após 30 segundos, consultar a compra ou a página de planos procura no Mercado Pago pelo e-mail original e compara a referência exata. Para reservas anteriores à versão 13, a busca usa o e-mail atual da conta. Uma assinatura encontrada é vinculada à mesma tentativa. Uma busca completa sem a referência encerra a reserva e permite escolher o plano novamente. Uma busca com erro ou duplicidade deixa a tentativa aguardando. O app só abre o link depois de gravar o vínculo e eventos atrasados não reabrem uma reserva encerrada.

## Contrato com a Web

- `GET /api/premium/billing` retorna a disponibilidade de checkout, o catálogo, o acesso efetivo e a tentativa mais recente da conta.
- `POST /api/premium/checkout` aceita `plan`, `origin`, `open_assistant` e `channel`, e devolve o checkout associado à conta. O preço vem do catálogo do servidor.
- `POST /api/premium/checkout/:id/resume` aceita `origin`, `open_assistant` e `channel`. Grava o destino mais recente autorizado na tentativa da própria conta e devolve o mesmo checkout.
- `GET /api/premium/checkout/:id` devolve os estados `pending`, `confirmed`, `canceled`, `failed`, `rejected`, `refunded` ou `charged_back`, junto à origem e ao acesso vigente. Apenas o dono da tentativa pode consultar ou cancelar.
- `POST /api/premium/checkout/:id/cancel` pede o encerramento da recorrência e devolve o mesmo formato da consulta. Os clientes continuam consultando `GET /api/premium/access` para as operações exclusivas.

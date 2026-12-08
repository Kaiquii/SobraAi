# Cobrança Premium na Web e no PWA

O catálogo do backend oferece o Premium mensal por R$ 14,90 a cada mês e o anual por R$ 149,90 a cada 12 meses. Cada tentativa registra o plano, o preço, a conta autenticada, o canal e uma origem interna reconhecida. Um checkout aberto da mesma oferta pode ser retomado. A API impede outra compra enquanto houver uma assinatura, uma compra em andamento ou acesso Premium vigente.

## Configuração

1. Aplique as migrations pendentes pelo [procedimento do backend](../README.md#como-atualizar-a-api-com-migration-na-vm). A versão 12 acrescenta as tentativas e as faturas. A versão 13 registra o e-mail usado para conciliar a tentativa até que ela seja vinculada ao provedor ou abandonada. Faça backup antes da migração e coordene a reversão com um binário que reconheça a versão 13 ou com a restauração pré-migração, considerando novas gravações e cobranças.
2. Configure `MERCADO_PAGO_ACCESS_TOKEN`, `MERCADO_PAGO_WEBHOOK_SECRET` e `PREMIUM_WEB_ORIGIN` no backend. A origem é o domínio HTTPS do frontend, sem caminho, consulta ou fragmento. Use credenciais e webhooks do mesmo ambiente. O checkout fica indisponível quando a configuração está incompleta.
3. Na aplicação de Assinaturas do Mercado Pago, aponte o webhook para `/api/premium/webhooks/mercado-pago` da API. Selecione **Planos e assinaturas** e **Pagamentos**. A API de assinaturas retorna o checkout hospedado. A compra é criada com o e-mail da conta SobraAí. [Assinaturas com pagamento pendente](https://www.mercadopago.com.br/developers/pt/docs/subscriptions/integration-configuration/subscription-no-associated-plan/pending-payments) · [Tópicos e assinatura de webhooks](https://www.mercadopago.com.br/developers/pt/docs/checkout-api-payments/additional-content/your-integrations/notifications/webhooks)
4. Use o ambiente de testes do provedor e o domínio HTTPS de homologação para conferir os dois ciclos, o retorno à conta correta, o cancelamento, a renovação, a recusa e o estorno. Confira a tarifação efetiva da conta e o custo da IA antes de publicar.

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

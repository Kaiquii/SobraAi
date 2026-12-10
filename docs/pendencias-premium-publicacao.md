# Pendências para publicar o Premium

Última revisão em 10/12/2026. O escopo do lançamento é backend, Admin, Web/PWA e Android. No iPhone, o lançamento inclui Safari e PWA.

## Google Play em produção

- [x] API de produção atualizada com a migration 14 e configurada para compras reais do Google Play. A rota pública de versão respondeu HTTP 200 após a atualização. Na Web/PWA, o checkout continua pelo Mercado Pago.
- [x] Credencial e notificações em tempo real configuradas. O Pub/Sub recebeu as notificações de teste enviadas pela Play Console e a fila estava vazia depois que a API iniciou o consumo.
- [x] A tela de planos distingue falha de consulta ao SobraAí de falha no Google Play e mantém os benefícios visíveis. O APK de debug foi gerado, os testes JVM passaram e o código compartilhado compilou para Android e para os alvos iOS.
- [ ] Gerar e assinar o AAB `release` com a chave nova e a correção da tela de planos. O build pode ser feito antes da ativação. Conferir na Play Console se a nova chave está ativa na data prevista, **12/12/2026**. O AAB continua sem envio.
- [ ] Depois da autorização de envio, subir o AAB à faixa interna. A tela **Assinaturas** confirmou que o catálogo fica bloqueado até o envio de uma versão com Google Play Billing. [Requisito do Google Play](https://developer.android.com/google/play/billing/getting-ready#upload-your-app)
- [ ] Criar a assinatura `premium` com os planos base `monthly` e `yearly`, ambos com renovação automática. Definir e conferir preços e países de venda no Google Play e ativar os dois planos.
- [ ] Instalar o AAB pela faixa interna. Em conta Gratuito, conferir preço e período dos dois planos e o botão **Assinar**. Validar confirmação de compra, liberação do Premium no Android e na Web, retorno à tela de origem e status em **Minha assinatura**. Esse fluxo ainda não foi validado de ponta a ponta.
- [ ] Promover o mesmo AAB aprovado na faixa interna à produção, após autorização. A publicação depende da revisão do Google Play.

[Roteiro de Google Play Billing](../backend/docs/google-play-billing.md) · [Roteiro mobile](../mobile/docs/premium.md)

## Implementação e evidências locais

- Backend. O acesso distingue Gratuito, assinatura vigente, cortesia permanente e Admin. A migração converte o Premium legado em cortesia e mantém o resumo do Início no Gratuito. A revogação de cortesia preserva a vigência paga. O checkout recupera tentativas inconclusivas e reconhece o início de novos períodos já pagos sem depender de outro webhook.
- Admin. Os detalhes mostram origem, status, plano, canal e fim do período pago. A concessão e a revogação de cortesia foram integradas.
- Web/PWA. Os planos mensal e anual usam o checkout hospedado. A confirmação vem do backend. Retomar a mesma compra grava a tela de origem atual, inclusive quando o destino é o Assistente. A tela Minha assinatura apresenta o período pago e permite cancelar a renovação.
- Android. Os avisos das áreas exclusivas são informativos e ficam sem ação de compra externa. A versão da Play Store oferece assinatura pelo Google Play. O acesso é consultado ao entrar, restaurar ou desbloquear a sessão e voltar ao primeiro plano.
- As verificações locais passaram no backend com PostgreSQL descartável e Mercado Pago simulado, na Web com 144 testes, no Admin com 12 e no Android com 365. O APK debug, o lint e a compilação KMP para os alvos de iOS também passaram.
- Na retomada da homologação em 09/12/2026, o harness do backend, os dois testes de integração do Premium com PostgreSQL descartável e os 144 testes da Web passaram novamente.

## Histórico de publicação da API

A API `app-financeiro-api:premium-20261208` foi publicada em 08/12/2026 às 17h27, horário de Brasília. O banco continua no mesmo contêiner e o checkout permanece desabilitado.

Em 09/12/2026 às 10h45, a API de produção passou para `app-financeiro-api:premium-20261209-cancelamento`, a imagem que passou na homologação do Mercado Pago. As verificações HTTP da API passaram. O banco manteve o mesmo contêiner, o schema continua na versão 13 e o checkout permanece desativado. A imagem anterior foi guardada como `app-financeiro-api:rollback-premium-20261209T134519Z`.

- [x] Backup privado do PostgreSQL conferido por checksum e restaurado em banco isolado.
- [x] Migrações 11, 12 e 13 ensaiadas no clone. O ensaio confirmou a conversão das cortesias legadas, a preservação de despesas e rendas, os quatro tipos de acesso e o resumo disponível no Gratuito.
- [x] Imagem `app-financeiro-api:premium-rollback-fcb403c-schema13` validada no clone. A revisão anterior com suporte ao schema 13 pode ser reativada sem restaurar o banco ou descartar novas gravações.
- [x] Migrações 11–13 aplicadas em produção. As verificações por HTTP interno e HTTPS passaram após recriar somente a API. O contêiner do PostgreSQL manteve a mesma data de início.

[Procedimento de atualização da API](../backend/README.md#como-atualizar-a-api-com-migration-na-vm) · [Contrato de acesso](../backend/docs/premium-access.md)

Em 09/12/2026, a imagem `app-financeiro-api:premium-ativacao-20261209` entrou em produção com as credenciais do Mercado Pago e novas compras pausadas. Só a API foi recriada, com o schema 13 e o mesmo contêiner do PostgreSQL. O webhook público rejeitou a sondagem sem assinatura com HTTP 401 e aceitou a sondagem assinada de diagnóstico com HTTP 200. O endereço de produção ficou salvo no painel do Mercado Pago. [Configuração de produção](../backend/docs/mercado-pago-producao.md)

## Homologação e liberação comercial

O repositório inclui uma [configuração isolada de homologação](../backend/docs/premium-billing.md#homologação-local-com-retorno-https) com origens HTTPS para a Web e a API.

Em 09/12/2026, a Web e a API de homologação rodaram na mesma VM em contêineres e banco próprios. O HTTPS de teste restringe o acesso à Web e permite chamadas externas ao webhook com assinatura. O Mailpit fica em uma rede interna separada.

- [x] **Compra e confirmação.** Os compradores fictícios aprovaram R$ 14,90 no mensal e R$ 149,90 no anual com cartão de teste. O backend processou as notificações e confirmou o acesso Premium nas duas contas. Retomar cada checkout manteve a mesma tentativa e atualizou a origem registrada.
- [x] **URL de retorno.** A Web extrai a referência da compra quando o Mercado Pago acrescenta `preapproval_id` após um segundo `?`. A API de teste passou a gerar links com o túnel atual. A URL que o provedor devolveu para a compra anual foi verificada com e sem sessão. O teste no Safari do iPhone confirmou o retorno da compra mensal a Relatórios e a assinatura ativa em Minha assinatura.
- [x] **Selo de acesso.** Em 09/12/2026 às 11h52, a correção do selo foi publicada na Web de homologação. A consulta HTTPS confirmou que a conta fictícia tem papel `user` e assinatura ativa, e que o Perfil entrega a regra corrigida. O teste dos componentes confirmou **Premium** para a assinatura e **Usuário** no Gratuito, no Perfil e no menu da conta.
- [x] **Cancelamento da renovação.** O backend envia `cancelled` ao Mercado Pago. A API do provedor rejeitou `canceled` no ensaio mensal. O webhook reconciliou o cancelamento mensal, e a API de homologação já corrigida cancelou o anual mantendo o acesso e a data de fim do período pago.
- [x] **Estorno integral.** O painel do vendedor fictício devolveu R$ 14,90 na compra mensal já cancelada. O Mercado Pago registrou o pagamento como estornado, e o SobraAí retirou o acesso que dependia dessa fatura. A assinatura continuou com estado cancelado. A API de estorno do provedor recusou a mesma credencial com HTTP 401.
- [ ] **Renovação.** A consulta de 09/12/2026 confirmou uma fatura aprovada na assinatura mensal fictícia ativa, com o período pago registrado no SobraAí até 09/01/2027 às 10h32, horário de Brasília. Essa também é a data e a hora da próxima cobrança informada pelo Mercado Pago. Falta observar a segunda fatura e a extensão da vigência. Antes do ciclo, conferir se o endereço HTTPS temporário ainda recebe o webhook. A integração local cobre o segundo ciclo aprovado, inclusive quando ele começa após uma lacuna e sem um novo webhook.
- [x] **Recusa na API de Assinaturas.** Em 09/12/2026, o Mercado Pago retornou HTTP 400 e `CC_VAL_433` para o cartão fictício `OTHE`. Consultas posteriores confirmaram a assinatura avulsa cancelada, com uma fatura em `recycling` e o pagamento de R$ 14,90 em `rejected`, motivo `cc_rejected_other_reason`. Em outro ensaio, a API reservou ao comprador a autorização de uma assinatura criada como pendente. Essa tentativa também foi cancelada e ficou sem fatura. As duas referências foram criadas para o ensaio avulso e a assinatura anual original foi preservada. [Assinaturas com pagamento autorizado](https://www.mercadopago.com.br/developers/pt/docs/subscriptions/integration-configuration/subscription-no-associated-plan/authorized-payments)
- [ ] **Recusa no checkout hospedado.** O formulário de cartão novo com o cenário `FUND` não avançou no primeiro ensaio. Na retomada, a automação do navegador não conseguiu carregar o painel liberado para cadastrar o comprador fictício. Falta reproduzir o retorno da recusa pelo checkout hospedado e conferir o estado da tentativa na conta SobraAí.
- [ ] **Contestação.** As três cobranças fictícias consultadas retornaram zero contestações, e a documentação do provedor descreve a consulta de casos existentes. A cobertura local verifica recusa inicial, preservação do tempo pago após recusa da renovação, estorno e contestação. Falta observar uma contestação da conta de teste entregue pelo provedor. [Consulta de contestações](https://www.mercadopago.com.br/developers/pt/docs/checkout-pro-preferences/chargebacks/manage)
- [ ] **Falhas de comunicação.** Os registros da homologação mostram uma atualização de pagamento respondida com HTTP 503 e recebida novamente com HTTP 200 para o mesmo pagamento. Outro pagamento teve três notificações aceitas. A comparação com o provedor encontrou uma única fatura por assinatura no Mercado Pago e no SobraAí. Resposta perdida na criação, busca indisponível e eventos fora de ordem continuam cobertos pela integração local. [Configuração e contrato da cobrança](../backend/docs/premium-billing.md)
- [ ] **Preços.** Confirmar tarifas efetivas da conta do Mercado Pago, o custo do Assistente e a correspondência entre o valor aprovado, o mostrado no app Web e o cobrado pelo provedor. A proposta atual é R$ 14,90 ao mês e R$ 149,90 ao ano.
- [ ] **Web/PWA e Admin.** A compra mensal de teste registrou o canal `pwa` e a origem Relatórios. A verificação HTTPS confirmou a preservação da referência com e sem sessão, o manifesto `standalone` e o acesso ao service worker. Conferir nos navegadores disponíveis os estados de acesso, o retorno pelo Assistente e os estados pendente e cancelado. No Admin, conferir canal, fim do período e a preservação da assinatura ao revogar a cortesia. A validação Web usa o retorno já confirmado no Safari. Novos testes manuais no iPhone são opcionais. [Roteiro Web/PWA](../web/docs/premium-web.md)
- [ ] **Android.** Testar o AAB assinado em faixa interna com as quatro formas de acesso, a mesma conta usada na Web, sessão restaurada, biometria e retomada em primeiro plano. Conferir os avisos sem link de compra e o resumo do Início disponível no Gratuito. [Roteiro mobile](../mobile/docs/premium.md)
- [x] **Webhook e checkout de produção.** Em 09/12/2026, a API de produção registrou HTTP 200 para a notificação assinada que o simulador do Mercado Pago enviou à URL de produção. Às 14h53, horário de Brasília, novas assinaturas foram liberadas na Web/PWA nos planos de R$ 14,90/mês e R$ 149,90/ano. Após recriar a API, a Web respondeu HTTP 200, a rota protegida respondeu HTTP 401 sem sessão e o webhook respondeu HTTP 200 com assinatura válida. O banco manteve o mesmo contêiner e horário de início. O ensaio de produção usou um evento fictício de Vinculação de aplicações e não gerou cobrança. [Painel de Webhooks do Mercado Pago](https://www.mercadopago.com.br/developers/panel/app/4854083296123160/webhooks)
- [ ] **Distribuição dos clientes.** Coordenar a publicação das atualizações do Admin e do Android. Em clientes antigos, áreas exclusivas podem exibir um erro genérico de acesso até a atualização.

## Fase futura

O app nativo de iPhone, a validação Swift/Xcode, o faturamento nativo e a publicação na App Store pertencem a uma etapa própria. A compra pelo Safari e PWA no iPhone permanece no lançamento inicial. [Planejamento do Premium](planejamento-premium.md)

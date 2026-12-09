# Pendências para publicar o Premium

Última revisão em 09/12/2026. O escopo do lançamento é backend, Admin, Web/PWA e Android. No iPhone, o lançamento inclui Safari e PWA.

## Implementação e evidências locais

- Backend. O acesso distingue Gratuito, assinatura vigente, cortesia permanente e Admin. A migração converte o Premium legado em cortesia e mantém o resumo do Início no Gratuito. A revogação de cortesia preserva a vigência paga. O checkout recupera tentativas inconclusivas e reconhece o início de novos períodos já pagos sem depender de outro webhook.
- Admin. Os detalhes mostram origem, status, plano, canal e fim do período pago. A concessão e a revogação de cortesia foram integradas.
- Web/PWA. Os planos mensal e anual usam o checkout hospedado. A confirmação vem do backend. Retomar a mesma compra grava a tela de origem atual, inclusive quando o destino é o Assistente. A tela Minha assinatura apresenta o período pago e permite cancelar a renovação.
- Android. Os avisos das áreas exclusivas são informativos e ficam sem ação de compra externa. O acesso é consultado ao entrar, restaurar ou desbloquear a sessão e voltar ao primeiro plano.
- As verificações locais passaram no backend com PostgreSQL descartável e Mercado Pago simulado, na Web com 143 testes, no Admin com 12 e no Android com 365. O APK debug, o lint e a compilação KMP para os alvos de iOS também passaram.

## Publicação da API

A API `app-financeiro-api:premium-20261208` foi publicada em 08/12/2026 às 17h27, horário de Brasília. O banco continua no mesmo contêiner e o checkout permanece desabilitado.

Em 09/12/2026 às 10h45, a API de produção passou para `app-financeiro-api:premium-20261209-cancelamento`, a imagem que passou na homologação do Mercado Pago. As verificações HTTP da API passaram. O banco manteve o mesmo contêiner, o schema continua na versão 13 e o checkout permanece desativado. A imagem anterior foi guardada como `app-financeiro-api:rollback-premium-20261209T134519Z`.

- [x] Backup privado do PostgreSQL conferido por checksum e restaurado em banco isolado.
- [x] Migrações 11, 12 e 13 ensaiadas no clone. O ensaio confirmou a conversão das cortesias legadas, a preservação de despesas e rendas, os quatro tipos de acesso e o resumo disponível no Gratuito.
- [x] Imagem `app-financeiro-api:premium-rollback-fcb403c-schema13` validada no clone. A revisão anterior com suporte ao schema 13 pode ser reativada sem restaurar o banco ou descartar novas gravações.
- [x] Migrações 11–13 aplicadas em produção. As verificações por HTTP interno e HTTPS passaram após recriar somente a API. O contêiner do PostgreSQL manteve a mesma data de início.

[Procedimento de atualização da API](../backend/README.md#como-atualizar-a-api-com-migration-na-vm) · [Contrato de acesso](../backend/docs/premium-access.md)

## Homologação e liberação comercial

O repositório inclui uma [configuração isolada de homologação](../backend/docs/premium-billing.md#homologação-local-com-retorno-https) com origens HTTPS para a Web e a API.

Em 09/12/2026, a Web e a API de homologação rodaram na mesma VM em contêineres e banco próprios. O HTTPS de teste restringe o acesso à Web e permite chamadas externas ao webhook com assinatura. O Mailpit fica em uma rede interna separada. O checkout de produção continua desativado.

- [x] **Compra e confirmação.** Os compradores fictícios aprovaram R$ 14,90 no mensal e R$ 149,90 no anual com cartão de teste. O backend processou as notificações e confirmou o acesso Premium nas duas contas. Retomar cada checkout manteve a mesma tentativa e atualizou a origem registrada.
- [x] **URL de retorno.** A Web extrai a referência da compra quando o Mercado Pago acrescenta `preapproval_id` após um segundo `?`. A API de teste passou a gerar links com o túnel atual. A URL que o provedor devolveu para a compra anual foi verificada com e sem sessão. A abertura visual da área de origem em Safari e PWA continua no roteiro Web.
- [x] **Cancelamento da renovação.** O backend envia `cancelled` ao Mercado Pago. A API do provedor rejeitou `canceled` no ensaio mensal. O webhook reconciliou o cancelamento mensal, e a API de homologação já corrigida cancelou o anual mantendo o acesso e a data de fim do período pago.
- [x] **Estorno integral.** O painel do vendedor fictício devolveu R$ 14,90 na compra mensal já cancelada. O Mercado Pago registrou o pagamento como estornado, e o SobraAí retirou o acesso que dependia dessa fatura. A assinatura continuou com estado cancelado. A API de estorno do provedor recusou a mesma credencial com HTTP 401.
- [ ] **Renovação.** Uma nova assinatura mensal fictícia ficou ativa, com a primeira fatura aprovada e próxima cobrança indicada pelo Mercado Pago para 09/01/2027. Falta observar a próxima fatura e a extensão da vigência pelo webhook. A integração local cobre o segundo ciclo aprovado, inclusive quando ele começa após uma lacuna e sem um novo webhook.
- [ ] **Recusa e contestação.** No checkout hospedado, o formulário de cartão novo com o cenário `FUND` não avançou. O cartão fictício já salvo foi aprovado mesmo com código de segurança incorreto. O pagamento consultado não tem contestação, e a API consultada permite buscar contestações existentes. A suíte local cobre recusa inicial, recusa de renovação com preservação do tempo pago, estorno e contestação. [Configuração e contrato da cobrança](../backend/docs/premium-billing.md)
- [ ] **Falhas de comunicação.** Revalidar respostas perdidas, busca indisponível e notificações duplicadas ou fora de ordem com o provedor. Esses casos já têm cobertura na integração local. [Configuração e contrato da cobrança](../backend/docs/premium-billing.md)
- [ ] **Preços.** Confirmar tarifas efetivas da conta do Mercado Pago, o custo do Assistente e a correspondência entre o valor aprovado, o mostrado no app Web e o cobrado pelo provedor. A proposta atual é R$ 14,90 ao mês e R$ 149,90 ao ano.
- [ ] **Web/PWA e Admin.** A nova compra mensal registrou o canal `pwa` e a origem Relatórios. Uma verificação HTTP com identificação de Safari móvel confirmou a preservação da referência com e sem sessão, o manifesto `standalone` e o acesso ao service worker. Safari e PWA instalado em iPhone ainda precisam de conferência no dispositivo. Validar Gratuito, assinatura vigente, cortesia e Admin em navegador, o retorno de uma compra retomada pelo Assistente e os estados pendente e cancelado. No Admin, conferir canal, fim do período e a preservação da assinatura ao revogar a cortesia. [Roteiro Web/PWA](../web/docs/premium-web.md)
- [ ] **Android.** Testar o AAB assinado em faixa interna com as quatro formas de acesso, a mesma conta usada na Web, sessão restaurada, biometria e retomada em primeiro plano. Conferir os avisos sem link de compra e o resumo do Início disponível no Gratuito. [Roteiro mobile](../mobile/docs/premium.md)
- [ ] **Ativação.** Coordenar a atualização da Web/PWA, Admin e Android. Em clientes antigos, áreas exclusivas podem exibir um erro genérico de acesso até a atualização. Liberar o checkout após validar o provedor e confirmar a configuração de produção.

## Fase futura

O app nativo de iPhone, a validação Swift/Xcode, o faturamento nativo e a publicação na App Store pertencem a uma etapa própria. A compra pelo Safari e PWA no iPhone permanece no lançamento inicial. [Planejamento do Premium](planejamento-premium.md)

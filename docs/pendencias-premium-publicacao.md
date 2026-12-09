# Pendências para publicar o Premium

Última revisão em 08/12/2026. O escopo do lançamento é backend, Admin, Web/PWA e Android. No iPhone, o lançamento inclui Safari e PWA.

## Implementação e evidências locais

- Backend. O acesso distingue Gratuito, assinatura vigente, cortesia permanente e Admin. A migração converte o Premium legado em cortesia e mantém o resumo do Início no Gratuito. A revogação de cortesia preserva a vigência paga. O checkout recupera tentativas inconclusivas e reconhece o início de novos períodos já pagos sem depender de outro webhook.
- Admin. Os detalhes mostram origem, status, plano, canal e fim do período pago. A concessão e a revogação de cortesia foram integradas.
- Web/PWA. Os planos mensal e anual usam o checkout hospedado. A confirmação vem do backend. Retomar a mesma compra grava a tela de origem atual, inclusive quando o destino é o Assistente. A tela Minha assinatura apresenta o período pago e permite cancelar a renovação.
- Android. Os avisos das áreas exclusivas são informativos e ficam sem ação de compra externa. O acesso é consultado ao entrar, restaurar ou desbloquear a sessão e voltar ao primeiro plano.
- A última rodada passou no backend com PostgreSQL descartável e Mercado Pago simulado, na Web com 143 testes, no Admin com 12 e no Android com 364. O APK debug, o lint e a compilação KMP para os alvos de iOS também passaram.

## Publicação da API

A API `app-financeiro-api:premium-20261208` foi publicada em 08/12/2026 às 17h27, horário de Brasília. O banco continua no mesmo contêiner e o checkout permanece desabilitado.

- [x] Backup privado do PostgreSQL conferido por checksum e restaurado em banco isolado.
- [x] Migrações 11, 12 e 13 ensaiadas no clone. O ensaio confirmou a conversão das cortesias legadas, a preservação de despesas e rendas, os quatro tipos de acesso e o resumo disponível no Gratuito.
- [x] Imagem `app-financeiro-api:premium-rollback-fcb403c-schema13` validada no clone. A revisão anterior com suporte ao schema 13 pode ser reativada sem restaurar o banco ou descartar novas gravações.
- [x] Migrações 11–13 aplicadas em produção. As verificações por HTTP interno e HTTPS passaram após recriar somente a API. O contêiner do PostgreSQL manteve a mesma data de início.

[Procedimento de atualização da API](../backend/README.md#como-atualizar-a-api-com-migration-na-vm) · [Contrato de acesso](../backend/docs/premium-access.md)

## Homologação e liberação comercial

O repositório inclui uma [configuração isolada de homologação](../backend/docs/premium-billing.md#homologação-local-com-retorno-https) com origens HTTPS para a Web e a API.

Na homologação isolada, passaram cadastro por código no Mailpit, login, catálogo mensal e anual e a validação de assinatura do webhook por HTTPS. Os testes de integração também passaram com PostgreSQL descartável e respostas simuladas do Mercado Pago. A compra com o provedor continua pendente. A tentativa com o e-mail de comprador real foi rejeitada por misturar ambientes.

- [ ] **Mercado Pago.** Configurar o domínio HTTPS de homologação, a aplicação na conta de teste do vendedor e o webhook de Assinaturas e Pagamentos. Testar mensal e anual, confirmação, retorno após login, renovação, cancelamento com período pago, recusa, estorno e contestação. Simular resposta perdida após a criação, tentativa sem assinatura correspondente, busca indisponível e notificações duplicadas ou fora de ordem. Confirmar que cada tentativa produz no máximo um checkout utilizável e que o próximo período aprovado entra em vigor na data correta. [Configuração e contrato da cobrança](../backend/docs/premium-billing.md)
- [ ] **Preços.** Confirmar tarifas efetivas da conta do Mercado Pago, o custo do Assistente e a correspondência entre o valor aprovado, o mostrado no app Web e o cobrado pelo provedor. A proposta atual é R$ 14,90 ao mês e R$ 149,90 ao ano.
- [ ] **Web/PWA e Admin.** Validar Gratuito, assinatura vigente, cortesia e Admin em navegador. Conferir o retorno de uma compra retomada pelo Assistente, os estados de pagamento pendente e cancelado e o retorno no Safari e no PWA instalado no iPhone. No Admin, conferir o canal, o fim do período e a preservação da assinatura ao revogar a cortesia. [Roteiro Web/PWA](../web/docs/premium-web.md)
- [ ] **Android.** Testar o AAB assinado em faixa interna com as quatro formas de acesso, a mesma conta usada na Web, sessão restaurada, biometria e retomada em primeiro plano. Conferir os avisos sem link de compra e o resumo do Início disponível no Gratuito. [Roteiro mobile](../mobile/docs/premium.md)
- [ ] **Ativação.** Coordenar a atualização da Web/PWA, Admin e Android. Em clientes antigos, áreas exclusivas podem exibir um erro genérico de acesso até a atualização. Liberar o checkout após validar o provedor e confirmar a configuração de produção.

## Fase futura

O app nativo de iPhone, a validação Swift/Xcode, o faturamento nativo e a publicação na App Store pertencem a uma etapa própria. A compra pelo Safari e PWA no iPhone permanece no lançamento inicial. [Planejamento do Premium](planejamento-premium.md)

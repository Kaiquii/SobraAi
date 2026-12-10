# Planejamento do Premium do SobraAí

Este documento registra o plano de produto e a ordem de implementação do Premium. O lançamento inicial cobre Web/PWA, Android, Admin e backend. No iPhone, o usuário acessa o SobraAí e assina pelo navegador ou PWA, com a mesma conta e o mesmo checkout Web. A publicação e os pagamentos do app nativo de iPhone ficam para uma fase futura, quando houver acesso a um Mac e orçamento para publicação. Os preços são a proposta inicial de lançamento. Antes de alterar código, carregue o contexto obrigatório dos projetos envolvidos e siga as [regras comuns do monorepo](rules.md).

## Planos e preços

| Acesso | Preço inicial | Vigência e concessão |
| --- | --- | --- |
| Gratuito | R$ 0 | Acesso padrão da conta. |
| Premium mensal | R$ 14,90 por mês | Cobrança mensal com renovação automática. |
| Premium anual | R$ 149,90 por ano | Cobrança anual com renovação automática. O valor é cerca de 16% menor que 12 mensalidades. |
| Premium permanente | R$ 0 | Cortesia por conta, sem prazo de vencimento, concedida e revogada manualmente pelo Admin. Destinada a familiares e outras pessoas escolhidas pelo responsável pelo SobraAí. |

Os planos mensal, anual e permanente dão acesso aos mesmos recursos. Apenas mensal e anual aparecem como opções de compra. A conta Admin do proprietário também tem acesso a todos os recursos do app, sem cobrança nem prazo de vencimento. Antes de publicar os preços, confirme as tarifas por canal e o custo do Assistente por usuário. Mostre o total cobrado e a periodicidade em cada oferta. Use o preço efetivamente configurado no canal de compra.

## Recursos por acesso

| Recurso | Gratuito | Premium, Premium permanente e Admin |
| --- | --- | --- |
| Início | Todas as funções da tela, incluindo resumo mensal, saldo, navegação entre meses e ações de rendas e despesas que já fazem parte do Início. | Mesmo acesso do Gratuito. |
| Despesas | Todas as funções da tela. Inclui criar, consultar, editar e excluir despesas fixas, únicas ou parceladas, buscar, filtrar, pagar e adiantar quando aplicável. Os detalhes de uma parcela continuam mostrando valor, vencimento e número da parcela. | Mesmo acesso do Gratuito. |
| Perfil | Todas as funções de perfil e configurações disponíveis na plataforma, incluindo edição dos dados da conta, segurança, categorias e configurações de renda. | Mesmo acesso do Gratuito. |
| Relatórios | A área é exclusiva do Premium. O resumo mensal da tela Início continua disponível. | Abrir a área de Relatórios e consultar gráficos, gastos por categoria, comparativos e tendências. |
| Compromissos parcelados | A visão consolidada pertence à área de Relatórios. Os parcelamentos continuam disponíveis no fluxo diário de Despesas. | Abrir a visão consolidada dos parcelamentos e projetar quanto dos próximos meses já está comprometido. |
| Patrimônio | A área é exclusiva do Premium. | Consultar e gerenciar patrimônio, FGTS e investimentos. |
| Exportação de relatórios | Disponível no Premium. | Gerar exportações nos formatos já oferecidos pelo app. |
| Assistente de IA | Recurso exclusivo do Premium no lançamento. | Acesso a todas as funções do Assistente. |

Na Web e no mobile, mostre o ícone Premium nos atalhos para recursos exclusivos quando o backend confirmar que a conta está no Gratuito. Mantenha o nome normal dos atalhos. Contas com acesso veem os mesmos atalhos sem o indicador. Quando uma conta gratuita tentar abrir uma área exclusiva, mostre um aviso com seus benefícios. A ação que abre os planos na Web segue as condições da seção de compra e retorno. O backend valida o acesso antes de devolver dados ou executar operações exclusivas, inclusive exportações e chamadas do Assistente. O acesso aos dados, ao histórico e aos detalhes que fazem parte do controle diário deve funcionar no Gratuito mesmo após o fim de uma assinatura.

## Permissões e Admin

- Apenas a conta do proprietário do SobraAí tem o papel Admin. Esse papel libera o painel administrativo e todos os recursos do app na Web/PWA, Android e iOS. A criação de contas e as ações do painel mantêm o papel Admin exclusivo do proprietário.
- O backend libera os recursos Premium quando a conta tem o papel Admin, uma assinatura com período pago vigente ou uma cortesia ativa. A cortesia permanente libera os recursos Premium do app. As permissões administrativas ficam reservadas à conta do proprietário.
- Reaproveite as ações atuais de concessão e remoção de Premium do Admin para gerenciar a cortesia permanente. Registre quem concedeu ou revogou o acesso e quando. Mostre a origem do acesso, o plano, o status e, para assinaturas, o fim do período pago.
- Preserve o acesso das contas que já receberam o `role` Premium manualmente, migrando esse acesso para a cortesia permanente. Preserve as permissões administrativas e mantenha a compatibilidade com as versões de clientes em uso durante a transição.
- Revogar uma cortesia mantém o acesso se ainda houver um período pago vigente. A cortesia permanece ativa ao vencer ou cancelar uma assinatura. Se a conta já tem uma assinatura recorrente ao receber a cortesia, mostre esse estado e o canal responsável pela cobrança no Admin. O gerenciamento da renovação segue o fluxo do provedor que vendeu a assinatura.

O ponto de partida é a [gestão de usuários do Admin](../admin/docs/mapeamento-arquitetura-features.md#featuresusers) e as [ações administrativas atuais no backend](../backend/internal/auth/handler.go#L655).

## Compra na Web e retorno à tela de origem

A Web e o PWA usam a API de Assinaturas do Mercado Pago e o checkout hospedado para os ciclos mensal e anual. O Mercado Pago cobra por transação, sem mensalidade fixa. A tarifa efetiva depende das condições da conta e do prazo de recebimento. [API do Mercado Pago](https://www.mercadopago.com.br/developers/pt/docs/subscriptions/overview) · [Tarifas do Mercado Pago](https://www.mercadopago.com.br/blog/como-receber-pagamentos-recorrentes)

1. Quando a plataforma permitir, o botão do aviso abre a página de planos do SobraAí no navegador. O usuário escolhe o mensal ou anual e faz a compra com a mesma conta que usa no app ou no site.
2. Guarde o canal e a tela de origem durante a compra. Aceite somente destinos internos conhecidos. A página de retorno do Mercado Pago consulta o backend e mostra o estado confirmado ou pendente.
3. Para uma compra iniciada no site ou no PWA, inclusive no iPhone, retome a tela Web de origem. Para uma compra iniciada no app Android por um fluxo permitido, ofereça **Voltar ao app** por Android App Links. Se o app estiver indisponível ou o link não abrir, o usuário pode continuar no site. O app Android também consulta o status ao voltar para o primeiro plano.
4. Abra o recurso Premium assim que o backend confirmar o acesso. Se a compra estiver pendente ou tiver sido cancelada, preserve a tela de origem e mostre o estado correspondente ao retornar.

### Compra no Android da Google Play

O Android da Google Play deve oferecer a mesma jornada da Web mobile, dos avisos nas áreas exclusivas e de **Minha assinatura** até **Planos Premium**. Apresente os mesmos benefícios e a mesma ordem de ofertas, mensal primeiro e anual depois. **Assinar** abre a interface nativa do Google Play Billing com o preço retornado pela loja. Mostre os estados da compra e recupere a tela de origem quando o backend confirmar o acesso. A gestão da renovação abre o provedor da assinatura. [Política de pagamentos](https://support.google.com/googleplay/android-developer/answer/9858738?hl=pt-BR) · [Integração do Google Play Billing](https://developer.android.com/google/play/billing/integrate)

A confirmação do Google Play depende de validação do token pela API do Google no backend, vínculo à conta autenticada e confirmação da compra ao Google. O backend reconcilia o estado por notificações e consulta ao provedor, preservando o acesso vigente e evitando uma segunda assinatura para a mesma conta durante a compra ou vigência. A restauração da compra e o reconhecimento da assinatura feita na Web fazem parte da validação. [Ciclo de vida de assinaturas](https://developer.android.com/google/play/billing/lifecycle/subscriptions)

A entrega que inclui esta compra só é aprovada após validar o AAB `release` na faixa interna com o mensal e o anual. Siga o [roteiro do Google Play Billing](../backend/docs/google-play-billing.md) e as [regras de publicação Android](../mobile/rules.md#publicação-android-na-google-play).

## Ciclo da assinatura

| Evento | Comportamento esperado |
| --- | --- |
| Início da compra | O backend vincula a tentativa, o plano e a referência do provedor à conta autenticada. A interface pode mostrar pagamento pendente até a confirmação. |
| Primeiro pagamento confirmado | O backend valida a notificação e confirma o pagamento com o provedor antes de liberar o Premium. A página de retorno informa o resultado consultando o backend. |
| Renovação confirmada | Atualize a validade uma vez por cobrança. Eventos repetidos ou fora de ordem preservam o estado correto da assinatura. |
| Cancelamento | Encerre a renovação e preserve o acesso até o fim do período já pago. |
| Renovação recusada ou prazo encerrado | Preserve o período já pago. Ao vencer, a conta volta ao Gratuito se não houver outro direito de acesso Premium. Todos os dados registrados na conta ficam guardados, inclusive os das áreas exclusivas. Ao reativar na mesma conta, a pessoa volta a encontrar esses dados nos recursos Premium. |
| Estorno ou contestação | Confira o estado no provedor e recalcule o acesso com base no período pago válido e na eventual cortesia. |

A tela **Minha assinatura** deve mostrar plano, status, data de renovação ou fim do acesso e a forma de gerenciar o cancelamento de acordo com o canal. [Notificações de assinaturas do Mercado Pago](https://www.mercadopago.com.br/developers/pt/docs/subscriptions/additional-content/your-integrations/notifications/introduction)

## Ordem de implementação e validação

1. **Backend.** Defina o contrato de acesso, migre o Premium existente e proteja as operações exclusivas. Valide Gratuito, Premium por assinatura, Premium permanente e Admin. Cubra expiração, coexistência de cortesia e assinatura, preservação do controle diário e acesso completo da conta do proprietário sem assinatura.
2. **Admin.** Integre a concessão e a revogação manual. Confira a preservação de assinaturas vigentes, as informações exibidas para suporte e o registro das ações administrativas.
3. **Web/PWA.** Publique a página única de planos e implemente checkout, confirmação, retorno à tela de origem e gerenciamento da assinatura. Use o roteiro comum de validação da Web/PWA e a confirmação já registrada do retorno no Safari. Novos testes manuais em iPhone são opcionais. No ambiente de testes do provedor, valide mensal e anual, renovação, cancelamento, pagamento recusado, estorno e notificações duplicadas ou fora de ordem.
4. **Android.** Mantenha os avisos e a consulta de acesso pelo login e ao retomar o app. Integre a compra do Google Play após validar a confirmação e a reconciliação no backend. Na faixa interna, valide a jornada equivalente à Web, os estados de pagamento, a restauração e a sincronização na mesma conta antes de promover o AAB.

As tarifas aplicáveis à conta do provedor ficam para a validação antes do lançamento. Uma cota gratuita de experimentação da IA pode ser avaliada depois, com uso bem restrito. O acesso completo ao Assistente é um benefício do Premium. Caso a degustação seja aprovada, use o [controle de cotas existente no backend](../backend/internal/assistant/assistant_usage.go#L88).

## Fase futura do app nativo de iPhone

A implementação de pagamentos nativos, os testes do fluxo nativo e a publicação na App Store ficam pendentes. A interface comum pode continuar usando o mesmo contrato de acesso do backend, que já precisa atender ao navegador e ao PWA no iPhone no lançamento inicial.

Quando o lançamento nativo entrar no planejamento, revise as regras vigentes da App Store. No Brasil, o fluxo com link para o checkout Web exige a autorização do StoreKit, iOS 26.5 ou posterior e a opção de compra da Apple apresentada junto ao link. Se a compra continuar exclusiva na Web, valide no App Review o modelo com aviso informativo, reconhecimento da assinatura da mesma conta e concessão de Premium permanente. A regra geral de serviços multiplataforma exige que os mesmos recursos também estejam disponíveis via compra no app. [Opções de pagamento da Apple no Brasil](https://developer.apple.com/br/support/payment-options-on-the-app-store-in-brazil/) · [Diretrizes da App Store, seção 3.1.3](https://developer.apple.com/app-store/review/guidelines/br/)

Se o fluxo escolhido permitir checkout Web a partir do app, use Universal Links para **Voltar ao app** e retomar a tela de origem. Valide a consulta de acesso após o retorno, a retomada com pagamento pendente e a continuidade no navegador quando o link não abrir.

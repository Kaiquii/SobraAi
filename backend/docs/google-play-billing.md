# Google Play Billing no Android

O Android da Google Play carrega o catálogo da loja para `br.com.sobraai.app`. Configure uma assinatura `premium` com os planos base autorrenováveis `monthly` (um mês) e `yearly` (um ano). Defina os preços da loja antes do teste. O app exibe o valor retornado pelo Google Play. A Web/PWA continua com o catálogo e o checkout do Mercado Pago.

## Preparação da API e da Play Console

A API precisa estar com a migration 14 aplicada. Configure `GOOGLE_PLAY_BILLING_CREDENTIALS_FILE` com o caminho privado da credencial da conta de serviço. A conta precisa consultar e confirmar compras no Play Console e consumir a assinatura de notificações no Pub/Sub. Configure `GOOGLE_PLAY_BILLING_PUBSUB_SUBSCRIPTION` com `projects/PROJETO/subscriptions/ASSINATURA`. Aponte as notificações do app no Play Console para o tópico autorizado e use uma assinatura do tipo pull para o backend. Mantenha a credencial fora do Git e valide o acesso à API do Google e o recebimento de uma notificação antes de liberar compras. [Configuração da API](https://developers.google.com/android-publisher/getting_started) · [Notificações do Google Play](https://developer.android.com/google/play/billing/getting-ready#configure-rtdn)

1. No Google Cloud Shell, envie e execute [`setup-google-play-cloud.sh`](../scripts/setup-google-play-cloud.sh) com `bash setup-google-play-cloud.sh`. O script usa o projeto `sobraai-play-integrity` e prepara uma conta de serviço própria, um tópico e uma assinatura pull. Ele concede às notificações do Google permissão para publicar no tópico e à conta de serviço permissão para ler a assinatura. [Google Cloud Shell](https://console.cloud.google.com/?cloudshell=true&project=sobraai-play-integrity)
2. No Play Console, conceda à conta `sobraai-play-billing@sobraai-play-integrity.iam.gserviceaccount.com` as permissões para ver dados financeiros e gerenciar pedidos e assinaturas do SobraAí. Em **Configuração de monetização**, habilite as notificações em tempo real para `projects/sobraai-play-integrity/topics/sobraai-play-billing-rtdn` e use **Enviar notificação de teste**. [Permissões da API do Google Play](https://developers.google.com/android-publisher/getting_started#configure-oauth-and-service-accounts)
3. Baixe o JSON com `cloudshell download "$HOME/.config/sobraai/play-billing-prod.json"` e guarde-o fora do Git. No servidor, monte essa credencial em modo somente leitura e configure `GOOGLE_PLAY_BILLING_PUBSUB_SUBSCRIPTION=projects/sobraai-play-integrity/subscriptions/sobraai-play-billing-prod`. [Transferência de arquivos no Cloud Shell](https://docs.cloud.google.com/shell/docs/using-cloudshell-command)

O `GOOGLE_PLAY_BILLING_TEST_ONLY=true` faz a API aceitar somente compras de contas de teste de licença. Se o ensaio usar a própria API de produção, autorize a janela de teste antes de aplicar essa configuração, mantenha a distribuição Android na faixa interna e preserve a configuração do Mercado Pago. Para receber compras reais do Google Play, retire o modo de teste após a validação e confira novamente a disponibilidade, o catálogo e a integração de notificações antes de promover o AAB.

A API cria uma referência vinculada à conta antes de abrir a loja. Depois, confere o token no Google Play, verifica referência, produto, plano e ambiente, e confirma a compra ao provedor. As notificações atualizam o acesso pelo estado mais recente da API do Google. Cancelar a renovação mantém o acesso até o prazo vigente. O mesmo controle de compra protege os fluxos Google Play e Mercado Pago contra compras simultâneas.

## Retomada de compra e troca de canal

Ao iniciar uma compra no Google Play, a API recupera uma criação inconclusiva do
Mercado Pago e verifica qualquer checkout pendente da Web/PWA. Um checkout sem
faturas só é substituído depois que o provedor confirma seu encerramento e uma
segunda consulta confirma a ausência de cobranças. Assinaturas autorizadas,
pausadas e cobranças em andamento continuam bloqueando uma nova compra. Uma
consulta incompleta, erro ou resposta perdida não comprova cancelamento; a
tentativa fica protegida para nova consulta. Consultar o catálogo não cancela nada.

Repetir a solicitação do mesmo plano no Google Play reaproveita a referência de
uma reserva `creating` sem token, mantendo o prazo original de 30 minutos. Isso
evita bloquear uma repetição após perda de resposta ou criar duas reservas com
cliques simultâneos. Uma compra com token/pagamento pendente não é substituída.
Mudar de plano enquanto uma reserva anterior ainda pode estar aberta continua
bloqueado até seu encerramento pelo cliente ou o prazo da reserva; a API não
presume que o usuário fechou a tela do Google Play.

Essa correção mantém o contrato HTTP utilizado pelo Android 1.5.4 e não exige
migration ou novo AAB. Foi publicada na API de produção em 17/12/2026 às 12h38
de Brasília, com configuração e banco preservados. O teste em aparelho da compra
e confirmação continua necessário. [Registro e rollback](../../docs/pendencias-premium-publicacao.md#atualização-de-17122026--checkout-abandonado-entre-canais)

As regressões usam PostgreSQL descartável local e respostas simuladas dos
provedores: `./scripts/test.ps1 -Integration` no Windows ou
`sh ./scripts/test.sh --integration` no Linux/macOS. Incluem cancelamento com
resposta perdida, autorização anterior ao webhook, fatura surgindo durante o
encerramento, falhas de consulta e solicitações concorrentes.

## Faixa interna

1. Gere o AAB `release` apontando para a API que a versão usará em produção, com um `versionCode` disponível na Play Console. Assine com a chave de upload ativa e envie à faixa interna após a autorização. Quando o Google liberar o catálogo, cadastre e confira os planos mensal e anual. Instale pelo link da faixa com uma conta de teste de licença.
2. Compre mensal e anual em contas de teste separadas. Confirme o preço e o período apresentados na loja, a ativação no Android e na Web/PWA, o retorno à área de origem e a presença do canal Google Play em **Minha assinatura**.
3. Teste pagamento pendente e recusado, cancelamento da tela de compra, reinstalação e recuperação pela mesma conta, renovação e cancelamento da renovação, expiração, reembolso ou revogação. Confira a chegada das notificações e o resultado no backend. Use somente o pagamento de teste oferecido pelo Google Play.
4. Confirme também que a Web continua iniciando novas compras pelo Mercado Pago e que a compra em andamento em um canal é respeitada pelo outro. [Teste do Google Play Billing](https://developer.android.com/google/play/billing/test)

## Promoção para produção

Promova o mesmo AAB aprovado na faixa interna. Confira a configuração de compras reais e os resultados registrados dos testes antes de pedir a publicação. A análise do Google ocorre após o envio e pode levar de algumas horas a sete dias, ou mais em casos excepcionais. [Prazos de análise da Play Console](https://support.google.com/googleplay/android-developer/answer/9859654)

# Pendências para publicar o Premium

Última revisão em 17/12/2026. O escopo do lançamento é backend, Admin, Web/PWA e Android. No iPhone, o lançamento inclui Safari e PWA.

## Google Play em produção

- [x] API de produção atualizada com a migration 14 e configurada para compras reais do Google Play. A rota pública de versão respondeu HTTP 200 após a atualização. Na Web/PWA, o checkout continua pelo Mercado Pago.
- [x] Credencial e notificações em tempo real configuradas. O Pub/Sub recebeu as notificações de teste enviadas pela Play Console e a fila estava vazia depois que a API iniciou o consumo.
- [x] A tela de planos distingue falha de consulta ao SobraAí de falha no Google Play e mantém os benefícios visíveis. O APK de debug foi gerado, os testes JVM passaram e o código compartilhado compilou para Android e para os alvos iOS.
- [x] Evidência histórica: AAB `release` 1.5.4, `versionCode 154`, gerado em 12/12/2026 no commit `7e55425`. Testes, lint e build passaram naquela execução. A assinatura usa a candidata anterior, SHA-1 `10:FF:…:A3:BD`, cuja solicitação foi cancelada; esse pacote não está aprovado para envio com a candidata criada em 14/12.
- [x] Tentativa de envio realizada. O Google recusou a nova chave antes da ativação. Rascunho interno salvo com nome e notas, sem AAB aceito.
- [x] Histórico consultado em 14/12: solicitações em 10/12 às 11h08 e 12/12 às 12h16; cancelamento da segunda em 12/12 às 12h17. O certificado removido corresponde à candidata anterior. Horários conforme exibidos no registro do Console.
- [x] Nova candidata criada e validada localmente em 14/12: RSA 3072, alias `upload`, SHA-1 `C8:5D:96:C9:CF:28:C3:EA:D6:FC:3B:42:84:EC:5B:00:8C:67:B1:6D`. Chaves anteriores preservadas. [Caminhos e conferências](android-upload-key.md).
- [x] Proprietário enviou o PEM e concluiu **Request**. Nova redefinição registrada em **14/12/2026 às 13h59 de Brasília (16h59 UTC)**. A notificação do Google confirmou o SHA-1 `C8:5D:…:B1:6D` e a ativação em **16/12/2026 às 13h59 de Brasília (16h59 UTC)**.
- [x] **Chave ativa confirmada em 16/12/2026.** O `upload_cert.der` baixado da seção de upload às 15h51 de Brasília tem o mesmo SHA-1 `C8:5D:…:B1:6D` e o mesmo SHA-256 da chave criada em 14/12. O aviso de processamento desapareceu. O bloqueio da troca foi resolvido; nenhuma nova solicitação foi feita.
- [x] Verificações locais de 16/12 concluídas: harness Android/KMP, lint de release e R8 aprovados, com resultados inalterados reaproveitados. Script portátil de assinatura validado com JAR sintético.
- [x] Gerar e assinar o AAB 1.5.4 com a chave ativa em 16/12; assinatura e SHA-1 verificados localmente. Arquivo e hash registrados abaixo.
- [x] Google aceitou o pacote 154 enviado em 16/12; selecionado da biblioteca e anexado à produção. Nenhuma versão interna foi disponibilizada.
- [x] Em 17/12, assinatura `premium` criada e planos base autorrenováveis ativados no Brasil: `monthly`, R$ 14,90/mês, e `yearly`, R$ 149,90/ano. O usuário confirmou que os planos passaram a aparecer na 1.5.4.
- Validação interna dispensada expressamente pelo proprietário para esta publicação; ele autorizou produção sem comprovar compras em aparelho e realizará os testes depois. Não tratar a dispensa como teste aprovado.
- [ ] Validar no mesmo AAB os planos, preços, aprovação, compra pendente e recusada, restauração, renovação, cancelamento e acesso na mesma conta no Android e na Web. Falta validar o fluxo completo em aparelho.
- [ ] Confirmar a configuração efetiva da API e do Pub/Sub durante os testes. As evidências anteriores estão acima. Essa configuração não foi revalidada em 12/12.
- [x] Enviar a 1.5.4 diretamente à revisão em produção, com lançamento completo (100%), conforme autorização excepcional do proprietário.
- [ ] Confirmar aprovação e distribuição pelo Google. **Envio confirmado; ainda sem comprovação de disponibilidade na loja.**

[Passo a passo de 12/12 e pendências detalhadas](#registro-da-execução-de-12122026--publicação-android).

[Roteiro de Google Play Billing](../backend/docs/google-play-billing.md) · [Roteiro mobile](../mobile/docs/premium.md)

## Atualização de 17/12/2026 — checkout abandonado entre canais

Após a ativação do catálogo, a 1.5.4 exibiu os planos, mas iniciar a assinatura
mensal retornou conflito. A consulta autorizada, em transação de leitura na
produção, encontrou uma tentativa antiga do PWA ainda `pending` no Mercado Pago,
sem faturas locais nem compra/reserva do Google Play. Nenhum dado foi alterado
durante o diagnóstico. Ausência de fatura local, sozinha, não comprova ausência
de cobrança no provedor.

A correção local da API mantém o contrato da 1.5.4: recupera criações inconclusivas
do Mercado Pago, verifica faturas e estado do provedor e só troca o canal depois
do encerramento confirmado de um checkout sem cobranças. Consulta novamente as
faturas após o cancelamento e conserva o bloqueio em caso de dúvida. Assinaturas
autorizadas/pausadas e pagamentos pendentes não são encerrados automaticamente.
Uma repetição do mesmo plano no Google Play reaproveita a reserva sem token,
sem estender o prazo nem abrir duas reservas simultâneas. Trocar de plano com
uma reserva da loja ainda aberta continua protegido até encerramento ou prazo.

Validação local: `scripts/test.ps1 -Integration` passou em 17/12 com formatação,
`go vet`, build, testes unitários e integrações em PostgreSQL descartável. Os
novos testes cobrem abandono, concorrência, autorização antes do webhook,
cobrança durante cancelamento e respostas perdidas/incompletas. Provedores foram
simulados; nenhum pagamento real foi realizado. Nenhum código mobile ou schema
foi alterado; a execução de compra em aparelho continua pendente.

**Correção publicada com autorização específica em 17/12/2026 às 12h38 de Brasília
(15h38 UTC).** Nova imagem `app-financeiro-api:checkout-fix-20261217`, ID
`sha256:9846dc82cccac60626b1a3b1ad79e8c4051471cfd879cf97b9307b7cdfdae7f3`.
Somente o binário da API foi substituído, em uma imagem baseada na anterior.
O contêiner `app_financeiro_api_play_billing_prod_20261210` foi recriado com as
mesmas variáveis, configuração do host, portas, rede e montagens/permissões.
O PostgreSQL permaneceu no mesmo contêiner e com o mesmo horário de início.

A rota de versão respondeu HTTP 200 e a rota protegida do Google Play respondeu
401 sem autenticação. O SHA-256 do binário em execução coincide com o candidato
testado: `561ba659d333dee3ba57c71757f538678573a88267b6aab311fdcec1e19bc80e`.
Verificação final: API em execução, zero reinícios, banco preservado. Não houve
migration, novo AAB, compra de diagnóstico, alteração manual de checkout, commit
ou push. O teste de compra na 1.5.4 fica para o proprietário.

Rollback preservado na imagem `app-financeiro-api:rollback-checkout-20261217` e
no contêiner parado `app_financeiro_api_play_billing_prod_20261210-rollback-20261217`.
O backup está com reinício automático desabilitado para não disputar a porta.
Para rollback autorizado, parar a API nova, preservar/renomear seu contêiner,
restaurar o nome original do backup, restaurar sua política `always` e iniciá-lo.
Não há restauração de banco. Encerramentos de checkout já confirmados no provedor
não são desfeitos por rollback do código. A primeira tentativa de troca foi
revertida automaticamente por uma comparação sensível à ordem das montagens;
a conferência foi corrigida para comparar caminhos e permissões, e a segunda
troca passou em todas as verificações.

[Comportamento e limites](../backend/docs/google-play-billing.md#retomada-de-compra-e-troca-de-canal).

## Atualização de 16/12/2026 — ativação confirmada

### Geração do candidato e envio à revisão em produção

Após a conferência e a organização das chaves, o proprietário autorizou gerar e
publicar a 1.5.4. `:app:bundleRelease --no-daemon --console=plain` passou com
118 tarefas (15 executadas, 103 reaproveitadas). O script portátil assinou e
verificou o AAB com a chave ativa SHA-1 `C8:5D:…:B1:6D`.

- Arquivo: `mobile/app/build/outputs/bundle/release/sobraai-1.5.4-upload-signed-20261216.aab`.
- Tamanho: 9.089.288 bytes; versão `1.5.4`, código `154`.
- SHA-256: `E0C440ACE0B296257C233FEFF5FE8CE29A7916C9480206F255C0D80014D80C93`.

O upload iniciado no rascunho interno foi aceito: a biblioteca mostrou o pacote
154/1.5.4 enviado em 16/12. O proprietário corrigiu o destino para produção.
Após o bloqueio inicial da revisão automática pela falta de validação interna,
ele dispensou expressamente essa exigência e autorizou publicar mesmo sem
comprovar compras em aparelho; informou que testará em casa depois. Com essa
autorização, o fluxo de produção foi liberado. A exceção se aplica a esta entrega,
sem alterar as regras permanentes nem representar validação funcional.

O pacote foi anexado à versão de produção 1.5.4, com notas pt-BR e lançamento
completo (100%) nos países atuais. O Console apresentou apenas um aviso sobre
símbolos de depuração nativos ausentes, sem erro bloqueante nem perda de
dispositivos compatíveis. A versão foi salva e a ação **Enviar mudanças para
revisão** foi confirmada. Estado conferido em 16/12 às 16h33 de Brasília:
**Alterações em análise / Produção / 1.5.4 / Iniciar o lançamento completo**,
com verificações rápidas em andamento e publicação gerenciada desativada.
A aprovação/distribuição depende do Google e não foi declarada concluída.

[Comprovante no Console](https://play.google.com/console/u/1/developers/5176627783640493800/app/4973935979289511628/publishing).
Nenhuma versão interna foi disponibilizada. Compras em aparelho e catálogo
efetivo ainda precisam de evidência; checks locais não comprovam esse fluxo.
Nenhum commit, push ou nova solicitação de troca de chave foi realizado.

### Conferência anterior à geração

O proprietário baixou no Edge `C:/Users/kaiqu/Downloads/upload_cert.der`, com 1.026 bytes, em 16/12 às 15h51 de Brasília. A leitura X.509 retornou SHA-1 `C8:5D:96:C9:CF:28:C3:EA:D6:FC:3B:42:84:EC:5B:00:8C:67:B1:6D` e SHA-256 `35:86:10:7E:82:17:3D:B1:3B:81:8A:84:CC:7B:8F:04:2A:2F:7B:23:8D:9C:10:F6:04:D6:27:CF:7C:42:3C:98`, iguais aos da chave local. A página de assinatura já não mostra a solicitação em processamento. A chave está ativa e não precisa de outra redefinição. A evidência e o estado atualizado foram registrados na pasta privada `Chaves SobraAi`.

A configuração local permanece em 1.5.4/código 154, com API HTTPS configurada e arquivos da chave íntegros no inventário. `harnessVerify :app:lintRelease :app:minifyReleaseWithR8 --no-daemon --console=plain` passou em 16/12: **BUILD SUCCESSFUL**, 203 tarefas, 34 executadas e 169 reaproveitadas. Testes JVM e parte das compilações estavam `UP-TO-DATE`; o resultado não representa reexecução de cada teste. O harness Android/KMP, APK/Lint debug, lint de release e R8 passaram. Build/link Apple e testes em aparelho não foram realizados. Nessa etapa inicial, nenhum AAB havia sido gerado; a geração posterior está registrada acima.

A pasta `Chaves SobraAi` foi preparada para uso em outro PC: guia `COMECE AQUI.md`, scripts relativos de assinatura e conferência de inventário, configuração privada da URL da API, certificados públicos separados e chaves antigas em Histórico. O script abriu a chave ativa e assinou/verificou um JAR sintético com o certificado correto; nenhum AAB foi usado nesse teste. Keystores e credenciais dos outros serviços foram preservados por hash. A geração e assinatura posteriores estão registradas acima. A conferência da chave e os testes locais não significam aprovação funcional ou publicação.

## Atualização de 14/12/2026 — histórico e nova candidata

Registro histórico: a solicitação que estava pendente em 14/12 foi ativada e conferida em 16/12, conforme a seção acima.

O [registro de atividades](https://play.google.com/console/u/1/developers/5176627783640493800/activity-log?from=2026-11-15&to=2026-12-14) mostrou duas solicitações e o cancelamento da segunda, removendo o mesmo SHA-256 `5D:5E:8E:FA:B0:3F:A9:73:8F:4E:37:DE:0E:00:55:C3:25:1F:86:61:C9:5C:8E:0A:5B:86:46:77:03:65:16:8F`. Esse hash foi comparado com o PEM privado anterior e corresponde ao SHA-1 `10:FF:…:A3:BD`. As ações aparecem vinculadas à conta do proprietário, mas isso não identifica a pessoa ou ferramenta que operava a sessão. A documentação histórica de 12/12 não incluía essa informação e não comprova que a solicitação continuou pendente.

O certificado `upload_cert (3).der`, baixado em 14/12 às 13h39, ainda corresponde ao SHA-1 antigo `AB:A2:A1:34:EB:8B:6C:64:45:7E:4E:F9:F5:D5:14:8D:F5:65:97:41`. O `deployment_cert.der` é o certificado de assinatura do app pelo Google, com SHA-1 `AC:FE:FC:4A:24:EB:28:EB:D7:27:A0:BE:E0:BF:5B:E1:E0:09:6C:E1`; ele não é a chave de upload.

O suporte recebeu o caso **1-5881000041947**, “Discrepancy in upload key reset history”, com status Em aberto e previsão informada de resposta por e-mail em até dois dias úteis, podendo levar mais tempo. Depois, o usuário decidiu seguir com uma nova chave e não depender dessa resposta. O chamado não foi fechado e nenhum acompanhamento automático foi criado.

A nova candidata está em `C:/Users/kaiqu/Documents/Chaves SobraAi/Google Play/Chave de upload 2026-12-14/`. O JKS, as exportações PEM/DER e o acesso à chave privada foram validados; o índice, os estados e o inventário SHA-256 da pasta privada foram atualizados. As chaves e senhas anteriores foram preservadas. O proprietário enviou o PEM e concluiu **Request**. A consulta posterior confirmou o estado **pendente/em processamento**, o registro da nova redefinição às **13h59 de 14/12/2026** e a notificação com o SHA-1 correto. O Google informou literalmente **Dec 16, 2026, 4:59 PM UTC**, equivalente a **16/12/2026 às 13h59 de Brasília**. A ativação ainda deve ser conferida após esse prazo. Nenhum `.aab` foi gerado ou assinado em 14/12 nesta tarefa; o projeto permanece em `1.5.4`/`154`, sem mudança de código, configuração Gradle, commit, push ou deploy.

No Console, a produção continua em 1.5.3, a 1.5.4 está em rascunho na faixa interna com o erro do envio anterior, a faixa interna está inativa e sem lista de testadores e a página Assinaturas informa que o app ainda não tem assinaturas. O formulário de redefinição foi preparado com motivo **Other** e depois concluído pelo proprietário. A página de assinatura passou a oferecer **Cancel request** e desabilitar **Request reset**, junto ao aviso do prazo de ativação; nenhum desses controles foi acionado durante a conferência.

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

## Registro da execução de 12/12/2026 — publicação Android

**Registro histórico, complementado pela atualização de 14/12 acima.** O cancelamento encontrado no registro de atividades impede usar o prazo antigo como comprovação de ativação. Os caminhos Desktop abaixo descrevem a organização daquela data; a pasta privada atual fica em `C:/Users/kaiqu/Documents/Chaves SobraAi`.

Este registro descreve as ações do agente nesta sessão. O código estava na `main`, revisão `7e55425`, com o commit anterior `a470d0a` e diretório de trabalho limpo antes desta documentação. O checkout usado foi `C:/Users/kaiqu/Desktop/Projetos/SobraAi`. A versão Android configurada era `1.5.4`, `versionCode 154`.

### Erros do agente e limites da evidência

1. O agente interpretou o pedido inicial como continuação da recuperação da chave e abriu o formulário de redefinição antes de verificar a notificação de uma solicitação existente. Selecionou “Esqueci a senha do keystore” e pediu ao usuário que enviasse o PEM. Esse encaminhamento foi inadequado diante da informação do usuário de que a troca já havia sido solicitada.
2. As ações do agente no formulário ficaram na abertura e seleção do motivo. O agente não fez upload do PEM nem clicou em “Solicitar”. Na consulta posterior, o formulário já estava fechado. A notificação comprova que o Google recebeu uma solicitação em 12/12/2026. A evidência coletada não identifica quem a submeteu nem permite atribuir ao agente a criação ou o reinício desse prazo.
3. O agente deveria ter lido a notificação antes de afirmar o estado da ativação e antes de tentar enviar o AAB. O envio recusado confirmou a divergência de certificados, mas poderia ter sido evitado com a leitura prévia do aviso.
4. A primeira execução do Gradle incluiu `:app:testReleaseUnitTest`, tarefa ausente neste projeto. A execução falhou antes do build. O agente repetiu com as tarefas disponíveis, e a execução seguinte passou.
5. A primeira leitura do certificado pelo keytool falhou na formatação da mensagem em português. A repetição com idioma inglês retornou os dados do certificado. O arquivo permaneceu utilizável.
6. A conexão com o navegador inicialmente falhou porque o diretório de trabalho antigo estava ausente. O agente recriou a pasta vazia `C:/Users/kaiqu/Documents/Projetos/SobraAi` e reconectou a ferramenta. O checkout continuou na pasta Desktop.

### Passo a passo executado

1. Conferiu o Git e identificou a integração de assinaturas Google Play no commit `7e55425`. Leu as regras de publicação Android e o roteiro de Google Play Billing.
2. Localizou a chave nova `upload-sobraai.jks`, com alias `upload`, e o certificado `upload_certificate.pem` em `C:/Users/kaiqu/Desktop/Projetos/Chaves SobraAi/key playstore`.
3. Leu os metadados públicos e comparou os certificados. O SHA-1 da chave nova e do PEM corresponde a `10:FF:F5:18:31:F6:85:F9:E0:52:1C:A4:24:06:95:09:43:BC:A3:BD`.
4. Testou somente as duas senhas candidatas fornecidas pelo usuário. Conseguiu abrir o keystore novo e sua chave privada. As senhas foram salvas na pasta de chaves e não aparecem neste documento.
5. Executou, dentro de `mobile/`, `.\gradlew.bat harnessVerify :app:lintRelease :app:bundleRelease --no-daemon --console=plain`. A execução passou, incluindo testes JVM, lint debug/release, build Android, verificação da apresentação comum e compilação KLIB iOS. Isso não executou o app no celular, pagamentos de teste, Swift/Xcode ou testes em iPhone.
6. Assinou o AAB com a chave nova e alias `upload`, usando senhas passadas ao jarsigner por variáveis de ambiente do processo. Executou a verificação da assinatura com resultado `jar verified`. Os avisos de certificado autoassinado e ausência de timestamp foram exibidos.
7. No Play Console, abriu o app `br.com.sobraai.app`, criou um rascunho na faixa interna e preencheu nome `1.5.4` e notas em pt-BR sobre assinatura mensal/anual e melhorias na tela de planos.
8. Fez upload do AAB assinado. O Google recusou o pacote porque esperava o certificado antigo, SHA-1 `AB:A2:A1:34:EB:8B:6C:64:45:7E:4E:F9:F5:D5:14:8D:F5:65:97:41`.
9. Testou as mesmas duas senhas candidatas na chave antiga `key`, alias `key0`. Nenhuma abriu a chave privada antiga.
10. Removeu da composição do rascunho o pacote que tinha sido recusado e salvou o nome e as notas. O Play Console mostrou “Alterações salvas”. O rascunho está sem AAB aceito.
11. Reabriu Assinatura de apps e leu a notificação “Recebemos uma solicitação para redefinir sua chave de upload”. O aviso informa a nova impressão digital e a ativação em `Dec 14, 2026, 3:16 PM UTC`, equivalente a **14/12/2026 às 12h16 em Brasília**. Também informa que uploads de novos AABs e APKs ficam bloqueados até esse horário.
12. Registrou o prazo no arquivo privado `Google Play/Chave de upload atual/STATUS - ativacao Google Play.txt`, dentro da pasta de chaves. Deixou aberta a notificação no navegador.

### Organização dos arquivos privados

Por pedido do usuário, as permissões existentes foram mantidas. As senhas foram guardadas em texto para uso em diferentes PCs. Os arquivos originais foram preservados, e as cópias das chaves foram comparadas por hash. A organização final e os caminhos atuais estão registrados no fim desta seção.

- `Google Play/Chave de upload atual/` contém o JKS novo, o PEM, o arquivo “LEIA-ME - senhas e assinatura.txt” e o registro de ativação.
- `Google Play/Chave antiga/` contém o arquivo `key`. A senha antiga continua desconhecida.
- `Google Cloud/Play Integrity/` contém uma cópia da credencial JSON já existente na pasta.
- `Cloudflare/` contém uma cópia do arquivo de chaves já existente.
- `VM producao/` contém uma cópia da chave SSH PuTTY da VM.
- `Backup assinatura Android 2026-12-12/` preserva outra cópia conferida das chaves e das senhas validadas.
- `LEIA-ME - organizacao das chaves.txt` descreve as pastas.
- A cópia temporária criptografada das senhas, usada no processo de assinatura, foi removida após o uso. O arquivo definitivo permanece na pasta de chaves.

### Artefato preparado e rascunho

AAB assinado em `mobile/app/build/outputs/bundle/release/sobraai-1.5.4-upload-signed.aab`, com 9.105.063 bytes.

SHA-256 do AAB `E36C741F77273B775D56DFD8F146CCF88721FDC6F78704B25DEFF18AB6BADE44`.

[Rascunho da faixa interna](https://play.google.com/console/u/0/developers/5176627783640493800/app/4973935979289511628/tracks/4701536665454134452/releases/2/prepare).

[Assinatura de apps e notificações](https://play.google.com/console/u/0/developers/5176627783640493800/app/4973935979289511628/keymanagement).

### O que falta terminar, na ordem

1. A chave de 14/12 foi confirmada ativa em 16/12, conforme o [guia atualizado](android-upload-key.md). Não solicitar outra troca.
2. Conferir código e `versionCode`, concluir as verificações de release e preparar o AAB com a chave ativa. O hash histórico do pacote de 12/12 não comprova assinatura pela chave de 14/12.
3. Enviar o AAB assinado ao rascunho interno e confirmar que o Google o aceita. Resolver os erros que o Console eventualmente apresentar.
4. Configurar os testadores da faixa interna e as contas de teste de licença, revisar e disponibilizar a versão interna.
5. Conferir a configuração de produção do Google Play Billing. O roteiro exige migration 14, credencial própria da API do Google Play, permissões da conta de serviço, notificações Pub/Sub e catálogo `premium` com planos base `monthly` e `yearly`. A configuração efetiva desses itens não foi revalidada nesta sessão. As evidências anteriores da migration 14 e do Pub/Sub estão no início deste documento e precisam ser conferidas durante os testes. Seguir o [roteiro de Google Play Billing](../backend/docs/google-play-billing.md).
6. Instalar pela faixa interna e validar mensal/anual, preços, aprovação, compra pendente, recusa, cancelamento da compra, restauração, renovação, encerramento da renovação e acesso na mesma conta da Web. Conferir biometria, sessão, arquivos e demais recursos do candidato.
7. Registrar os resultados e comparar os recursos das variantes Android com o candidato da loja, conforme as regras do projeto. O build aprovado ainda não demonstra essa paridade em aparelho.
8. Promover para produção o mesmo AAB validado na faixa interna e acompanhar a análise do Google. A atualização só pode ser descrita como publicada depois de o Console confirmar a distribuição.

### Estado ao encerrar este registro

A nova chave foi validada localmente, e o Google informou a data futura de ativação. O AAB está assinado e pronto para novo envio. O rascunho está salvo sem pacote aceito. **A atualização ainda não foi publicada.** Hoje não houve alteração de código, commit, push, deploy de backend, migration, publicação de Web ou compra real nesta execução.

### Organização atual da pasta de chaves em 12/12

A pasta privada `C:/Users/kaiqu/Desktop/Projetos/Chaves SobraAi` contém `Google Play`, `Google Cloud`, `Cloudflare` e `VM producao`. A chave para novos builds, o certificado, as senhas validadas e o prazo de ativação ficam em `Google Play/Chave de upload atual`.

Após o usuário pedir a simplificação, nove cópias idênticas foram comparadas por SHA-256 com os arquivos mantidos e removidas. As pastas vazias de histórico e backup foram retiradas. Todos os arquivos exclusivos foram preservados. Os caminhos históricos descritos anteriormente registram etapas anteriores da organização.

A chave antiga permanece em `Google Play/Chave antiga - temporaria/key`. Sua senha continua desconhecida. A condição para retirá-la é o Google aceitar um AAB assinado com a chave nova. A pasta atual tem um único índice `LEIA-ME - organizacao das chaves.txt` e um inventário `INVENTARIO SHA256.txt`. As senhas permanecem no arquivo privado em texto, com as permissões existentes, conforme pedido do usuário. A sincronização com o TeraBox ainda precisa ser conferida. A credencial específica de Google Play Billing não foi localizada nessa pasta. A credencial de Play Integrity foi preservada.

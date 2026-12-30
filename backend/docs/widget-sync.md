# Atualização automática dos widgets

## Fluxo

O app publica o snapshot local após alterações confirmadas pela API. Em paralelo,
a migration 15 registra uma revisão por usuário na mesma transação dos dados.
O dispatcher consulta as revisões a cada dez segundos e envia uma invalidação
sem valores financeiros pelo FCM ou APNs. O aparelho então busca um snapshot
atual na API. WorkManager, timelines WidgetKit e BGAppRefresh recuperam avisos
que não chegaram, com solicitação de intervalo de trinta minutos.

Os sistemas operacionais controlam a execução e a entrega. Essa composição não
oferece atualização instantânea garantida, nem funciona sem conexão. O horário
exibido no widget é o da última consulta confirmada, não o momento do redesenho.

## Contrato HTTP

Todas as rotas usam HTTPS e não devem ser armazenadas por caches intermediários.
A URL base do mobile continua sendo a mesma, sem adicionar `/api` à configuração.

### Registrar ou renovar a instalação

`PUT /api/widgets/device`, com `Authorization: Bearer <sessão do app>`:

```json
{
  "installation_id": "identificador-aleatorio-da-instalacao",
  "platform": "android",
  "push_token": "token-do-provedor-ou-vazio",
  "push_environment": "production"
}
```

`platform`: `android`, `ios` para push silencioso do app anterior ao iOS 26, ou
`ios_widget` para WidgetKit push no iOS 26+. Ambiente: `production` ou `sandbox`.

Resposta 200:

```json
{
  "widget_token": "credencial-aleatoria-de-leitura",
  "expires_at": "2027-01-01T12:00:00Z",
  "refresh_after_seconds": 1800
}
```

A data acima é ilustrativa. A autorização nunca ultrapassa o vencimento da
sessão autenticada que a emitiu. O teto adicional é de noventa dias. O login
atual do projeto continua com a validade existente de sete dias; ela não foi
ampliada. Registro repetido na mesma instalação rotaciona a credencial anterior.
Trocar de conta também substitui o vínculo dessa instalação.

### Consultar os widgets

`GET /api/widgets/data/snapshot?month=12&year=2026`, com
`Authorization: Widget <widget_token>`.

Retorna o formato `FinanceWidgetSnapshot` versão 1, incluindo valores monetários
formatados, cinco fontes, horário de confirmação e status das categorias. Usa as
mesmas consultas e regras financeiras dos relatórios, em uma transação de leitura
repeatable-read. Não recebe `user_id` do cliente. O acesso Premium é confirmado
no servidor a cada consulta; contas sem acesso recebem `premium_required` e uma
lista vazia de categorias. Não há token de login nem identificação pessoal no
snapshot.

Continuam disponíveis `GET /api/widgets/data/summary` e
`GET /api/widgets/data/categories` para consultas restritas nos contratos dos
relatórios existentes. A credencial Widget não é aceita nas rotas gerais da API.

### Token de push e revogação

`PUT /api/widgets/data/push`, com autorização Widget:

```json
{"push_token":"novo-token","push_environment":"production"}
```

Repetir o mesmo token e ambiente não gera outra invalidação. Isso evita um ciclo
push → consulta → novo push. Um token diferente reativa a entrega pendente.

`DELETE /api/widgets/data/device`, com autorização Widget, revoga a instalação.
Credenciais inválidas, expiradas ou de usuário bloqueado recebem 401. Falhas de
infraestrutura recebem 503; o cliente conserva o cache sem alterar seu horário.

## Persistência e privacidade

O banco armazena apenas o SHA-256 da credencial Widget. Ela só autoriza leitura
dos widgets e alteração/revogação do próprio registro de push. Nunca é aceita
como Bearer de login. O acesso bloqueado é conferido em cada consulta.

O Android armazena as credenciais e revogações pendentes em arquivo AES-GCM,
com chave no Android Keystore e fora dos backups. O iPhone usa um item de
Keychain compartilhado exclusivamente entre os targets autorizados, acessível
após o primeiro desbloqueio e somente neste aparelho. O JWT do app não é gravado
nesses armazenamentos de widget; no iPhone ele passa transitoriamente pela ponte
nativa para registrar a credencial restrita.

Logout, ocultação de valores, bloqueio de uma nova instância por biometria e troca
de conta retiram a autorização local imediatamente. A revogação remota é tentada
e conservada para nova tentativa quando há falha de conexão. Respostas antigas
são descartadas quando a autorização ou o snapshot local muda durante a consulta.
A revogação remota de um aparelho offline só pode ocorrer quando ele se conectar;
a credencial também fica sujeita ao vencimento da sessão.

## Fila e cobertura das alterações

`widget_revisions` agrega as alterações do usuário. Triggers cobrem despesas,
rateios, rendas, categorias, preferências de saldo, cortesias e assinaturas
Premium, compras Google Play e mudanças de papel/bloqueio. Patrimônio é separado
do saldo mensal e não participa desses widgets. Atualização de atividade do
usuário não gera invalidações.

Cada instalação mantém a revisão entregue, tentativas e uma lease. A retirada é
atômica com `FOR UPDATE SKIP LOCKED`, permitindo mais de um processo de API.
Falhas recebem recuo exponencial, limitado a 256 minutos; provedor não configurado
é tentado após cinco minutos. Token confirmado como inválido pelo provedor tem
seu push desativado. Aceitação pelo provedor não comprova entrega ou redesenho no
aparelho. Alterações revertidas por rollback não geram revisão persistente.

## Configuração do backend

Os valores reais e arquivos privados ficam fora do Git. Não reutilizar a
credencial de Play Integrity ou a chave de upload Android como credencial FCM.

| Variável | Uso |
| --- | --- |
| `WIDGET_FCM_CREDENTIALS_FILE` | Arquivo privado da conta de serviço autorizada a enviar FCM HTTP v1 |
| `WIDGET_FCM_PROJECT_ID` | Projeto Firebase correspondente ao app Android |
| `WIDGET_APNS_KEY_FILE` | Chave APNs privada em PEM/P8 |
| `WIDGET_APNS_KEY_ID` | Identificador da chave APNs |
| `WIDGET_APNS_TEAM_ID` | Equipe Apple dessa chave |
| `WIDGET_APNS_TOPIC` | Bundle ID do host iOS em produção |
| `WIDGET_APNS_SANDBOX_TOPIC` | Bundle ID Debug, quando diferente do host de produção |

O sender acrescenta `.push-type.widgets` ao tópico somente para `ios_widget`.
Usa prioridade normal FCM, APNs priority 5 e expiração de uma hora. Os pushes não
contêm saldos, categorias, nomes, JWTs ou credenciais Widget. Sem as configurações
do provedor, as consultas periódicas continuam possíveis; o envio real de push
permanece indisponível e a revisão não é marcada como entregue.

## Configuração Android

No `mobile/local.properties` ignorado, configurar os dados públicos do app
Firebase registrado para `br.com.sobraai.app`:

```properties
WIDGET_FIREBASE_APPLICATION_ID=application-id-do-firebase
WIDGET_FIREBASE_API_KEY=api-key-do-cliente-firebase
WIDGET_FIREBASE_PROJECT_ID=project-id-do-firebase
WIDGET_FIREBASE_SENDER_ID=sender-id-do-firebase
```

Os dados vêm do `google-services.json` do app correspondente ao pacote Android:

| Propriedade local | Campo do JSON |
| --- | --- |
| `WIDGET_FIREBASE_APPLICATION_ID` | `client[].client_info.mobilesdk_app_id` |
| `WIDGET_FIREBASE_API_KEY` | `client[].api_key[].current_key` |
| `WIDGET_FIREBASE_PROJECT_ID` | `project_info.project_id` |
| `WIDGET_FIREBASE_SENDER_ID` | `project_info.project_number` |

Selecionar o cliente cujo `client_info.android_client_info.package_name` coincide
com o pacote do aplicativo. Preservar `API_BASE_URL`, `sdk.dir` e demais opções
locais. Não adicionar Analytics ou o plugin Google Services para esse fluxo de
inicialização manual; a dependência FCM já está presente no projeto.

O app inicializa o Firebase com essas opções. Nenhuma chave privada de conta de
serviço vai para o APK. Sem a configuração cliente, FCM fica inativo e o
WorkManager continua sendo a recuperação periódica. O primeiro login/desbloqueio
é necessário para registrar a instalação. Atualizações não iniciam o app nem
solicitam permissão para exibir notificações: são mensagens de dados para widgets.

## Configuração Apple

Os dois targets usam App Groups e Keychain compartilhado. A ativação de push
exige também Push Notifications nos dois targets.
O host também declara `fetch`, `remote-notification` e o identificador permitido
do BGAppRefresh. Debug usa o ambiente de desenvolvimento; release usa produção.
Os perfis de provisionamento precisam conter essas capabilities. Um build sem
assinatura não comprova esse provisionamento.

No iOS 26+, a extensão recebe o token pelo `WidgetPushHandler`. No iOS 15–25,
o host registra APNs e processa o push silencioso. As timelines consultam a API
também no iOS antigo, independentemente de o app principal estar em execução.
Fechamento forçado, modo de baixo consumo, ausência de rede e restrições do
sistema podem adiar ou impedir a recuperação em segundo plano.

## Pendências e independência da conta Apple — 30/12/2026

O responsável pelo projeto informou que não tem uma conta Apple disponível em casa
e não pode depender da conta da empresa. A equipe D&O usada na instalação local
anterior não é uma dependência operacional autorizada para a continuidade do
SobraAi. Não criar chaves APNs, habilitar serviços, publicar o app ou renovar
provisionamento nessa equipe por inferência.

- Obter uma Conta Apple própria do responsável/projeto, com Apple Developer Program
  ativo e permissões de assinatura/App Groups/Keychain/Push. A Personal Team gratuita
  não atende à configuração completa dos widgets com App Groups.
- Configurar os identificadores, grupo compartilhado, perfis e chave APNs nessa
  equipe própria. A troca de equipe gera outro Bundle ID Debug e pode exigir nova
  autenticação; não remover automaticamente o app atual nem seus dados.
- O push Apple fica desativado por padrão. Para ativá-lo depois, configurar no
  `mobile/iosApp/Configuration/Local.xcconfig` ignorado:

```xcconfig
WIDGET_REMOTE_PUSH_ENABLED = YES
WIDGET_PUSH_SWIFT_CONDITION = WIDGET_REMOTE_PUSH
WIDGET_SIGNING_ENTITLEMENTS = Configuration/WidgetsPush.entitlements
```

Esses valores precisam ser os mesmos nos dois targets. O perfil usado deve
conter Push Notifications e os grupos exigidos. A configuração padrão usa
`Widgets.entitlements`, com App Groups e Keychain, e não solicita registro APNs.
A recuperação por consulta/timeline permanece no código.

- O projeto Firebase, o app Android, a conta dedicada e as configurações locais
  do cliente/servidor estão preparados conforme o registro abaixo. Android não
  depende de uma Conta Apple.
- O backend foi publicado com a migration 15 conforme o registro abaixo.
- Homologar push real, consultas em segundo plano e renovação/revogação em Android
  e iPhone. Builds e transportes simulados não comprovam entrega real.

A atualização local solicitada pode reaproveitar os artefatos de assinatura já
existentes no Mac, sem autorizar criação de novos recursos na conta empresarial.
Isso é uma instalação temporária de desenvolvimento e não uma solução permanente
ou independente da conta usada para assinar. Novas assinaturas/renovações exigirão
uma equipe disponível; não prometer funcionamento indefinido.

## Instalação local de 30/12/2026

A atualização foi compilada para o iPhone de Kaiqui e instalada com o mesmo Bundle
ID Debug e os artefatos locais de assinatura usados anteriormente. Não foram
criados perfis, habilitados serviços nem realizadas operações de provisionamento
remoto na conta empresarial. O pacote foi conferido com push desativado, sem
entitlement APNs, preservando App Groups e Keychain compartilhado.

O certificado de assinatura usado vence em **26/10/2027**; o perfil incorporado
vence em **30/12/2027**. Vale o prazo que vencer primeiro, sujeito a revogação.
A instalação não é permanente nem transfere a titularidade para uma conta própria.
As atualizações automáticas via novos endpoints dependem da publicação do backend;
Firebase/APNs e entrega real continuam pendentes. A interface no aparelho deve
ser conferida pelo usuário, além das evidências de instalação e execução.

## Configuração Firebase — 30/12/2026

Firebase foi vinculado ao projeto Google Cloud existente `sobraai-play-integrity`
(SobraAi Play Integrity), na conta própria do responsável, com aceitação dos
termos autorizada expressamente. Google Analytics permaneceu desativado e o
console confirmou o plano gratuito Spark. Não foi habilitado serviço pago nem
feito upgrade de faturamento.

O app Android `br.com.sobraai.app`, apelido SobraAi Android, está cadastrado.
A página Cloud Messaging confirmou a API FCM HTTP v1 ativada; a API legada
permaneceu desativada. Isso prepara o provedor, mas não ativa o envio no backend
nem comprova entrega em aparelho.

A conta dedicada `sobraai-widgets-fcm` foi criada com o papel
`roles/firebasecloudmessaging.admin`, sem reutilizar contas de Play Integrity,
Billing ou a conta ampla Admin SDK. A chave foi gerada localmente e apenas o
certificado público foi importado pelo console, conforme o
[fluxo oficial do Google](https://docs.cloud.google.com/iam/docs/keys-upload).
A chave inicial, cujo download não retornou arquivo local, foi excluída com
autorização expressa; apenas a chave local permanece ativa nessa conta.

O JSON privado está na pasta de chaves do projeto em Downloads, no subdiretório
`Firebase Widgets`, com permissões 700 na pasta e 600 nos arquivos privados.
O `backend/.env` ignorado foi preparado com as duas opções FCM, apontando para
esse JSON. Não foi iniciado servidor nem alterada a configuração de produção.
O certificado importado vence em **30/12/2027 às 18:35:27 UTC**: rotacionar a
chave e atualizar o ambiente antes dessa data para preservar o envio.

A autenticação OAuth e uma chamada FCM HTTP v1 com `validate_only=true`
retornaram HTTP 200. Esse teste confirma a credencial e a permissão de envio,
sem entregar mensagens. Não comprova registro, consulta ou redesenho em aparelho.
O loader real `NewSenderFromEnv` também leu o `.env` local e autenticou com a
mesma chave em uma verificação finita, sem iniciar a API ou exibir tokens.

O responsável forneceu o `google-services.json` baixado manualmente. O projeto
e o pacote Android foram conferidos antes de preencher as quatro propriedades
em `mobile/local.properties`, preservando todas as opções anteriores. Uma cópia
do JSON e um backup da configuração anterior foram guardados na mesma pasta de
chaves, com permissão 600. Nenhum valor de configuração foi colocado no Git.

O `harnessIos` passou com essa configuração: APK debug, Lint, testes JVM,
compilação KMP e link dos frameworks Apple. Os relatórios registram 393 testes
JVM sem falhas, erros ou testes ignorados; tarefas inalteradas podem reutilizar
resultados. As quatro opções foram conferidas no BuildConfig e no DEX do APK,
e a chave privada/identidade do servidor não estão no pacote. Isso não comprova
obtenção de token FCM ou entrega no aparelho.
O build Xcode Debug para simulador ARM64, sem assinatura e sem iniciar simulador,
também passou, com a extensão incorporada e App Groups/identificadores coerentes.
O roteiro `check-widgets.sh --build` limita `ARCHS` a ARM64, como os targets KMP
mantidos no projeto, evitando a tentativa genérica de incluir Intel.

O repositório `Kaiquii/SobraAi` foi consultado e estava **público**. Nenhuma
chave privada foi incluída no Git; o pedido de enviá-la pressupunha que ele fosse
privado. Não alterar a visibilidade do repositório por inferência.

Em produção, as duas opções FCM foram repassadas ao container e o JSON foi
montado somente para leitura no caminho interno configurado. O `.env` do host,
por si só, não acrescenta variáveis ou arquivos ao container.

Permanecem pendentes a instalação/homologação Android, a validação do mesmo AAB
na faixa interna antes de promover à Google Play e o provisionamento APNs próprio.

O papel de envio segue a [orientação oficial do FCM](https://firebase.google.com/docs/cloud-messaging/control-access).
Ele concede acesso ao serviço de mensagens; a chave deve ficar somente no
servidor, com acesso restrito. Não incorporar a chave privada no APK.

## Publicação em produção — 30/12/2026

A publicação e a migration 15 foram autorizadas expressamente pelo responsável.
Release operacional: `widgets-20261230184819`. Imagem ativa:
`sha256:efdba822ac111875418cd1d570cc011a850b97f83ccd1cca097350366d2f8dc7`.

O banco estava na versão 14. O backup completo, o schema, a listagem de
`pg_restore` e os checksums foram preservados na pasta privada dessa release.
Uma cópia privada do backup foi guardada localmente fora do Git, com SHA-256
conferido. O dump foi restaurado em PostgreSQL 15 descartável, sem rede ou portas,
e a migration foi ensaiada nessa cópia. As contagens de nove tabelas existentes
permaneceram iguais; as duas tabelas novas vazias e os nove triggers foram
conferidos antes de aplicar a migration em produção.

O CLI oficial aplicou somente a versão 15, com limites de espera por lock e
execução. O banco passou a ter quinze migrations aplicadas. A imagem foi montada
com binários Linux AMD64 estáticos e o runtime anterior, preservando todas as
variáveis e montagens de uploads, Play Integrity e Google Play Billing.

A candidata foi validada em outra porta local antes da troca do Nginx. A primeira
tentativa detectou montagens existentes ausentes; o container candidato foi
recriado com todas elas antes de receber tráfego público. O teste FCM executado
pela VM com o loader real retornou HTTP 200 em `validate_only`, sem entrega.

Após `nginx -t` e reload, o endpoint HTTPS público respondeu 200 em
`/api/app-version?platform=android`. Registro de widgets, snapshot e resumo
financeiro responderam 401 sem credencial, preservando o controle de acesso.
O iPhone instalado realizou registro e consulta de snapshot com HTTP 200, e o
responsável confirmou que os dados apareciam normalmente no app e nos widgets.

Na conferência, registros concorrentes do cliente mostraram rotação e revogação
da credencial mais recente. O cliente Apple passou a enfileirar autorizações;
Android usa exclusão mútua e descarta gerações antigas antes do registro. Uma
credencial Apple com acesso invalidado não é reutilizada pelo prazo de cache.
A regressão Swift verifica a ordem e a ausência de operações simultâneas.
Após reinstalar o cliente corrigido, um registro `ios_widget` permaneceu ativo,
com duas consultas de snapshot HTTP 200 confirmadas na produção.

O retorno de tráfego foi preparado para a instância anterior, que permaneceu
rodando. Esse retorno não exige restaurar o banco. A imagem antiga não deve ser
reiniciada com o schema 15: seu validador rejeita migrations desconhecidas.
Rollback de schema ou restauração do banco exige nova decisão explícita e não
foi executado. Configurações, inspeções, logs e comandos operacionais com dados
privados permanecem fora do Git.

O iPhone recebeu um build Debug com o mesmo Bundle ID e assinatura local
existentes, preservando App Groups e Keychain. Build, instalação, abertura e
processos do host/extensão foram conferidos. APNs permanece desativado; os
widgets Apple usam consulta e timeline, sujeitos aos horários do sistema.
Entrega real FCM no Android e funcionamento prolongado em segundo plano ainda
exigem homologação nos aparelhos.

## Publicação e rollback

Novas publicações, alterações na VM, configurações de provedores ou migrations
no banco remoto dependem de autorização específica para cada operação.

Para publicação autorizada: configurar os provedores, fazer backup verificável,
aplicar `migrate up` antes do novo binário, publicar o backend e então os clientes.
Conferir status da migration 15 e a fila com os dispositivos de teste. Não exibir
credenciais, push tokens ou arquivos privados em logs de diagnóstico.

O binário anterior rejeita migrations desconhecidas. Para retornar a ele, não
basta trocar a imagem. Com a API parada, após backup e autorização específica,
executar em transação: remover os triggers `widget_refresh` nas oito tabelas
listadas acima, `widget_access_refresh` em `users`, a função
`enqueue_widget_refresh`, as tabelas `widget_devices` e `widget_revisions`, e o
registro de versão 15 de `schema_migrations`. Isso remove apenas a infraestrutura
nova de widgets, incluindo suas credenciais, e exige novo registro dos clientes.
Não executar esse rollback automaticamente. Alternativamente, manter o novo
schema/binário e desativar os provedores enquanto se investiga o problema.

## Verificações

- `sh backend/scripts/test.sh`: formato, vet, build e suíte unitária com cobertura.
- `go test -race -tags=widgetintegration ./internal/widgets -count=1`: integração
  com PostgreSQL descartável escolhido por `WIDGET_TEST_DSN`, em loopback e banco
  `sobraai_widget_test`. O teste recria o schema desse banco exclusivo.
- `WIDGET_CONTRACT_OUT` permite exportar o snapshot sintético da integração para
  conferir o contrato Swift. Nunca apontar esse teste para outro banco.
- `mobile/iosApp/check-widgets.sh --test-data`: decodificação do contrato,
  privacidade, Premium, período e horário sem iniciar simulador.
- `harnessIos`, verificação Swift e build Xcode: Android/KMP, frameworks e host.

A homologação real precisa de FCM/APNs configurados e backend publicado. Conferir
mudanças pelo app e Web, dois aparelhos da mesma conta, conta diferente, retorno
de modo avião, expiração de sessão, ocultação, logout, bloqueio biométrico,
virada de mês, categorias Premium e retomada após atraso do sistema. Medir o tempo
entre alteração, aceitação pelo provedor, consulta e redesenho; esses são eventos
distintos. Não afirmar entrega real ou funcionamento contínuo com base nos mocks.

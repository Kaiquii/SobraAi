# Widgets na tela inicial

Restante do mês, Categorias, Resumo financeiro e Restante por fonte são widgets
do sistema, fora da aplicação. O desenho aprovado está na
[referência visual](images/widgets-layout.png), com dados fictícios; tamanhos e
áreas úteis se adaptam às famílias nativas de cada sistema.
Não acrescentam cards, telas financeiras ou funcionalidades de orçamento ao app.

APK de teste, fontes para Mac e roteiro de instalação estão no
[guia de teste em aparelhos](testar-widgets.md). O empacotamento é feito por
`scripts/prepare-widget-tests.ps1`; `iosApp/check-widgets.sh` permite verificar
tipos Swift e compilar para um destino genérico de simulador, sem iniciá-lo.

## Dados e atualização

Os contratos de `GET /api/reports/summary` e `GET /api/reports/categories` e as regras
financeiras existentes são preservados. A atualização em segundo plano usa as
rotas específicas descritas no contrato backend dos widgets.
O mês é sempre o atual do aparelho, independentemente do mês selecionado no app.
Restante do mês mostra Salário e Adiantamento em destaque, com Renda extra, VA e
VR na faixa inferior. Restante por fonte preserva a consulta de uma fonte isolada.
Resumo financeiro usa o degradê azul/índigo e mostra disponível, recebido e gasto.
`total_geral_disponivel` vem diretamente da API: exclusões de VA/VR não são
recalculadas. Valores negativos são preservados e destacados.

`shared/.../core/widgets/FinanceWidgets.kt` prepara um snapshot versionado com
valores já formatados pelo mesmo formatador monetário da aplicação. Não contém
token, e-mail, nome nem credenciais. Uma resposta de outro mês, valores não finitos,
respostas atrasadas e resultados de sessões anteriores não são publicados.
Uma expiração recebida por uma consulta cancelada ou de uma sessão anterior
também não solicita logout da conta atual.

Categorias usa os agregados do mesmo relatório Premium do app, selecionando os
três maiores por valor, com desempate pelo ID. IDs distintos com o mesmo nome
continuam distintos. Não consulta lançamentos paginados nem inventa limites de
orçamento. Falha do relatório não bloqueia os saldos; falha do resumo não impede
mostrar categorias confirmadas para o mesmo período. Um mês vazio só é apresentado
após consulta bem-sucedida, sem tratar erros como ausência de gastos.

O acesso às categorias é confirmado pela mesma consulta Premium da sessão.
Verificação pendente, indisponibilidade ou perda de acesso remove o conteúdo
protegido do snapshot. Contas sem acesso veem o aviso Premium. Uma recusa 403
também descarta os dados anteriores; erros transitórios podem conservar os dados
da mesma conta/período com indicação de desatualização. A API continua impondo
a autorização. A extensão não usa papel do perfil ou dados locais para liberar acesso.

`FinanceWidgetEffects` consulta o resumo após alterações confirmadas, ao abrir/desbloquear
ou retomar o app, e a cada minuto enquanto está em primeiro plano. Essa atualização
local continua chegando aos widgets nas duas plataformas.

A recuperação não depende apenas do app aberto. O backend registra revisões na
mesma transação financeira e envia uma invalidação por FCM/APNs. Os widgets buscam
o snapshot restrito da conta. Android usa WorkManager com solicitação periódica de
trinta minutos; iPhone consulta na timeline WidgetKit e também usa BGAppRefresh.
No iOS 26+, há push direto para a extensão; nas versões anteriores, o host recebe
o aviso silencioso. Nenhum push contém valores financeiros ou token de login.

O horário “Atualizado às” corresponde à última consulta confirmada. Falha de rede
ou do servidor conserva o cache e seu horário; o mês anterior nunca é apresentado
como pertencente ao novo. Não há garantia de intervalo exato ou atualização
instantânea, pois os sistemas operacionais controlam a execução.

Autorizações são processadas em série nos dois hosts. O iPhone aguarda a operação
anterior antes de registrar ou revogar uma credencial; Android usa exclusão mútua
e descarta gerações antigas antes do registro. Mudanças simultâneas de sessão,
privacidade e verificação Premium não devem rotacionar a credencial usada por uma
requisição mais recente. Acesso Apple invalidado força novo registro na próxima
autorização, sem reutilizar a credencial pelo prazo de cache.

Registro, credencial restrita, renovação, revogação, fila, configuração dos
provedores, publicação e rollback estão no [contrato backend](../../backend/docs/widget-sync.md).
A sessão expirada continua exigindo autenticação; o acesso do widget não prolonga
o vencimento do login.

## Privacidade e sessão

Ocultar valores no app remove os valores do snapshot, inclusive os textos que
poderiam ser lidos por acessibilidade. Logout, sessão expirada, bloqueio biométrico
de uma nova instância e troca de conta invalidam os dados publicados. Cancelamento
de biometria mantém o widget sem valores. Alternar aplicativos com sessão já
desbloqueada preserva o snapshot, conforme o comportamento existente da sessão.

Os valores são visíveis por padrão, sem confirmação por widget.
A privacidade global do app prevalece, inclusive nos widgets já instalados.
No iOS 15/16, a galeria oferece uma opção fixa para cada fonte e os três outros tipos, com
valores visíveis quando a privacidade global permitir. Os campos SwiftUI são
marcados como sensíveis ao sistema.

## Espaço e atualização dos textos

Os quatro widgets reservam o espaço do aviso mesmo quando ele está vazio.
Entrar, atualizar os dados, ocultar valores ou sair da conta não deve deslocar
os saldos para fora do cartão. O aviso ocupa uma linha; o Android mantém o
texto completo para acessibilidade mesmo quando o launcher o trunca visualmente.

No iPhone, cada conteúdo usa a altura disponível dentro das margens do WidgetKit.
Cabeçalhos, linhas financeiras, faixa inferior e avisos têm espaço próprio.
Os valores monetários usam um único texto com atributos, preservando o prefixo
menor, o sinal negativo e a proteção de privacidade. O tamanho respeita também
a altura da linha. As atualizações não interpolam a geometria nem os caracteres
entre o estado sem valores e o estado carregado.

Conferir no aparelho os quatro tipos, tamanhos pequeno/médio/grande suportados,
valores longos e negativos, fonte ampliada e temas claro/escuro. Repetir entrada
com biometria, retorno à tela inicial, atualização e logout: títulos e avisos
devem continuar dentro das margens, sem letras esticadas ou valores sobrepostos.
Renderizações fora do launcher ajudam a revisar os limites, mas não comprovam
a animação real do SpringBoard ou do launcher Android.

Android mantém o snapshot em `noBackupFilesDir`, por escrita atômica. A credencial
de leitura e as revogações pendentes usam AES-GCM com chave Android Keystore. A extensão
Apple lê somente `Library/Caches/finance-widget.json` no App Group, com proteção
até o primeiro desbloqueio e exclusão de backup. Erros de escrita invalidam o
cache em vez de interromper a aplicação.

## Android

`app/.../widgets/AndroidFinanceWidgets.kt` contém os quatro providers RemoteViews,
armazenamento e configuração do sistema. Não usa Compose nem cria uma apresentação
paralela das telas financeiras. `FinanceWidgetRendering.kt` apresenta os quatro
tipos; seus layouts/drawables e cores claro/escuro ficam em `app/src/main/res/`.
Resumo, Categorias e Restante do mês são adicionados diretamente. Somente o
widget individual pede uma fonte; tocar nela conclui a inclusão. Voltar cancela.
Cada instância tem sua própria fonte. Remover uma instância remove suas opções.
A fonte só é salva ao tocar; girar ou voltar antes da escolha não grava nada.

Adicionar pela galeria de widgets do launcher: SobraAí e escolher o tipo.
Somente Restante por fonte pede a escolha da fonte antes de concluir. A reconfiguração pelo launcher depende do Android/launcher. O toque no
conteúdo abre o aplicativo respeitando a autenticação existente. Os providers
são disponibilizados em todas as variantes, incluindo release.

## iPhone e Xcode

O target `SobraAiWidgets` está ligado ao projeto e incorporado em SobraAi.app.
A extensão é SwiftUI/WidgetKit, sem dependência do framework Kotlin. O app publica
o snapshot via `IosFinanceWidgetStore` e `FinanceWidgetBridge`, que escreve o
arquivo e solicita `WidgetCenter.reloadAllTimelines()`.

No iOS 17+, Editar Widget permite escolher somente a fonte do widget individual. No iOS 15/16, escolher a fonte na própria galeria de
widgets; os três outros tipos também estão disponíveis. Restante do mês suporta
médio/grande, Resumo e Categorias pequeno/médio/grande e Restante por fonte
pequeno/médio. O link `sobraai://home` abre o app e
solicita a atualização, sem dispensar biometria ou login.

Ambos os targets precisam da mesma equipe e da capability App Groups, habilitada
no Apple Developer e nos perfis de provisionamento. O projeto usa estes grupos:

- Release: `group.br.com.sobraai.app.ios`.
- Debug: `group.br.com.sobraai.app.ios.dev<DEVELOPMENT_TEAM>`.

`WidgetAppGroup` e `WIDGET_APP_GROUP` devem coincidir no host e na extensão. O
arquivo de entitlements é `Configuration/Widgets.entitlements`. App Groups exige
provisionamento compatível; Personal Team gratuita pode não oferecer a capability.
Não remover o entitlement para declarar os widgets funcionais. A configuração
da conta Apple, assinatura e validação no Mac/iPhone permanecem externas ao build
KLIB Windows. Não foram publicadas versões nas lojas como parte desta tarefa.

## Validação

Executar `harnessVerify`, incluindo `FinanceWidgetsTest`: dados autoritativos,
fontes, negativos, exclusões, codec, falha com dados antigos, mês/ano, logout,
sessão expirada, privacidade, cancelamento e respostas fora de ordem/troca de conta.
Inclui os agregados/top 3, IDs distintos, dados inválidos versus mês vazio,
falhas independentes, restrição Premium, ocultação e expiração tardia do relatório.

No Mac, executar `harnessIos` e o build do scheme SobraAi; ele também compila e
incorpora a extensão. Conferir assinatura de ambos os targets e entitlements no
artefato. KLIB não compila Swift nem certifica WidgetKit/AppIntents.

O usuário confere em Android e iPhone: adicionar múltiplas fontes, editar/cancelar
configuração, ocultar/revelar valores, temas, redimensionamento, fonte ampliada,
TalkBack/VoiceOver, cache vazio, sem conexão, sessão expirada, logout/troca de conta,
biometria e virada de mês/ano. Nenhum aparelho ou simulador deve ser iniciado pela
IA sem pedido explícito. Antes de publicação, aplicar a validação do mesmo AAB na
faixa interna e a validação Apple em aparelho.

Referências: [Android App Widgets](https://developer.android.com/develop/ui/views/appwidgets/overview),
[configuração Android](https://developer.android.com/develop/ui/views/appwidgets/configuration),
[WidgetKit](https://developer.apple.com/documentation/widgetkit),
[configuração Apple](https://developer.apple.com/documentation/widgetkit/making-a-configurable-widget)
e [atualização Apple](https://developer.apple.com/documentation/widgetkit/keeping-a-widget-up-to-date).

## Evidência local desta implementação

- `harnessVerify`: aprovado, incluindo testes JVM, guarda de apresentação única,
  APK debug, Lint e compilação de fontes/testes KLIB iOS ARM64 e simulador ARM64.
- `FinanceWidgetsTest`: 20 testes aprovados, sem falhas ou testes ignorados,
  incluindo as regressões de categorias e restrição Premium.
- Regras do monorepo: 9 testes aprovados; 13 documentos obrigatórios mobile válidos.
- XML de recursos/plists/entitlements e referências, fontes, dependência e
  incorporação da extensão no projeto Xcode conferidos estruturalmente.
- APK debug conferido com `apksigner` e `aapt2`: assinatura válida e presença dos
  quatro providers, layouts, configuração e metadados dos widgets no binário.
- Roteiro Mac com sintaxe shell conferida e recusa explícita de host Windows.
  Scripts Unix preparados com LF para o pacote de fontes, incluindo o Wrapper.
- Não executados neste Windows: compilação Swift/link Apple, provisionamento
  App Groups, execução em aparelhos e validação visual/acessibilidade dos widgets.
  A conferência estrutural não substitui essas etapas. Nenhum AAB ou publicação
  de loja foi realizado.

## Redesign de legibilidade e inclusão — 22/12/2026

As quatro prévias Android usam layouts exclusivos com dados fictícios. No iOS,
placeholder e snapshot de galeria também usam exemplos, nunca dados da conta.
Os dados fictícios não são gravados nem usados na timeline dos widgets instalados.
Os valores principais têm maior destaque, com fontes maiores, contraste reforçado
e largura inicial de quatro células nos widgets gerais. A inclusão não exige
ativar visibilidade: ocultar valores no app continua removendo os dados do snapshot.
Build e testes não certificam aparência no launcher nem execução Apple; conferir
tamanhos, fontes ampliadas, temas, inclusão e reconfiguração nos aparelhos.

### Fidelidade ao mock aprovado

O mock aprovado pelo usuário substitui a composição visual anterior: disponível
centralizado, números e títulos em negrito, divisória no resumo, divisórias entre
as fontes e separadores nas categorias. Layouts reais e prévias usam a mesma
estrutura. O APK de teste desta revisão deve ser distinguido do APK anterior
pelo nome do arquivo e hash, mantendo a versão do aplicativo e a assinatura debug.
A comparação no launcher e a compilação Swift/WidgetKit continuam verificações próprias.

## Pendências de ativação e conta própria

O projeto não deve depender da conta Apple da empresa. É necessária uma conta
própria do responsável/projeto com Apple Developer Program e os recursos exigidos
pelos widgets. O push Apple fica desativado por padrão; assinatura local existente
não equivale à ativação APNs nem à publicação. O backend foi publicado em produção
com a migration 15. O projeto Firebase já está
vinculado, com app Android cadastrado, FCM HTTP v1 ativo, Analytics desativado e
plano Spark. A conta dedicada e a credencial de envio foram criadas e validadas
com FCM `validate_only`, sem entregar mensagens. O JSON fornecido pelo responsável
foi aplicado às quatro opções em `local.properties`, preservando a configuração
existente. O APK debug contém essas opções e não contém a chave do servidor;
`harnessIos` passou com essa configuração. O iPhone atualizado realizou registro
e consulta dos widgets com HTTP 200 no backend publicado. Instalação/homologação
Android, validação prolongada em segundo plano e provisionamento Apple próprio continuam
pendentes conforme o
[registro operacional](../../backend/docs/widget-sync.md#pendências-e-independência-da-conta-apple--30122026).

Em 30/12/2026, o AAB Android `1.5.6`/`156`, com configuração FCM conferida no
artefato release, foi enviado à revisão do Google para produção em 100%. O
proprietário dispensou expressamente a faixa interna para este pacote. A aprovação,
a distribuição e a homologação real em Android continuam pendentes; o envio não
comprova recebimento FCM nem atualização dos widgets no aparelho. Detalhes no
[registro do AAB 156](../../docs/android-upload-key.md#aab-156--30122026).

A instalação de teste de 30/12/2026 reaproveitou a assinatura local anterior,
sem novo provisionamento remoto na conta empresarial. Certificado válido até
26/10/2027 e perfil até 30/12/2027; isso não garante instalação permanente.

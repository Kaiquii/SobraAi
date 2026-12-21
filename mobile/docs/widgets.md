# Widgets na tela inicial

Restante por fonte e Resumo financeiro são widgets do sistema, fora da aplicação.
Não acrescentam cards, telas financeiras ou funcionalidades de orçamento ao app.

APK de teste, fontes para Mac e roteiro de instalação estão no
[guia de teste em aparelhos](testar-widgets.md). O empacotamento é feito por
`scripts/prepare-widget-tests.ps1`; `iosApp/check-widgets.sh` permite verificar
tipos Swift e compilar para um destino genérico de simulador, sem iniciá-lo.

## Dados e atualização

O contrato de `GET /api/summary` e as regras financeiras existentes são preservados.
O mês é sempre o atual do aparelho, independentemente do mês selecionado no app.
Restante por fonte oferece Salário, Adiantamento, Renda extra, VA e VR. O resumo
mostra o disponível geral e os restantes; os tamanhos maiores incluem recebido e
gasto. `total_geral_disponivel` vem diretamente da API: exclusões de VA/VR não são
recalculadas. Valores negativos são preservados e destacados.

`shared/.../core/widgets/FinanceWidgets.kt` prepara um snapshot versionado com
valores já formatados pelo mesmo formatador monetário da aplicação. Não contém
token, e-mail, nome nem credenciais. Uma resposta de outro mês, valores não finitos,
respostas atrasadas e resultados de sessões anteriores não são publicados.
Uma expiração recebida por uma consulta cancelada ou de uma sessão anterior
também não solicita logout da conta atual.

`FinanceWidgetEffects` consulta o resumo ao abrir/desbloquear o app, retornar ao
primeiro plano e após `FinanceDataChanges`, incluindo despesas, rendas e preferências.
Enquanto o app está em primeiro plano, a consulta se repete a cada minuto para
atualizar dados e detectar a virada de mês. Segundo plano interrompe novas consultas.
O snapshot é local: mudanças feitas na Web ou em outro aparelho chegam ao abrir
novamente o app ou na consulta seguinte enquanto ele estiver ativo.

Os widgets não fazem requisições nem recebem credenciais. Exibem a data/hora da
consulta. Após uma hora ou falha de atualização, orientam abrir o app para atualizar;
o sistema controla o instante de redesenho. Dados do mês anterior nunca são
apresentados como pertencentes ao mês novo. No iOS, a timeline inclui a virada do
mês e o momento em que os dados passam a ser considerados antigos.

## Privacidade e sessão

Ocultar valores no app remove os valores do snapshot, inclusive os textos que
poderiam ser lidos por acessibilidade. Logout, sessão expirada, bloqueio biométrico
de uma nova instância e troca de conta invalidam os dados publicados. Cancelamento
de biometria mantém o widget sem valores. Alternar aplicativos com sessão já
desbloqueada preserva o snapshot, conforme o comportamento existente da sessão.

Na configuração Android e iOS 17+, Mostrar valores começa desligado em cada widget;
o usuário pode habilitar explicitamente. A privacidade global do app prevalece.
No iOS 15/16, a galeria oferece uma opção fixa para cada fonte e o resumo, com
valores visíveis quando a privacidade global permitir. Os campos SwiftUI são
marcados como sensíveis ao sistema.

Android mantém o snapshot em `noBackupFilesDir`, por escrita atômica. A extensão
Apple lê somente `Library/Caches/finance-widget.json` no App Group, com proteção
até o primeiro desbloqueio e exclusão de backup. Erros de escrita invalidam o
cache em vez de interromper a aplicação.

## Android

`app/.../widgets/AndroidFinanceWidgets.kt` contém os dois providers RemoteViews,
armazenamento e configuração do sistema. Não usa Compose nem cria uma apresentação
paralela das telas financeiras. A configuração permite escolher a fonte e a
visibilidade sem alterar a conta. Cancelar não modifica a configuração anterior.
Cada instância tem sua própria fonte. Remover uma instância remove suas opções.
Girar o aparelho durante a configuração preserva a fonte e a visibilidade ainda
não salvas, sem gravar preferências ao cancelar.

Adicionar pela galeria de widgets do launcher: SobraAí, escolher o tipo, configurar
e salvar. A reconfiguração pelo launcher depende do Android/launcher. O toque no
conteúdo abre o aplicativo respeitando a autenticação existente. Os providers
são disponibilizados em todas as variantes, incluindo release.

## iPhone e Xcode

O target `SobraAiWidgets` está ligado ao projeto e incorporado em SobraAi.app.
A extensão é SwiftUI/WidgetKit, sem dependência do framework Kotlin. O app publica
o snapshot via `IosFinanceWidgetStore` e `FinanceWidgetBridge`, que escreve o
arquivo e solicita `WidgetCenter.reloadAllTimelines()`.

No iOS 17+, Editar Widget permite escolher a fonte e Mostrar valores. No iOS 15/16,
escolher a fonte na própria galeria de widgets. Resumo suporta médio/grande;
Restante por fonte suporta pequeno/médio. O link `sobraai://home` abre o app e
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
- `FinanceWidgetsTest`: 12 testes executados, sem falhas, erros ou testes ignorados.
- Regras do monorepo: 9 testes aprovados; 13 documentos obrigatórios mobile válidos.
- XML de recursos/plists/entitlements e referências, fontes, dependência e
  incorporação da extensão no projeto Xcode conferidos estruturalmente.
- APK debug conferido com `apksigner` e `aapt2`: assinatura válida e presença dos
  dois providers, configuração e metadados dos widgets no binário.
- Roteiro Mac com sintaxe shell conferida e recusa explícita de host Windows.
  Scripts Unix preparados com LF para o pacote de fontes, incluindo o Wrapper.
- Não executados neste Windows: compilação Swift/link Apple, provisionamento
  App Groups, execução em aparelhos e validação visual/acessibilidade dos widgets.
  A conferência estrutural não substitui essas etapas. Nenhum AAB ou publicação
  de loja foi realizado.

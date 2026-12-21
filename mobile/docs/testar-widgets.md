# Testar os widgets no Android e no iPhone

Esta entrega contém Restante do mês, Categorias, Resumo financeiro e fonte individual na tela inicial do
aparelho. Não acrescenta cards ao app e não publica versões nas lojas.

## Arquivos preparados

Em `mobile/.artifacts/widgets-test/`:

- `SobraAi-widgets-novo-visual.apk`: aplicativo Android debug para teste manual.
- `SobraAi-widgets-fontes-Mac.zip`: fontes atuais para abrir e compilar no Mac.
- `artefatos.json`: tamanhos, hashes SHA-256 e verificações ainda pendentes.
- `fontes-sha256.json`: inventário dos arquivos usados no ZIP.

O ZIP inclui os arquivos novos desta tarefa que ainda não foram commitados.
Não contém chaves, configurações privadas, caches, builds ou um IPA assinado.
Para refazer os arquivos, com Java/SDK/API configurados, dentro de `mobile/`:

```powershell
.\scripts\prepare-widget-tests.ps1
```

`-SkipBuild` somente empacota o APK já existente e os fontes atuais; não executa
testes nem comprova que o binário corresponde aos fontes. Use somente depois de
uma verificação concluída e sem alterações de código posteriores ao build.

## Android

1. Transfira `SobraAi-widgets-novo-visual.apk` para um aparelho de teste e abra o arquivo.
2. Se o Android solicitar, permita a instalação pelo aplicativo que abriu o APK.
3. Abra o SobraAí, entre na sua conta e aguarde o resumo financeiro carregar.
4. Volte à tela inicial do aparelho, mantenha pressionada uma área vazia e abra
   **Widgets > SobraAí**. O caminho pode variar conforme o launcher.
5. Adicione **Restante do mês**, marque **Mostrar valores na tela inicial** e salve.
   Ele mostra Salário/Adiantamento em destaque e Renda extra/VA/VR na faixa inferior.
6. Adicione **Categorias** e **Resumo financeiro**, configure a visibilidade e salve.
   Categorias usa o relatório Premium da conta. Sem acesso confirmado, apresenta
   o aviso correspondente e mantém o restante dos widgets disponível.
7. Se quiser uma fonte isolada, adicione **Restante por fonte** e escolha a fonte.
   As instâncias antigas continuam disponíveis após atualizar o APK; os dois
   novos tipos precisam ser adicionados pela galeria.

O APK tem assinatura de desenvolvimento e o mesmo identificador do aplicativo.
Não atualiza por cima da versão assinada pela Play Store. Prefira outro aparelho
para manter a instalação da loja. Se decidir remover a instalação existente,
confirme antes que os lançamentos foram salvos na conta: a remoção apaga a sessão,
preferências e dados locais. Nenhum aplicativo é removido automaticamente por
esta preparação. A versão permanece de desenvolvimento; este APK não é o AAB
validado para distribuição, nem serve para comprovar compras Google Play.

## iPhone: preparar no Mac

Não é possível instalar o ZIP diretamente no iPhone. Ele precisa ser compilado
e assinado no Mac, com Xcode e provisionamento Apple compatível com App Groups.

1. Extraia `SobraAi-widgets-fontes-Mac.zip`. Abra o Terminal na pasta `SobraAi-widgets/mobile`.
2. Prepare Xcode, JDK 21 ARM64 e Android SDK conforme o [README](../README.md#build-ios-no-mac).
   O build completo usa Mac Apple Silicon. O Gradle também configura os módulos Android.
3. Crie `mobile/local.properties` com `sdk.dir` do Mac e a URL HTTPS real da API.
   Copie `iosApp/Configuration/Local.xcconfig.example` para `Local.xcconfig`, configure
   a mesma API e informe `DEVELOPMENT_TEAM` da sua equipe Apple. Isso fornece a
   equipe aos dois targets. Não copie o `local.properties` do Windows para o Mac.
4. Preserve a sintaxe `https:/$()/` no endereço do `.xcconfig`. Não use o domínio
   `example.invalid` dos exemplos para entrar na sua conta.
5. Confira a extensão Swift, sem compilar o restante do app:

```sh
/bin/sh iosApp/check-widgets.sh --typecheck
```

6. Compile o app Debug com a extensão para um destino genérico de simulador:

```sh
/bin/sh iosApp/check-widgets.sh --build
```

O comando não inicia simulador, não instala o app e não publica nada. Ele verifica
também a extensão incorporada e os identificadores/App Groups no produto gerado.
Sucesso sem assinatura não comprova provisionamento nem funcionamento no iPhone.

## iPhone: instalar pelo Xcode

1. Abra `iosApp/SobraAi.xcodeproj`, scheme **SobraAi**.
2. Em **Signing & Capabilities**, confira a mesma equipe nos targets **SobraAi**
   e **SobraAiWidgets**, assinatura automática e a capability **App Groups**.
3. Para Debug, registre e habilite em ambos o grupo
   `group.br.com.sobraai.app.ios.dev<TEAM_ID>`, substituindo `<TEAM_ID>` pela equipe
   configurada. O grupo precisa existir na conta Apple e nos perfis dos dois targets.
   Personal Team gratuita não oferece todos os recursos de provisionamento.
4. Conecte o iPhone, selecione-o como destino e execute **Product > Run**. Ative
   o Modo de Desenvolvedor no aparelho se o Xcode solicitar.
5. Entre na conta no app e aguarde o resumo financeiro carregar. Volte à tela
   inicial, abra a galeria de widgets e procure **SobraAí**.
6. Adicione **Restante do mês**, **Categorias** e **Resumo financeiro**. No iOS 17+,
   mantenha cada um pressionado, escolha **Editar Widget** e habilite **Mostrar valores**.
   Restante por fonte continua disponível para consulta individual. No iOS 15/16,
   cada fonte aparece como uma opção própria na galeria, além dos três tipos.

## O que conferir nos dois aparelhos

- Adicionar salário e adiantamento simultaneamente, com valores iguais aos do mês
  atual no app. Repetir VA, VR e renda extra, incluindo zero e valores negativos.
- Conferir o agrupamento dos cinco restantes e o resumo azul/índigo nos dois temas.
  Em condições normais, não deve aparecer horário ou linha de atualização.
- Com acesso Premium, conferir as três maiores categorias contra Relatórios,
  inclusive empates, nomes iguais e mês sem gastos. No Gratuito, deve aparecer o
  aviso Premium. Uma perda de acesso não pode conservar nomes e valores protegidos.
- Resumo com disponível correto nas quatro combinações de exclusão de VA/VR.
- Alterar uma renda/despesa e voltar à tela inicial para conferir a atualização.
- Ocultar valores no app e conferir que os widgets não exibem números, inclusive
  com TalkBack/VoiceOver. Ao mostrar novamente no app, a opção de cada widget prevalece.
- Sair da conta e entrar em outra: nenhum valor da conta anterior deve permanecer
  após o redesenho solicitado ao sistema. Repetir abertura com biometria cancelada.
- Perder conexão e reabrir: os valores anteriores devem ficar identificados como
  antigos, sem falso zero. Sem cache, deve orientar abrir/atualizar o aplicativo.
- Conferir temas claro/escuro, fonte ampliada, tamanhos suportados, toque para abrir
  o app e cancelamento da configuração sem perder a escolha anterior. No Android,
  girar o aparelho durante a configuração deve preservar as escolhas ainda não salvas.

Os dados são atualizados com o app em primeiro plano e após alterações financeiras.
O widget sozinho não consulta a API em segundo plano. O estado normal não mostra
horário de atualização; quando necessário, pede para abrir o app. O sistema controla quando
redesenha cada widget. A instalação e a verificação em aparelho são etapas manuais.

# Chave de upload Android

Estado de 30/12/2026: AAB `1.5.6`/`156` enviado à revisão do Google para produção,
com lançamento completo em 100% e publicação gerenciada desativada. A aprovação
e a distribuição ainda dependem do Google. Consulte o [registro do AAB 156](#aab-156--30122026).

## Estado histórico de 16/12/2026

App: `br.com.sobraai.app`. Versão configurada: `1.5.4`, `versionCode 154`.
A produção continua em 1.5.3. **A chave de upload está ativa, confirmada em
16/12/2026**: o proprietário baixou o certificado da seção **Upload key** no
Edge e a comparação local confirmou os mesmos SHA-1 e SHA-256 do DER criado
em 14/12. A chave deixou de bloquear a preparação do AAB 1.5.4.
O AAB foi gerado e assinado em 16/12 com essa chave; assinatura local verificada.
A publicação ainda não foi concluída. Consulte o registro do artefato abaixo.

## Chave ativa criada em 14/12

| Item | Valor |
| --- | --- |
| Pasta privada | `C:/Users/kaiqu/Documents/Chaves SobraAi/Google Play/Chave de upload 2026-12-14/` |
| Keystore | `upload-sobraai-20261214.jks` — JKS, RSA 3072, SHA256withRSA |
| Alias | `upload` |
| Certificado para o formulário | `upload_certificate.pem` — público |
| Exportação para comparação | `upload_certificate.der` — público |
| SHA-1 | `C8:5D:96:C9:CF:28:C3:EA:D6:FC:3B:42:84:EC:5B:00:8C:67:B1:6D` |
| SHA-256 do certificado | `35:86:10:7E:82:17:3D:B1:3B:81:8A:84:CC:7B:8F:04:2A:2F:7B:23:8D:9C:10:F6:04:D6:27:CF:7C:42:3C:98` |
| Estado | **Ativa; certificado de upload do Google conferido em 16/12/2026** |
| Solicitação registrada | 14/12/2026 às 13h59 de Brasília (16h59 UTC) |
| Ativação informada pelo Google | **16/12/2026 às 13h59 de Brasília (16h59 UTC)** |
| Ativação em ISO 8601 | `2026-12-16T13:59:00-03:00` / `2026-12-16T16:59:00Z` |
| Evidência da ativação | `C:/Users/kaiqu/Downloads/upload_cert.der`, 1.026 bytes, baixado em 16/12 às 15h51 de Brasília; SHA-1/SHA-256 iguais aos da chave local |

O PEM e o DER foram comparados pelo certificado X.509. O `keytool -certreq`
conseguiu assinar uma solicitação com a chave privada e as senhas guardadas
somente na pasta privada. Nenhuma senha ou chave privada foi adicionada ao Git.
O índice e o inventário SHA-256 de `Chaves SobraAi` foram atualizados.

O proprietário enviou o PEM e concluiu **Request** no Edge. A página **Upload key**
passou a informar que a nova chave está em processamento e será válida em
December 16, 2026 at 1:59 PM. A notificação **Recebemos uma solicitação para
redefinir sua chave de upload**, de 14/12, confirmou explicitamente o instante
original **Dec 16, 2026, 4:59 PM UTC** e o SHA-1
`C8:5D:96:C9:CF:28:C3:EA:D6:FC:3B:42:84:EC:5B:00:8C:67:B1:6D`.
O [registro de atividades de hoje](https://play.google.com/console/u/1/developers/5176627783640493800/activity-log?from=2026-12-14&to=2026-12-14)
mostrou a nova **Redefinição da chave de upload** às **13h59 de 14/12/2026**.
O agente apenas conferiu o envio realizado pelo usuário; não cancelou nem
criou outra solicitação. A notificação informou bloqueio de novos uploads de
AABs/APKs até o prazo de ativação. Na consulta de 16/12, o aviso de processamento
desapareceu e o certificado baixado confirmou a chave correta.

## Conferência da ativação em 16/12

O arquivo `upload_cert.der` baixado pelo proprietário em 16/12 às 15h51
de Brasília (`2026-12-16T18:51:38.314Z`) tem 1.026 bytes e corresponde à chave
criada em 14/12. SHA-1: `C8:5D:96:C9:CF:28:C3:EA:D6:FC:3B:42:84:EC:5B:00:8C:67:B1:6D`.
SHA-256: `35:86:10:7E:82:17:3D:B1:3B:81:8A:84:CC:7B:8F:04:2A:2F:7B:23:8D:9C:10:F6:04:D6:27:CF:7C:42:3C:98`.
Os hashes coincidem com o certificado do keystore e com a solicitação confirmada
pelo Google. A cópia de evidência fica na pasta privada, com nome
`upload_cert-google-play-20261216.der`. Nenhuma nova troca foi solicitada.

## Certificados anteriores e histórico

| Certificado | Identificação | Situação verificada |
| --- | --- | --- |
| Upload antigo | SHA-1 `AB:A2:A1:34:EB:8B:6C:64:45:7E:4E:F9:F5:D5:14:8D:F5:65:97:41` | É o certificado baixado da seção Upload key em 14/12 às 13h39 |
| Candidata anterior | SHA-1 `10:FF:F5:18:31:F6:85:F9:E0:52:1C:A4:24:06:95:09:43:BC:A3:BD` | SHA-256 coincide com o removido no cancelamento de 12/12 às 12h17; arquivos preservados em `Google Play/Historico/Upload 2026-12-12 - cancelada` (antigo nome: `Chave de upload atual`) |
| Assinatura do app pelo Google | SHA-1 `AC:FE:FC:4A:24:EB:28:EB:D7:27:A0:BE:E0:BF:5B:E1:E0:09:6C:E1` | É o `deployment_cert.der`; não é o certificado de upload |

O [registro de atividades do Console](https://play.google.com/console/u/1/developers/5176627783640493800/activity-log?from=2026-11-15&to=2026-12-14)
mostra solicitações em **10/12 às 11h08** e **12/12 às 12h16**, seguidas de
**cancelamento da solicitação pendente em 12/12 às 12h17**. Horários conforme
exibidos na página. O certificado da segunda solicitação e o removido têm o
mesmo SHA-256. A conta registrada não identifica quem operava a sessão.

O prazo antigo de **14/12 às 12h16 de Brasília / 15h16 UTC** pertencia à
solicitação cancelada. Não tratar esse prazo como ativação da candidata atual.
O caso de suporte **1-5881000041947** foi aberto antes de o usuário decidir
prosseguir com a nova chave; ficou aberto, sem ser a dependência do plano atual.

## Pacote portátil para outro PC

A pasta privada `C:/Users/kaiqu/Documents/Chaves SobraAi` foi organizada em
16/12, preservando os arquivos originais e conferindo os hashes após as mudanças
de pasta. O JKS ativo continua no mesmo caminho; as duas chaves anteriores foram
separadas em `Google Play/Historico`. Os certificados públicos da loja ficam em
`Google Play/Certificados da Play Store`. As credenciais de Cloudflare, Play
Integrity e VM foram preservadas em suas próprias pastas.

O ponto de entrada é `COMECE AQUI.md`, na raiz da pasta privada. Para preparar
outro computador, copiar a pasta inteira, obter o código e o acesso à Play Console,
instalar PowerShell 7 e as ferramentas Android/JDK exigidas pelo projeto e
configurar o SDK local. A linha `API_BASE_URL` foi guardada, sem imprimir seu
valor, em `Google Play/API - configuracao privada.properties`; o `sdk.dir`
continua específico de cada computador.

Os scripts usam caminhos relativos à própria pasta, sem depender do nome de
usuário ou da localização no disco:

- `Google Play/Assinar-AAB.ps1 -CheckOnly`: abre o keystore com a senha privada e
  confere alias e certificado ativo, sem gerar pacote.
- `Google Play/Assinar-AAB.ps1 -TestSignature`: assina e verifica um JAR sintético
  temporário e confere o certificado, sem gerar AAB.
- `Google Play/Assinar-AAB.ps1 -AabPath <arquivo>`: assina um AAB original sem
  assinatura, preserva o original, recusa sobrescrever a saída e confere a
  assinatura e o SHA-1 ativo. Esse modo não foi executado nesta organização.
- `Google Play/Conferir-Inventario.ps1`: confere os hashes após cópia ou sincronização.

Os modos `CheckOnly` e `TestSignature` passaram com a chave ativa. O inventário
privado foi conferido sem divergências. Nenhuma chave foi regenerada nesta
organização, nenhum AAB foi gerado e nenhuma sincronização externa foi realizada.

## Verificações locais de 16/12

`harnessVerify :app:lintRelease :app:minifyReleaseWithR8 --no-daemon --console=plain`
concluiu com **BUILD SUCCESSFUL**, 203 tarefas (34 executadas, 169 reaproveitadas).
O harness inclui testes JVM, APK/Lint debug, guarda da apresentação comum e KLIB
dos targets iOS. As tarefas dos testes JVM e parte das compilações foram
`UP-TO-DATE`; isso reaproveita resultados anteriores, não representa nova execução
de cada teste. Lint de release e R8 passaram.
Build/link Swift/Xcode e execução em Android/iPhone não foram realizados.

## AAB assinado em 16/12

Após autorização do proprietário, `:app:bundleRelease --no-daemon --console=plain`
passou: 118 tarefas, 15 executadas e 103 reaproveitadas. O script portátil
`Assinar-AAB.ps1` assinou uma cópia e verificou a assinatura e o SHA-1 da chave ativa.

- Arquivo: `mobile/app/build/outputs/bundle/release/sobraai-1.5.4-upload-signed-20261216.aab`.
- Versão: `1.5.4`, código `154`; tamanho: 9.089.288 bytes.
- SHA-256: `E0C440ACE0B296257C233FEFF5FE8CE29A7916C9480206F255C0D80014D80C93`.

O Google aceitou o pacote 154, enviado em 16/12; ele foi selecionado da biblioteca
e anexado à versão de produção 1.5.4. Nenhuma versão interna foi disponibilizada.
Após o bloqueio inicial da revisão automática, o proprietário dispensou
expressamente a validação interna e autorizou produção mesmo sem comprovar compras
em aparelho, que testará depois. Com essa autorização, o fluxo de produção foi
liberado e concluído até o envio à revisão do Google.

Estado conferido em 16/12 às 16h33 de Brasília: **Alterações em análise**, item
**Produção / 1.5.4 / Iniciar o lançamento completo**. Lançamento em 100%, nos países
atuais; publicação gerenciada desativada. Verificações rápidas ainda em andamento.
A aprovação/distribuição ainda depende do Google. O único aviso de validação foi
a ausência de símbolos de depuração nativos, sem erro bloqueante. Nenhuma troca
adicional de chave foi solicitada. Compras e catálogo efetivo não foram revalidados.

[Visão geral da publicação](https://play.google.com/console/u/1/developers/5176627783640493800/app/4973935979289511628/publishing).

## AAB 156 — 30/12/2026

O proprietário autorizou gerar o AAB atualizado e enviá-lo à produção. A Play
Console confirmou `1.5.5`/`155` como versão de produção e maior pacote enviado.
O projeto foi configurado como `1.5.6`/`156`, preservando pacote, API, Firebase e
a chave de upload ativa.

Arquivo preparado:

- `SobraAi-1.5.6-156-upload-signed.aab`, 9.618.912 bytes.
- SHA-256: `c465f4a20b9ff389978df51879960861f14a41ffc2541a60785119a88ee163b8`.
- Cópias locais em `mobile/.artifacts/play-156/` e em Downloads, fora do Git.
- Assinatura JAR conferida com o certificado de upload ativo; original sem
  assinatura preservado. Nenhuma chave foi regenerada.
- `bundletool validate` aprovado. Pacote/versão, quatro widgets, serviço FCM,
  Google Play Billing e quatro opções Firebase conferidos no AAB. A credencial
  privada do servidor não está no pacote.
- `harnessIos`, Lint release e `bundleRelease`/R8 aprovados. O harness cobre
  Android/KMP, testes JVM e link dos frameworks Apple; não é teste em aparelho.

O proprietário pediu expressamente **“manda para producao direto”** nesta
publicação. A validação na faixa interna foi dispensada para o AAB 156, sem
alterar a regra permanente do projeto. Não há comprovação de compras ou entrega
FCM em Android com este pacote.

O arquivo foi aceito na nova versão de produção, com nome `1.5.6` e notas pt-BR
sobre atualização em segundo plano, correções visuais, sincronização e privacidade.
A Play Console confirmou **“1 mudança enviada para revisão”** e **Alterações em
análise / Produção / 1.5.6 / Iniciar o lançamento completo** em 30/12/2026.
O lançamento foi configurado em 100%, mantendo o único país de destino existente
(Brasil). Publicação gerenciada desativada: após aprovação, a distribuição será
automática. A aprovação e a disponibilidade na loja ainda não foram confirmadas.

O Google não apresentou erros bloqueantes nem perda de compatibilidade com
dispositivos. O aviso não bloqueante foi a ausência de símbolos de depuração
nativos. O mapeamento ReTrace foi anexado automaticamente. O grafo de dependências
release não contém Firebase Analytics nem os módulos Google Measurement.

[Visão geral da publicação](https://play.google.com/console/u/0/developers/5176627783640493800/app/4973935979289511628/publishing).

Pendências desta versão: acompanhar aprovação/distribuição e validar em Android
os widgets em segundo plano, recebimento FCM e compras. A dispensa de teste interno
foi específica para o AAB 156. O rascunho interno antigo `1.5.4` não foi alterado.

Referência da ferramenta: [bundletool oficial](https://developer.android.com/tools/bundletool).

## Próximos passos registrados em 16/12

1. A ativação e a comparação do certificado foram concluídas em 16/12. Preservar
   o JKS, as senhas e a evidência da chave ativa; não solicitar outra troca.
2. Aguardar a revisão/distribuição do Google e realizar as validações funcionais
   pendentes; o proprietário assumiu o teste posterior em aparelho. A dispensa
   da validação interna vale para esta publicação, sem alterar a regra permanente.
   O pacote assinado em 12/12
   usa a candidata anterior e não deve ser confundido com o novo candidato.

A troca de upload não exige mudar a versão `1.5.4`/`154`, a identidade do app,
o certificado de assinatura mantido pelo Google ou as configurações de API.
A configuração Gradle não foi alterada; a assinatura do candidato de 16/12 usou
os arquivos privados, sem incluí-los no Git.

Referência: [redefinição de upload no Google Play App Signing](https://support.google.com/googleplay/android-developer/answer/9842756?hl=en#request-an-upload-key-reset).

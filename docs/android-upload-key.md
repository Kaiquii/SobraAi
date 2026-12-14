# Chave de upload Android — estado de 14/12/2026

App: `br.com.sobraai.app`. Versão configurada: `1.5.4`, `versionCode 154`.
A produção continua em 1.5.3. A nova solicitação foi registrada em
**14/12/2026 às 13h59 de Brasília** e está **pendente/em processamento**.
O Google confirmou a ativação para **16/12/2026 às 13h59 de Brasília (16h59 UTC)**.
O SHA-1 da notificação corresponde à candidata abaixo. O prazo confirmado
não significa que a chave já está ativa; não gerar o AAB antes da ativação
e da comparação do certificado ativo, conforme orientação do usuário nesta tarefa.

## Candidata criada em 14/12

| Item | Valor |
| --- | --- |
| Pasta privada | `C:/Users/kaiqu/Documents/Chaves SobraAi/Google Play/Chave de upload 2026-12-14/` |
| Keystore | `upload-sobraai-20261214.jks` — JKS, RSA 3072, SHA256withRSA |
| Alias | `upload` |
| Certificado para o formulário | `upload_certificate.pem` — público |
| Exportação para comparação | `upload_certificate.der` — público |
| SHA-1 | `C8:5D:96:C9:CF:28:C3:EA:D6:FC:3B:42:84:EC:5B:00:8C:67:B1:6D` |
| SHA-256 do certificado | `35:86:10:7E:82:17:3D:B1:3B:81:8A:84:CC:7B:8F:04:2A:2F:7B:23:8D:9C:10:F6:04:D6:27:CF:7C:42:3C:98` |
| Estado | Solicitação recebida pelo Google; pendente/em processamento |
| Solicitação registrada | 14/12/2026 às 13h59 de Brasília (16h59 UTC) |
| Ativação informada pelo Google | **16/12/2026 às 13h59 de Brasília (16h59 UTC)** |
| Ativação em ISO 8601 | `2026-12-16T13:59:00-03:00` / `2026-12-16T16:59:00Z` |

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
criou outra solicitação. Até o prazo de ativação, a notificação do Google informa
que novos uploads de AABs e APKs ficam bloqueados.

## Certificados anteriores e histórico

| Certificado | Identificação | Situação verificada |
| --- | --- | --- |
| Upload antigo | SHA-1 `AB:A2:A1:34:EB:8B:6C:64:45:7E:4E:F9:F5:D5:14:8D:F5:65:97:41` | É o certificado baixado da seção Upload key em 14/12 às 13h39 |
| Candidata anterior | SHA-1 `10:FF:F5:18:31:F6:85:F9:E0:52:1C:A4:24:06:95:09:43:BC:A3:BD` | SHA-256 coincide com o removido no cancelamento de 12/12 às 12h17; arquivos preservados na pasta de nome histórico `Chave de upload atual` |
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

## Próximos passos

1. Preservar a solicitação pendente até **16/12/2026 às 13h59 de Brasília
   (16h59 UTC)**. A confirmação e o SHA-1 foram registrados neste guia, no
   [registro de publicação](pendencias-premium-publicacao.md) e no arquivo privado
   `STATUS - ativacao Google Play.txt`. Não reenviar nem cancelar a solicitação.
2. Após o prazo, baixar o certificado da seção **Upload key** e comparar com o
   SHA-1 `C8:5D:…:B1:6D`. O certificado da seção **App signing key** não comprova
   a troca de upload. Não repetir nem cancelar uma solicitação pendente.
3. Confirmada a ativação, seguir a preparação e as verificações do
   [fluxo mobile](../mobile/docs/ai-workflow.md), assinar com o JKS acima e validar
   o mesmo AAB na faixa interna antes da promoção. O pacote assinado em 12/12
   usa a candidata anterior e não deve ser confundido com o novo candidato.

A troca de upload não exige mudar a versão `1.5.4`/`154`, a identidade do app,
o certificado de assinatura mantido pelo Google ou as configurações de API.
A configuração Gradle não foi alterada; a assinatura continuará usando os
arquivos privados no momento da preparação autorizada do candidato.

Referência: [redefinição de upload no Google Play App Signing](https://support.google.com/googleplay/android-developer/answer/9842756?hl=en#request-an-upload-key-reset).

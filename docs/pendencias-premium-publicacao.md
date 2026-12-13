# Pendências para publicar o Premium

Última revisão em 12/12/2026. O escopo do lançamento é backend, Admin, Web/PWA e Android. No iPhone, o lançamento inclui Safari e PWA.

## Google Play em produção

- [x] API de produção atualizada com a migration 14 e configurada para compras reais do Google Play. A rota pública de versão respondeu HTTP 200 após a atualização. Na Web/PWA, o checkout continua pelo Mercado Pago.
- [x] Credencial e notificações em tempo real configuradas. O Pub/Sub recebeu as notificações de teste enviadas pela Play Console e a fila estava vazia depois que a API iniciou o consumo.
- [x] A tela de planos distingue falha de consulta ao SobraAí de falha no Google Play e mantém os benefícios visíveis. O APK de debug foi gerado, os testes JVM passaram e o código compartilhado compilou para Android e para os alvos iOS.
- [x] AAB `release` 1.5.4, `versionCode 154`, gerado em 12/12/2026 no commit `7e55425`. Testes, lint e build passaram. Assinatura conferida com a nova chave, alias `upload`.
- [x] Tentativa de envio realizada. O Google recusou a nova chave antes da ativação. Rascunho interno salvo com nome e notas, sem AAB aceito.
- [ ] **Bloqueio atual.** O Google recebeu a nova chave e informou a ativação em **14/12/2026 às 12h16 de Brasília (15h16 UTC)**. Até lá, uploads de novos AABs e APKs ficam bloqueados.
- [ ] Após a ativação, conferir o certificado ativo e reenviar o AAB assinado à faixa interna. Se o código mudar, gerar, testar e assinar o novo candidato.
- [ ] Criar e ativar a assinatura `premium` e os planos base autorrenováveis `monthly` e `yearly`, conferindo preços e países. O catálogo depende de um pacote aceito com Google Play Billing.
- [ ] Configurar testadores e contas de teste de licença, disponibilizar a versão interna e instalar por essa faixa.
- [ ] Validar no mesmo AAB os planos, preços, aprovação, compra pendente e recusada, restauração, renovação, cancelamento e acesso na mesma conta no Android e na Web. Falta validar o fluxo completo em aparelho.
- [ ] Confirmar a configuração efetiva da API e do Pub/Sub durante os testes. As evidências anteriores estão acima. Essa configuração não foi revalidada em 12/12.
- [ ] Promover o mesmo AAB validado para produção e acompanhar a revisão do Google. **A atualização ainda não foi publicada.**

[Passo a passo de 12/12 e pendências detalhadas](#registro-da-execução-de-12122026--publicação-android).

[Roteiro de Google Play Billing](../backend/docs/google-play-billing.md) · [Roteiro mobile](../mobile/docs/premium.md)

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

1. Após **14/12/2026 às 12h16 em Brasília**, conferir no Play Console que a chave ativa corresponde ao SHA-1 novo. Se o Google ainda recusar, consultar o estado da solicitação e o suporte com a notificação existente. Uma nova solicitação não foi indicada pela evidência coletada.
2. Conferir se o candidato continua sendo o mesmo commit e `versionCode`. Se o código mudar, repetir build, verificações e assinatura do novo candidato. Se permanecer igual, conferir o hash do AAB já preparado.
3. Reenviar o AAB assinado ao rascunho interno e confirmar que o Google o aceita. Resolver os erros que o Console eventualmente apresentar.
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

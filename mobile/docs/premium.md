# Acesso Premium no mobile

O app consulta `GET /api/premium/access` ao entrar com senha, restaurar uma sessão desbloqueada, concluir a biometria ou voltar ao primeiro plano. A decisão vem de `has_access`. Uma assinatura vigente, a cortesia permanente e a conta Admin usam o mesmo fluxo para abrir as áreas exclusivas. O papel legado do perfil serve apenas à identificação enquanto a consulta ainda não retornou. [Contrato de acesso](../../backend/docs/premium-access.md)

Em **Perfil → Minha assinatura**, o app apresenta os estados de acesso na mesma ordem visual da Web mobile, com a paleta nativa. A conta Admin vê a confirmação de acesso a todos os recursos do SobraAí. A cortesia tem identificação própria. Quando existe uma assinatura, o cartão mostra plano, status, canal de cobrança e fim do período pago retornados pela API. Contas gratuitas veem os quatro cartões de benefícios, com a mesma ordem, títulos e descrições da Web.

Relatórios, Compromissos parcelados, Patrimônio e Assistente usam um aviso com os benefícios da área quando a conta está no Gratuito. A exportação fica na área protegida de Relatórios. **Ver benefícios** abre a tela interna e **Voltar** retorna à origem. No Android, **Ver planos e preços** mostra o mensal primeiro e o anual em seguida. Ao confirmar o acesso, o app retoma o recurso solicitado. Se o acesso terminar com a área aberta, o conteúdo protegido deixa de ser exibido e a pessoa pode voltar à última tela gratuita disponível ou ao Início. O host iOS apresenta os benefícios e reconhece o acesso existente na conta.

Falhas de consulta mostram uma ação de nova tentativa nas áreas exclusivas. Início, Despesas e Perfil continuam disponíveis. A resposta `premium_required` de uma operação protegida provoca uma nova consulta e preserva a sessão. O app não reenvia a operação recusada. A interface e o estado são compartilhados com iOS. Os hosts encaminham a retomada do ciclo de vida e fornecem o repositório comum.

## Android na Google Play

As variantes `debug` e `release` usam o Google Play Billing. Os planos aparecem em **Minha assinatura → Ver planos e preços** e o preço vem da loja. A confirmação do backend libera o Premium na mesma conta da Web. O Android consulta compras existentes ao retomar o app e encaminha o gerenciamento das assinaturas do Google Play para a loja. Consulte a [configuração do catálogo e roteiro da faixa interna](../../backend/docs/google-play-billing.md).

## APK Android para distribuição direta

Para distribuir o APK fora da loja, use `./gradlew :app:assembleDirect` ou `.\gradlew.bat :app:assembleDirect` no Windows e assine o APK. Essa variante usa o catálogo da API e abre o checkout hospedado do Mercado Pago com o canal `web`. Para testar com uma API de homologação, configure `API_BASE_URL` no build. Uma atualização precisa manter o certificado da instalação para preservar os dados locais. Antes de distribuir, verifique se o canal direto tem um caminho de atualização compatível. O cadastro e a recuperação por código dependem do Play Integrity e podem exigir a Web se o APK direto não for reconhecido pela Play Store. [Política de pagamentos do Google Play](https://support.google.com/googleplay/android-developer/answer/9858738?hl=pt-BR)

## Verificação em aparelho

- Abra **Minha assinatura** com contas Gratuito, assinatura vigente, cortesia permanente e Admin. Confira os benefícios no Gratuito, o período na assinatura e a confirmação de acesso completo no Admin. Teste sessão restaurada com senha e biometria e confira o rótulo exibido no Perfil.
- No Gratuito, abra Relatórios pelo toque e gesto entre abas, Patrimônio pelo Início e pelo Perfil e Assistente pelo Início. Confira **Ver benefícios**, o retorno à origem e o acesso às despesas parceladas do fluxo diário. Em uma conta com acesso, confirme também Compromissos parcelados e exportação.
- Com a conta de teste, altere o acesso no servidor enquanto o app está em segundo plano. Volte ao app a partir de uma tela gratuita e de uma tela exclusiva. Confirme a atualização na mesma conta, sem nova autenticação biométrica na sessão que já estava desbloqueada.
- Confira erro de rede e nova tentativa, troca de conta durante uma leitura, fonte ampliada e temas claro e escuro. Teste o mesmo fluxo compartilhado em Android e iPhone.

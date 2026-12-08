# Acesso Premium no mobile

O app consulta `GET /api/premium/access` ao entrar com senha, restaurar uma sessão desbloqueada, concluir a biometria ou voltar ao primeiro plano. A decisão vem de `has_access`. Uma assinatura vigente, a cortesia permanente e a conta Admin usam o mesmo fluxo para abrir as áreas exclusivas. O papel legado do perfil serve apenas à identificação enquanto a consulta ainda não retornou. [Contrato de acesso](../../backend/docs/premium-access.md)

Relatórios, Compromissos parcelados, Patrimônio e Assistente usam um aviso com os benefícios da área quando a conta está no Gratuito. A exportação fica na área protegida de Relatórios. O diálogo não oferece compra externa. Fechar mantém a tela de origem quando a navegação ainda não ocorreu. Se a consulta confirma o acesso durante a tentativa de entrada, a área pedida abre. Se o acesso termina com a área aberta, o conteúdo protegido deixa de ser exibido e o app oferece fechar o aviso na última tela gratuita disponível ou no Início.

Falhas de consulta mostram uma ação de nova tentativa nas áreas exclusivas. Início, Despesas e Perfil continuam disponíveis. A resposta `premium_required` de uma operação protegida provoca uma nova consulta e preserva a sessão. O app não reenvia a operação recusada. A interface e o estado são compartilhados com iOS. Os hosts encaminham a retomada do ciclo de vida e fornecem o repositório comum.

## Verificação em aparelho

- Abra o app com contas Gratuito, assinatura vigente, cortesia permanente e Admin. Teste sessão restaurada com senha e biometria e confira o rótulo exibido no Perfil.
- No Gratuito, abra Relatórios pelo toque e gesto entre abas, Patrimônio pelo Início e pelo Perfil e Assistente pelo Início. Confira os avisos, o fechamento na tela de origem e o acesso às despesas parceladas do fluxo diário. Em uma conta com acesso, confirme também Compromissos parcelados e exportação.
- Com a conta de teste, altere o acesso no servidor enquanto o app está em segundo plano. Volte ao app a partir de uma tela gratuita e de uma tela exclusiva. Confirme a atualização na mesma conta, sem nova autenticação biométrica na sessão que já estava desbloqueada.
- Confira erro de rede e nova tentativa, troca de conta durante uma leitura, fonte ampliada e temas claro e escuro. Teste o mesmo fluxo compartilhado em Android e iPhone.

# Acesso Premium no backend

O backend avalia o acesso a cada operação exclusiva. A conta precisa estar autenticada e sem bloqueio. O papel `admin`, uma cortesia ativa ou um período pago vigente liberam os mesmos recursos Premium. O papel `premium` legado continua nos contratos das contas com cortesia para compatibilidade com os clientes atuais. As permissões do painel continuam reservadas ao papel `admin`.

O resumo mensal que alimenta o Início continua disponível às contas gratuitas na mesma rota e com a mesma resposta. Rendas, despesas, parcelas no fluxo diário, categorias e perfil também continuam acessíveis. Os outros relatórios, a visão consolidada de compromissos parcelados, as exportações, o Patrimônio e o Assistente exigem acesso Premium. A API retorna `403` com `code: premium_required` quando a conta autenticada não tem esse acesso.

## Contrato de consulta

- `GET /api/premium/access` consulta o acesso efetivo da própria conta. O login também retorna a informação em `user.premium_access`. Os clientes podem consultar novamente ao voltar ao primeiro plano ou ao retornar da compra.
- `GET /api/admin/users/:id/premium-access` fornece os mesmos dados ao Admin para uma conta selecionada. As ações administrativas de concessão e revogação existentes preservam o formato de resposta e acrescentam `user.premium_access`.
- `has_access` informa o direito Premium. `source` indica `admin`, `courtesy`, `subscription` ou `free`, nessa ordem de prioridade. `courtesy_active` informa se há cortesia, e `subscription` é `null` ou traz `plan` (`monthly` ou `yearly`), `provider`, `status`, `paid_from` e `paid_until`. A consulta administrativa mostra esses direitos mesmo quando o acesso à conta está bloqueado.
- A vigência inclui `paid_from` e termina imediatamente em `paid_until`. O período registra somente acesso respaldado por pagamento confirmado. O status de renovação pode mudar durante esse intervalo, como no cancelamento, sem interromper o acesso. A [cobrança da Web](premium-billing.md) mantém esse período atualizado a partir das faturas do provedor.

## Migração e operação

A migration `000011_add_premium_access` cria as tabelas e registra uma cortesia permanente para cada conta com papel `premium`, incluindo contas bloqueadas. A origem `legacy` e a data da migração identificam a conversão. O responsável e a data da concessão antiga eram desconhecidos. Concessões e revogações novas registram o ID do administrador e a data da ação. Repetir a operação preserva esse histórico, e alterar a cortesia não modifica a assinatura. O fim da vigência restringe o acesso aos recursos exclusivos, preservando os dados da conta.

Para uma publicação futura, coordene a atualização com os clientes que vão apresentar os avisos Premium. Siga o [procedimento de migration da API](../README.md#como-atualizar-a-api-com-migration-na-vm), com backup verificado antes da mudança e pausa nas ações administrativas de Premium durante a troca. Confirme que a migration registrou as cortesias legadas e valide o Início com uma conta gratuita antes de reabrir essas ações.

O binário anterior rejeita um banco com uma migration desconhecida. O retorno ao binário anterior requer restaurar o backup pré-migração, considerando as gravações feitas desde o backup, ou usar um binário corretivo que reconheça a versão 11. Preserve o histórico de migrations para correções futuras.

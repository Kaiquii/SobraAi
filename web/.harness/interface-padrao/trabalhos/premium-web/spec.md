# Premium na Web e no PWA

Fluxo completo por introduzir páginas e um fluxo de compra. O pedido de 08/12/2026 autorizou implementar os planos mensal e anual, o checkout hospedado, a confirmação no backend e o retorno à área de origem. [Planejamento](../../../../../docs/planejamento-premium.md)

A sessão principal escolheu reutilizar componentes e densidade do painel sem mock. As telas seguem o fluxo e o conteúdo definidos no planejamento. O checkout visual é hospedado pelo provedor. A revisão da implementação cobre o conteúdo efetivamente renderizado e a disponibilidade do ambiente.

| Bloco | Referência Web | Reuso e alteração |
| --- | --- | --- |
| Planos | `HomeOverview`, `PageHeader` e `Card` | Cards responsivos na paleta do painel, valores e ciclos da API e botão para o checkout. |
| Retorno | `PageHeader`, `Card` e `Alert` | Estados de consulta e cobrança, continuação na área interna e reabertura do Assistente quando aplicável. |
| Minha assinatura | `ProfileView`, `Card` e `ConfirmationDialog` | Atalho do Perfil e confirmação de cancelamento com o fim do período pago. |
| Operações exclusivas | Páginas de Patrimônio e Relatórios e abertura do Assistente pelo `Header` | Aviso de acesso com `Card`, `Alert` e `Button`. O Assistente usa `ModalPanel` e mantém a apresentação existente nas sessões com acesso. |

## Critérios

- Catálogo vinculado ao preço cobrado no backend. Bloquear cliques repetidos e exibir falhas ou compra pendente sem iniciar outra assinatura.
- O destino deriva da tentativa autenticada e de uma lista de telas conhecidas. A volta com consulta pendente, pagamento recusado ou cancelamento apresenta o estado. A confirmação abre a tela de origem pelo painel. Quando o navegador não tiver sessão, o login preserva somente a referência da compra.
- Continuar ou consultar uma compra pendente a partir dos planos grava o destino atual na mesma tentativa antes de navegar. As ações usam os botões existentes e bloqueiam cliques repetidos enquanto a gravação está em andamento.
- A conta gratuita consegue usar Início, Despesas e Perfil. Rotas exclusivas e Assistente mostram um aviso antes de montar os consumidores de dados. Manter navegação e apresentação desktop/mobile atuais, tipografia, foco e contraste em ambos os temas.
- Verificar testes de integração da API com provedor simulado, regras da Web e build. A validação visual e de checkout real usa ambiente de teste preparado pelo responsável.

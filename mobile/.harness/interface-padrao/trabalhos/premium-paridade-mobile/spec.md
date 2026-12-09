# Premium no Android e na Web mobile

Fluxo completo porque o app ganha uma tela. A referência é a composição mobile de `web/features/premium/components/PremiumSubscriptionView.tsx` e `PremiumBenefits.tsx`, já escolhida pelo usuário nesta conversa. O pedido autoriza aplicar essa composição no Android, com a paleta própria e sem botão de compra externa.

| Bloco | Referência e reuso | Critério observável |
| --- | --- | --- |
| Entrada pelo Perfil | Atalho Minha assinatura da Web e `SettingsItem` no app | Mesmo título, ícone de diamante e lugar na seção Finanças |
| Tela de acesso | Minha assinatura da Web, `SettingsTopBar` e `StandardBottomBar` no app | Cabeçalho com retorno, cartão de acesso primeiro e navegação móvel do Perfil |
| Benefícios | `PremiumBenefits` da Web | Quatro cartões com a mesma ordem, títulos, descrições, ícones equivalentes e agrupamento por largura |
| Estados e dados | `PremiumSubscriptionView` e resposta existente de acesso do backend | Admin vê acesso completo, cortesia tem origem explícita e a assinatura exibe plano, status, canal e fim do período quando disponíveis |
| Avisos de recurso | `PremiumAreaNotice` e `PremiumGate` | Texto de benefício coerente. O app abre os benefícios internamente e volta à origem. A Web conserva os controles de compra e gerenciamento |

O app usa o tema comum Android/iOS. A Web mobile mantém a tipografia existente, a hierarquia visual e a paleta Web. A implementação segue a referência escolhida, sem etapa de aprovação visual separada. A revisão cobre o contrato, os testes Kotlin compartilhados, o build Android, os alvos Apple e a Web responsiva quando houver servidor iniciado pelo usuário.

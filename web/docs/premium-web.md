# Premium na Web e no PWA

Em **Perfil → Minha assinatura**, a conta consulta os planos e a situação da assinatura. Patrimônio, Relatórios, Compromissos parcelados e Assistente oferecem acesso aos planos quando a conta está no Gratuito. Início, Despesas e Perfil continuam livres. A Web mostra o total e a periodicidade recebidos do catálogo do backend.

O selo do Perfil e do menu da conta mostra **Premium** quando a API confirma acesso por assinatura ou cortesia. Contas administrativas exibem **Administrador**.

## Compra e retorno

1. Entre na conta que vai usar o Premium e selecione o plano mensal ou anual. O checkout hospedado do Mercado Pago abre em uma nova guia e a tela de planos continua aberta.
2. Volte pelo endereço do checkout. Se o navegador estiver sem sessão, entre com a conta da compra. A página consulta a tentativa pelo identificador vinculado à conta. O estado vem do backend.
3. O pagamento confirmado abre a área de origem. Se a origem for um atalho do Assistente, ele reabre na tela identificada. Quem fecha o Mercado Pago sem comprar continua vendo **Assinar** nos planos. O backend guarda a origem atual e determina se reutiliza ou substitui o checkout. A tela de retorno oferece voltar à origem ou aos planos quando a primeira compra ainda não foi concluída. **Minha assinatura** exibe os detalhes da assinatura e do período pago.
4. Use **Cancelar renovação** em **Minha assinatura** para encerrar a cobrança recorrente no Mercado Pago. O período já pago continua válido. A página mostra o plano, o canal, o estado da assinatura e o fim do período pago, inclusive quando existe cortesia ativa.

A compra pode começar no navegador ou no PWA, inclusive no iPhone. Web e PWA usam a mesma conta. A sessão e a autorização podem precisar ser restauradas se o checkout voltar em outro navegador. O destino é uma tela interna conhecida e a volta de uma aba do PWA pode acontecer pelo navegador, conforme o sistema.

## Homologação

Prepare o [backend e o webhook do Mercado Pago](../../backend/docs/premium-billing.md) antes de disponibilizar as telas. Use o ambiente de teste do provedor para conferir preços, mensal/anual, retorno da mesma e de outra sessão, renovação, cancelamento, recusa e estorno. Confira também claro e escuro e larguras de desktop e celular nos navegadores disponíveis. O retorno no Safari do iPhone já foi confirmado. Novos testes manuais no iPhone, inclusive no PWA instalado, são opcionais para o lançamento da Web.

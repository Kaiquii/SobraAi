# Orientacoes para IAs

Este arquivo define regras permanentes para qualquer IA ou pessoa que trabalhar neste projeto.

## Contexto obrigatório do monorepo

Antes de analisar, editar ou executar comandos, execute `npm run ai:context`. Ele inclui o conteúdo atual do `../AGENTS.md` e dos documentos obrigatórios da Web em `../project-rules.json`, além do contexto local configurado. Siga todas essas regras e os documentos específicos referenciados para o fluxo afetado. Se o escopo envolver outro projeto, carregue também seu contexto. Arquivo obrigatório ausente, vazio ou ilegível impede prosseguir; não supor regras nem remover a exigência. Revise o diff contra as regras antes da entrega.

## Antes de alterar codigo

- Leia o `AGENTS.md` da raiz.
- Leia este arquivo.
- Leia `docs/project-architecture.md`.
- Leia `docs/backend-api-contract.md` antes de implementar ou alterar chamadas de API.
- Como este projeto usa Next.js 16, consulte a documentacao local em `node_modules/next/dist/docs/` antes de usar APIs, convencoes ou estruturas do Next.js.
- Entenda a estrutura atual antes de criar arquivos, pastas, componentes ou stores.
- Para alterações visuais ou financeiras, consulte `docs/android-reference.md`, `docs/android-parity-harness.md` e as fontes Android indicadas. O harness registra requisitos e diferenças, não uma aprovação de paridade já implementada.

## Git e preservação do trabalho

- Conferir a branch antes de iniciar o trabalho e antes de cada commit ou push. O projeto deve permanecer na `main`.
- Não criar branches, inclusive temporárias ou com prefixo `codex/`, nem worktrees. Fazer commits e pushes somente na `main` e apenas quando autorizados pelo usuário.
- Se houver outra branch, HEAD destacado ou falha ao consultar o Git, preservar os arquivos e o estado Git, informar o usuário e não avançar com alterações ou commits nessa condição.
- Não executar checkout, switch, reset, stash ou exclusão de branches/worktrees automaticamente. A correção de divergência depende da orientação do usuário; não descartar alterações para passar o harness.
- A regra não autoriza commit ou push. `ai:context` e `ai:doctor` validam `requiredBranch`; `ai:check:quick` e `ai:check` passam pela mesma proteção antes das verificações. O harness apenas consulta a branch, sem realizar operações de escrita no Git.

## Automação de interface: somente navegador

Por orientação permanente do usuário em 24/11/2026, a verificação visual usa somente abas e APIs do navegador. É proibido controlar o PC, usar automação nativa de janelas, capturar a área de trabalho ou emitir atalhos de teclado do sistema, inclusive para contornar uma falha da conexão do navegador. Se a conexão falhar, informar a limitação e continuar apenas com ferramentas de navegador. A regra geral está em `../AGENTS.md` desde a pasta `web/`.

## Execução local do projeto

- Somente o usuário inicia o projeto e controla seu servidor local.
- IAs não devem iniciar ou reiniciar servidores de desenvolvimento ou produção, inclusive para testes visuais, em outra porta ou em segundo plano.
- Não executar `npm run dev`, `next dev`, `npm start` ou comandos equivalentes para subir o aplicativo.
- Para conferir a interface, reutilizar o servidor já iniciado pelo usuário. Se não estiver disponível, pedir que ele o inicie e informar que a validação visual depende disso.
- Não encerrar servidores do usuário sem solicitação explícita. Não deixar processos de prévia rodando após o trabalho.
- Verificações finitas, como lint, checagem de tipos, build e comandos do harness que não iniciam servidores, continuam permitidas.

## Componentes visuais

- Preservar a tipografia padrão Web em desktop, celular/PWA e modais. Não importar fontes Android nem criar famílias por feature ou breakpoint. A paridade com Android preserva a família de fonte Web; a regra permanente está em `rules.md` e no harness.

- Respeitar a distinção obrigatória de plataformas em `rules.md`: desktop preserva os modais Web e dropdowns antigos em lista junto ao campo; celular/PWA usa os modais e seletores semelhantes ao Android. Não aplicar o padrão mobile ao desktop.
- Ao alterar um componente compartilhado, conferir as duas apresentações separadamente. No desktop, conferir lista ancorada e modal centralizado; no celular, conferir seletor modal e o formato Android de cada formulário. Registrar qualquer verificação visual que permaneça pendente.

- Sempre reutilizar componentes visuais existentes antes de criar novos.
- Nao criar varios botoes, modais, inputs, cards ou elementos repetidos quando for possivel ter um componente global reutilizavel.
- Preferir componentes compartilhados em `components/ui` ou `components/layout`.
- Usar `components/ui/dropdown-select.tsx` como dropdown padrao do projeto; nao usar `<select>` nativo em telas ou modais sem justificativa tecnica registrada.
- Usar `components/ui/date-picker.tsx` como seletor de data padrao do projeto; nao usar `<input type="date">` em telas ou modais sem justificativa tecnica registrada.
- Seguir os padroes de componentes em `docs/ui-components.md`.
- Antes de criar um componente novo, procure se ja existe algo equivalente no projeto.
- Novos componentes devem seguir o padrao visual existente do projeto.
- Acoes sensiveis, como sair da conta, excluir despesa ou remover dados, devem usar modal de confirmacao reutilizavel antes de executar a acao.
- Manter header e sidebar reutilizaveis na area autenticada; nao duplicar botao de menu, logout ou troca de tema dentro das paginas.
- A tela inicial autenticada e a tela de inicio informativa sao experiencias separadas.
- O header da area autenticada deve ter um botao discreto para voltar para a tela inicial autenticada.

## Icones

- Este projeto deve usar `lucide-react` para icones.
- Nao criar SVG manual para icones comuns quando existir um icone equivalente no `lucide-react`.
- Manter tamanho, stroke e alinhamento dos icones consistentes com os componentes visuais.
- Em botoes de icone, passar o tamanho pelo prop `size` do icone para evitar icones pequenos, sumidos ou inconsistentes.

## Tema claro e escuro

- A troca de tema é imediata. Não adicionar transições de cor, `transition-all`, `transition` genérico ou durações que animem fundos, texto e bordas ao alternar claro/escuro. O harness verifica essa regra; transições apenas de transformações geométricas não devem incluir cores.

- Toda interface deve funcionar bem em tema claro e escuro.
- O projeto deve usar tema claro/escuro com Tailwind CSS usando a classe `dark`.
- Preferir classes Tailwind explicitas para tema, por exemplo: `bg-slate-100 dark:bg-slate-800`, `text-slate-900 dark:text-slate-100`.
- Sempre verificar contraste, legibilidade, bordas, backgrounds, hover/focus e estados desabilitados nos dois temas.
- Nada visual deve ficar quebrado, ilegivel ou sem contraste em qualquer tema.

## Textos, mensagens e documentação

Aplicar a [política comum de código sem comentários](../../docs/rules.md#código-sem-comentários)
na implementação e revisão do harness. Não adicionar comentários explicativos,
JSDoc, TODO/FIXME ou código comentado; preservar somente diretivas técnicas necessárias.

- Todo texto exibido ao usuário deve ser revisado com cuidado antes de finalizar a alteração.
- Frases completas devem ter pontuação adequada, incluindo ponto final, interrogação ou exclamação quando fizer sentido.
- Textos em português devem usar acentuação correta, como `não`, `mês`, `descrição`, `configuração`, `relatórios`, `usuário` e `salário`.
- Evitar textos sem acabamento, abreviações confusas ou misturas de português sem acento com português acentuado.
- Documentação em Markdown também deve seguir esse cuidado: revisar títulos, parágrafos, listas e instruções antes de entregar.
- Labels curtos, nomes de botões, itens de menu e placeholders podem ficar sem ponto final quando isso for mais natural na interface.
- Não alterar valores técnicos, contratos de API, nomes de variáveis, rotas ou enums apenas para acentuar texto. Exemplo: manter `Salario` quando esse for o valor esperado pelo back-end.

## Estado

- Estados globais ou compartilhados devem ser organizados com Zustand.
- Sempre respeitar a arquitetura de stores existente.
- Evitar espalhar estados globais em componentes quando eles pertencem a uma store.
- Estados locais simples podem ficar no componente quando nao precisam ser compartilhados.

## Consumo de APIs

- Este projeto deve usar Axios para consumir APIs.
- Nao usar `fetch` diretamente para chamadas HTTP da aplicacao, salvo quando houver uma justificativa tecnica clara.
- Configuracoes compartilhadas do Axios devem ficar em `lib/api.ts`.
- A base URL da API deve ser lida de `NEXT_PUBLIC_API_BASE_URL` no `.env`.
- Chamadas especificas de uma feature devem ficar em `features/<feature>/api`.
- As regras de comportamento da integracao ficam em `docs/backend-api-contract.md`; detalhes de transporte nao devem ser registrados em Markdown publico.
- Evitar espalhar URLs, headers e tratamento de erro diretamente em componentes.

## Responsividade

- Toda tela deve ser pensada para mobile, tablet e desktop.
- O site precisa ser flexivel e responsivo, mesmo existindo um app Android.
- Evitar layouts fixos que quebrem em telas pequenas.
- Validar espacos, tamanhos de texto, botoes, formularios e navegacao em mobile.

## Manutencao

- O codigo deve ser facil de entender, alterar e evoluir.
- Evitar duplicacao desnecessaria.
- Preferir nomes claros e organizacao por responsabilidade.
- Criar abstracoes apenas quando elas simplificam o projeto de verdade.
- Manter arquivos, pastas e componentes coerentes com a estrutura atual do projeto.

# Código sem comentários

Orientação permanente do usuário em 17/12/2026, válida para Mobile, Web, Admin e Backend.

- Não escrever comentários explicativos no código, testes, scripts ou configurações mantidos pelo projeto. Isso inclui comentários de linha/bloco, GoDoc, JSDoc, KDoc, TODO/FIXME e código desativado por comentário.
- Usar nomes claros e funções bem delimitadas para expressar a intenção. Explicações de contratos, decisões e operação pertencem à documentação Markdown.
- Preservar diretivas técnicas necessárias à compilação, execução ou ferramentas, como `//go:build`, `//go:embed`, shebangs, `#requires`, referências de tipos e instruções funcionais de lint/compilação. Não remover uma diretiva como se fosse texto explicativo.
- Não editar dependências, código de terceiros, arquivos gerados ou snapshots históricos para aplicar essa preferência.
- O implementador e o revisor do harness devem conferir essa regra em arquivos novos e alterados, preservando o comportamento e as diretivas necessárias.

Este documento integra o contexto comum em `project-rules.json`, carregado nos quatro
projetos. A conferência faz parte da implementação e da revisão; não substitui os
testes e verificações de cada projeto.

# Widgets legíveis e inclusão direta

Fluxo completo: redesign autorizado pelo pedido de melhorar aparência e facilitar inclusão.
A autonomia global do usuário permite decisões de rotina e execução completa sem novo aceite.
Implementação direta sem mock separado; as capturas fornecidas são a referência dos problemas.
Escolhas do agente: azul mais sóbrio no resumo, superfícies de alto contraste, cifras maiores,
largura inicial de quatro células nos widgets gerais e escolha da fonte em um toque.

Reuso: layouts RemoteViews existentes, FinanceWidgetRendering e paleta widget_colors Android;
FinanceWidgetView e WidgetMoney SwiftUI. Os widgets são exceção nativa documentada,
sem nova biblioteca ou componente público. Snapshot, privacidade e Premium preservados.

Critérios: galeria com exemplos sintéticos nos quatro tipos; nenhum exemplo em widget instalado;
três tipos sem configuração; fonte individual com escolha direta; privacidade do app prevalece;
respeitar autenticação, períodos, negativos e acesso Premium. harnessVerify verifica Android/KMP.
Aparência, fonte ampliada, launcher e configuração real exigem conferência pelo usuário.
Swift e WidgetKit exigem Mac/Xcode; não iniciar aparelhos nem simuladores.

## Versão 2 — fidelidade ao mock aprovado

O usuário aprovou a imagem gerada e pediu explicitamente aplicar esse visual e gerar
novo APK para teste. Referência: exec-c3504057-6b5b-4b1a-acc0-fa232c7a74c9.png,
na pasta de imagens geradas da sessão, fora do repositório. O HTML anterior não
representa essa aprovação: a imagem gerada é a referência vigente.

Resumo: título de 22 sp, disponível e cifra centralizados, números em negrito,
recebido/gasto alinhados às extremidades e separados por linha translúcida.
Restante: fontes e cifras centralizadas, divisórias verticais no par principal
e na faixa inferior; cabeçalho à esquerda e período à direita.
Categorias: marcadores de 7 x 22 dp, nomes de 17 sp, cifras de 19 sp em negrito
e linhas separadoras abaixo de cada categoria; rodapé de 14 sp.
Fonte individual: título de 22 sp, cifra de 32 sp em negrito, mês e rodapé menores.
Cantos arredondados existentes e comportamento de inclusão direta preservados.
Ajustes equivalentes no SwiftUI; formatos compactos Apple se adaptam à família.

Galeria usa os mesmos layouts e tipografia, com strings fictícias estilizadas.
Não publicar exemplos no snapshot real. Revisar XML, estados ocultos/Premium,
compilar com harnessVerify e fornecer APK com nome diferente do anterior.
Não prometer igualdade de pixels sem comparação no launcher/dispositivo.

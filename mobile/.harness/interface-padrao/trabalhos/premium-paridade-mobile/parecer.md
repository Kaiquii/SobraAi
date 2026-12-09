# Revisão da paridade do Premium

A sessão principal revisou a implementação comum de `PremiumSubscriptionScreen`, o atalho no Perfil, a abertura pelo aviso Premium e a referência Web de `PremiumSubscriptionView` e `PremiumBenefits`. As duas apresentações seguem a mesma ordem dos benefícios e identificam o acesso de administrador, cortesia e assinatura. O app usa os dados existentes de assinatura e abre os benefícios por navegação interna. A Web concentra as ações de compra e cobrança.

- Web em largura de 390 px. O cabeçalho tem o título e a ação de retorno, Perfil aparece selecionado e os quatro benefícios ficam em uma coluna sem rolagem horizontal. Em 1280 px, os controles próprios do desktop e o acesso aos planos apareceram. Nenhuma compra foi iniciada.
- Verificações automatizadas. Os 146 testes, o Lint e o build da Web passaram. No Android/KMP, os 367 testes JVM passaram, assim como a guarda de 16 telas comuns, a compilação dos alvos Apple, o Lint de debug e release e a geração do APK e do AAB. O AAB gerado está sem assinatura.
- Regra permanente. Os modos `doctor` de Web e mobile validaram o mapa com a regra comum de paridade. Login, paletas, tipografia Web e checkout Web ficam nas exceções já aprovadas.
- Pendente. Conferir a tela nativa em aparelho, incluindo temas, fonte ampliada, retorno pelo aviso e os quatro tipos de acesso. A compilação dos alvos Apple não inclui Swift, Xcode ou execução em iPhone.

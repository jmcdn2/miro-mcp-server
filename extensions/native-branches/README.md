# Ramos do mapa

Painel opcional para corrigir mapas mentais nativos já criados, inclusive pelo MCP.
Use primeiro o campo direction em miro_create_mindmap_node para filhos diretos da raiz.
Se a resposta indicar divergência, confira o nó com miro_get_mindmap_node antes de tentar o painel.

## Instalação de teste

1. Sirva index.html, panel.html, panel.mjs e branches.mjs na mesma pasta HTTPS, com módulos servidos como JavaScript e suporte a iframe do Miro.
2. Em Your apps no Miro, configure um app privado com Web SDK v2, URL do index.html e permissões boards:read e boards:write. Instale na equipe de teste.
3. Abra o app no quadro, selecione uma única raiz e clique em Ler seleção. Ajuste apenas os ramos necessários e aplique.
4. Reabra o quadro e confira se o lado persistiu. Confirme os IDs via MCP. Em caso de falha parcial, leia novamente antes de repetir.

O painel usa o [Web SDK experimental](https://developers.miro.com/docs/websdk-reference-mindmap-node).
O Miro controla o reposicionamento dos descendentes. O painel não cria ou exclui itens, não armazena credenciais e não requer um servidor MCP modificado. A aplicação é manual e as gravações são sequenciais. A releitura pelo SDK não garante persistência após recarregar o quadro.

## Verificação local

Execute `node --test branches.test.mjs` com Node 22 ou posterior.
Testes simulados. Tipos verificados com @mirohq/websdk-types 2.17.2 e TypeScript 5.9.3.

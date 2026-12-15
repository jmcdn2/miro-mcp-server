# Mapas do MCP

App de quadro do Miro que transforma em mapa mental nativo os cartões criados por `miro_create_mindmap`.

## Por que existe

A API REST desenha a linha de um ramo à esquerda como se ele estivesse à direita, mesmo devolvendo `direction: start`, e não permite corrigir depois. O Web SDK desenha certo, mas só roda com um quadro aberto. O servidor deixa a estrutura em um cartão e o app desenha o mapa.

Corrigir pelo SDK um mapa criado pela API foi testado e descartado: com o quadro aberto durante a criação, o cliente do Miro recebe posições erradas, e lado e ordem dos ramos se perdem.

## Instalação

1. No Miro, em Your apps, crie um app com Web SDK v2, App URL `https://<servidor>/mindmap-app/` e permissões `boards:read` e `boards:write`.
2. Instale na equipe dos quadros.

Com um quadro aberto, o app procura cartões pendentes a cada 5 segundos. O ícone do app procura na hora e tenta de novo os que falharam.

## Privacidade

- A página é pública e estática. Não contém token nem dados de quadros.
- O app roda no navegador do usuário. A Content-Security-Policy bloqueia envio de dados a outros endereços.
- Ele lê os cartões do quadro e só altera os que têm a marca invisível do MCP no título.

## Limites

- O mapa aparece quando alguém com permissão de edição abre o quadro. Até lá existe só o cartão.
- `miro_create_mindmap_node` segue com a limitação da API: use só para ramos à direita.

## Atualizar a partir do original

Arquivos próprios: `mindmapapp/`, `miro/mindmap_outline*.go` e `tools/definitions_mindmap_outline.go`. Nos arquivos do projeto original há uma linha em `tools/definitions.go`, uma em `tools/handlers.go`, duas em `http.go` e uma em `tools/definitions_test.go`.

Testes: `go test ./...` e `node --test mindmapapp/static/mindmap.test.mjs`.

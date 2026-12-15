import {isPending, draw} from './mindmap.mjs'

const {board} = miro
const me = crypto.randomUUID()
const failed = new Set()
let busy = false

async function scan() {
  if (busy) return 0
  busy = true
  let drawn = 0
  try {
    for (const card of (await board.get({type: 'card'})).filter(isPending)) {
      if (failed.has(card.id)) continue
      try {
        if (await draw(board, card, me)) drawn++
      } catch (err) {
        // The card stays on the board with the outline. Not retried until reload.
        failed.add(card.id)
        console.error('Mapas do MCP:', err)
        await board.notifications.showError('Mapa mental não criado: ' + err.message.slice(0, 40))
      }
    }
  } finally { busy = false }
  return drawn
}

board.ui.on('icon:click', async () => {
  failed.clear()
  const drawn = await scan()
  await board.notifications.showInfo(drawn ? `Mapas criados: ${drawn}` : 'Nenhum mapa pendente neste quadro.')
})

// Items created through the REST API do not fire items:create, hence the polling.
for (;;) {
  await scan().catch(err => console.error('Mapas do MCP:', err))
  await new Promise(r => setTimeout(r, 5000))
}

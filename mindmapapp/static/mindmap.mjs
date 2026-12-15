// Replaces the cards written by miro_create_mindmap with native mind maps.
//
// The REST API cannot create a left-hand branch correctly: it draws the line as
// if the branch were on the right. The Web SDK can, but only runs on an open
// board. So the server leaves the outline in a card and this app draws it.

// Invisible mark at the end of the title. Other cards are never touched.
const MARK = '\u2063\u200C\u2063'
const CLAIM_MS = 60_000

export const isPending = card => card.title?.includes(MARK) ?? false

/**
 * Reads the outline: one <p> per line, two spaces per level, and an arrow for
 * the side of each main branch. Text stays HTML-escaped, as the SDK expects.
 */
export function parse(description) {
  const lines = [...(description ?? '').matchAll(/<p>(.*?)<\/p>/gs)]
    .map(m => m[1].replaceAll('&nbsp;', ' ').replaceAll('\u00A0', ' '))
    .filter(line => line.trim())
  if (lines.length < 2) throw Error('estrutura vazia')
  const root = {nodeView: {content: lines[0].trim()}, children: []}
  const path = [root]
  for (const line of lines.slice(1)) {
    const depth = line.search(/\S/) / 2 + 1
    let text = line.trim()
    const node = {children: []}
    if (depth === 1) {
      if (!/^[←→] /.test(text)) throw Error('ramo sem lado: ' + text)
      node.direction = text[0] === '←' ? 'start' : 'end'
      text = text.slice(2)
    }
    if (!path[depth - 1]) throw Error('nível inválido: ' + text)
    node.nodeView = {content: text}
    path[depth - 1].children.push(node)
    path.length = depth
    path.push(node)
  }
  return root
}

/**
 * Takes a card for this window, so that the same board open in a second tab or
 * in the desktop app does not draw the map twice. A claim left by a window that
 * was closed expires.
 */
async function claim(board, card, me, wait) {
  const held = await card.getMetadata('claim')
  if (held?.done || (held && held.by !== me && Date.now() - held.at < CLAIM_MS)) return null
  await card.setMetadata('claim', {by: me, at: Date.now()})
  await wait(1500)
  const [fresh] = await board.get({id: card.id})
  if (!fresh || (await fresh.getMetadata('claim'))?.by !== me) return null
  return fresh
}

/** Draws one pending card as a mind map and removes the card. */
export async function draw(board, card, me, wait = ms => new Promise(r => setTimeout(r, ms))) {
  const tree = parse(card.description)
  const mine = await claim(board, card, me, wait)
  if (!mine) return null
  const root = await board.experimental.createMindmapNode(
    {...tree, layout: 'horizontal', x: mine.x, y: mine.y})
  // Recorded before removing: if the removal fails, the map is not drawn again.
  await mine.setMetadata('claim', {by: me, done: true})
  await board.remove(mine)
  return root
}

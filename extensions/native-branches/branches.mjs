// @ts-check
/** @param {typeof miro.board.experimental} api */
export async function snapshot(api) {
  const selection = await api.getSelection()
  if (selection.length === 1) {
    const [root] = await api.get({id:selection[0].id})
    if (root?.type === 'mindmap_node' && 'isRoot' in root && root.isRoot && root.id === selection[0].id) {
      const children = await root.getChildren()
      return {id:root.id, layout:root.layout, children}
    }
  }
  throw Error('Selecione apenas a raiz de um mapa mental nativo.')
}

/**
 * @param {typeof miro.board.experimental} api
 * @param {Awaited<ReturnType<typeof snapshot>>} before
 * @param {Map<string, string>} edits
 */
export async function apply(api, before, edits) {
  const current = await snapshot(api)
  if (current.id !== before.id || current.layout !== before.layout)
    throw Error('O mapa mudou. Leia a seleção novamente.')
  /** @type {{child: (typeof current.children)[number], direction:'start'|'end'}[]} */
  const pending = []
  for (const [id, direction] of edits) {
    const child = current.children.find(node => node.id === id)
    const old = before.children.find(node => node.id === id)
    if (!child || !old || old.direction !== child.direction ||
        (direction !== 'start' && direction !== 'end'))
      throw Error('Ramo inválido ou alterado. Leia a seleção novamente.')
    if (child.direction !== direction) pending.push({child, direction})
  }
  let count = 0
  for (const {child, direction} of pending) {
    try {
      child.direction = direction
      await child.sync()
      const [saved] = await api.get({id:child.id})
      if (saved?.type !== 'mindmap_node' || saved.id !== child.id || !('direction' in saved) || saved.direction !== direction) throw Error()
      count++
    } catch {
      throw Error('Ramos confirmados até a falha: ' + count + '. Confira o mapa e leia a seleção novamente.')
    }
  }
  return count
}

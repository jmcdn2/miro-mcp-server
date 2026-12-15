import {snapshot, apply} from './branches.mjs'
const api = miro.board.experimental
const load = /** @type {HTMLButtonElement} */ (document.querySelector('#load'))
const save = /** @type {HTMLButtonElement} */ (document.querySelector('#save'))
const status = document.querySelector('[role=status]')
const list = document.querySelector('#branches')
const edits = new Map()
let before
load.onclick = async () => {
  load.disabled = save.disabled = true
  edits.clear()
  list.replaceChildren()
  try {
    before = await snapshot(api)
    const vertical = before.layout === 'vertical'
    status.textContent = 'Ramos principais: ' + before.children.length
    for (const [i, child] of before.children.entries()) {
      const label = document.createElement('label')
      const select = document.createElement('select')
      label.textContent = child.nodeView.content?.replace(/<[^>]*>/g,'').trim() || 'Ramo ' + (i+1)
      select.add(new Option('Manter', ''))
      select.add(new Option(vertical ? 'Acima' : 'Esquerda', 'start'))
      select.add(new Option(vertical ? 'Abaixo' : 'Direita', 'end'))
      select.value = child.direction ?? ''
      select.onchange = () => {
        if (select.value && select.value !== child.direction) edits.set(child.id, select.value)
        else edits.delete(child.id)
        save.disabled = !edits.size
      }
      label.append(select)
      list.append(label)
    }
  } catch (err) { status.textContent = err.message }
  finally { load.disabled = false }
}
save.onclick = async () => {
  load.disabled = save.disabled = true
  list.replaceChildren()
  status.textContent = 'Aplicando…'
  try { status.textContent = 'Alterações confirmadas: ' + await apply(api, before, edits) }
  catch (err) { status.textContent = err.message }
  finally { load.disabled = false }
}

import test from 'node:test'
import assert from 'node:assert/strict'
import {isPending, parse, draw} from './mindmap.mjs'

const TITLE = 'Mapa mental: Raiz\u2063\u200C\u2063'
const OUTLINE = '<p>Raiz &amp; cia</p><p>← E1</p><p>&nbsp;&nbsp;E1.1</p><p>\u00A0\u00A0\u00A0\u00A0E1.1.1</p><p>  E1.2</p><p>→ a &lt; b</p>'
const now = async () => {}

function fixture({removeFails, createFails} = {}) {
  const meta = {}, created = []
  const state = {cards: [{id: 'c', title: TITLE, description: OUTLINE, x: 7, y: 9,
    getMetadata: async k => meta[k], setMetadata: async (k, v) => { meta[k] = v }}], created, meta}
  const board = {
    get: async () => [...state.cards],
    remove: async () => { if (removeFails) throw Error('remove'); state.cards = [] },
    experimental: {createMindmapNode: async t => { if (createFails) throw Error('create'); created.push(t); return {id: 'm'} }},
  }
  return {board, state, card: state.cards[0]}
}

test('only marked cards are pending', () => {
  assert.equal(isPending({title: TITLE}), true)
  assert.equal(isPending({title: 'Mapa mental: Raiz'}), false)
  assert.equal(isPending({}), false)
})

test('parses sides, levels and escaped text', () => {
  const t = parse(OUTLINE)
  assert.equal(t.nodeView.content, 'Raiz &amp; cia')
  assert.deepEqual(t.children.map(n => [n.nodeView.content, n.direction]), [['E1', 'start'], ['a &lt; b', 'end']])
  assert.deepEqual(t.children[0].children.map(n => n.nodeView.content), ['E1.1', 'E1.2'])
  assert.equal(t.children[0].children[0].children[0].nodeView.content, 'E1.1.1')
  assert.equal(t.children[0].children[0].direction, undefined)
})

test('rejects a broken outline before writing anything', async () => {
  for (const bad of ['', '<p>Raiz</p>', '<p>R</p><p>sem lado</p>', '<p>R</p><p>→ a</p><p>    salto</p>']) {
    const {board, card, state} = fixture()
    card.description = bad
    await assert.rejects(draw(board, card, 'me', now))
    assert.deepEqual(state.meta, {})
  }
})

test('draws at the position of the card and removes it', async () => {
  const {board, card, state} = fixture()
  assert.equal((await draw(board, card, 'me', now)).id, 'm')
  assert.deepEqual([state.created[0].x, state.created[0].y, state.created[0].layout], [7, 9, 'horizontal'])
  assert.equal(state.cards.length, 0)
})

test('two windows draw the map once', async () => {
  const {board, card, state} = fixture()
  const pause = () => new Promise(r => setTimeout(r, 10))
  const done = await Promise.all([draw(board, card, 'a', pause), draw(board, card, 'b', pause)])
  assert.equal(done.filter(Boolean).length, 1)
  assert.equal(state.created.length, 1)
})

test('respects a live claim and takes over an expired one', async () => {
  const {board, card, state} = fixture()
  state.meta.claim = {by: 'other', at: Date.now()}
  assert.equal(await draw(board, card, 'me', now), null)
  state.meta.claim.at -= 61_000
  assert.ok(await draw(board, card, 'me', now))
})

test('a failed removal never draws the map again', async () => {
  const {board, card, state} = fixture({removeFails: true})
  await assert.rejects(draw(board, card, 'me', now))
  assert.equal(await draw(board, card, 'me', now), null)
  assert.equal(state.created.length, 1)
})

test('a failed creation keeps the card', async () => {
  const {board, card, state} = fixture({createFails: true})
  await assert.rejects(draw(board, card, 'me', now))
  assert.equal(state.cards.length, 1)
})

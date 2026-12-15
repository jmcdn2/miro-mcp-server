import test from 'node:test'
import assert from 'node:assert/strict'
import {snapshot, apply} from './branches.mjs'
function fixture() {
  const writes = []
  const data = {a:'end', b:'start'}
  const child = id => ({id, type:'mindmap_node', direction:data[id], async sync(){
    writes.push(id)
    data[id] = this.direction
  }})
  const root = {type:'mindmap_node',id:'r', isRoot:true, layout:'horizontal', getChildren:async()=>Object.keys(data).map(child)}
  const api = {getSelection:async()=>[root], get:async({id})=>[id==='r'?root:child(id)]}
  return {api, writes, data, root}
}
test('changes both sides, reads back, then skips identical edits',async()=>{
  const {api,writes,data} = fixture()
  const changes = new Map([['a','start'],['b','end']])
  assert.equal(await apply(api,await snapshot(api),changes),2)
  assert.deepEqual(data,{a:'start',b:'end'})
  assert.equal(await apply(api,await snapshot(api),changes),0)
  assert.deepEqual(writes,['a','b'])
})
for (const problem of ['descendant','layout','concurrent','selection','invalid']) {
  test('no writes on '+problem, async()=>{
    const {api,writes,root,data} = fixture()
    const before = await snapshot(api)
    const edits = new Map([['a','start'],['b','end']])
    if (problem==='descendant') edits.set('other','end')
    if (problem==='layout') root.layout='vertical'
    if (problem==='concurrent') data.b='end'
    if (problem==='selection') api.getSelection=async()=>[]
    if (problem==='invalid') edits.set('b','left')
    await assert.rejects(apply(api,before,edits))
    assert.deepEqual(writes,[])
  })
}
test('rejects ignored direction', async()=>{
  const {api}=fixture()
  const get=api.get
  api.get=async filter=>filter.id==='a'?[{type:'mindmap_node',id:'a',direction:'end'}]:get(filter)
  await assert.rejects(apply(api,await snapshot(api),new Map([['a','start']])),/falha: 0/)
})

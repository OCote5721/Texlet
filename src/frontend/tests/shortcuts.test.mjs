import assert from 'node:assert/strict'
import test from 'node:test'
import {binding, conflict, formatShortcut, shortcuts, workspaceAction} from '../src/shortcuts.ts'

function press(key, overrides = {}, mac = true, flags = {}) {
  const event = { key, metaKey: mac, ctrlKey: !mac, ...flags }
  return workspaceAction(event, mac, overrides)
}

test('shortcut catalog is unambiguous and labels occupied combinations', () => {
  assert.equal(new Set(shortcuts.map(s => s.id)).size, shortcuts.length)
  for (const item of shortcuts) assert.equal(conflict(item.id, item.key, {}), undefined)
  assert.equal(conflict('compile','u',{}), '撤销选区更改')
  assert.equal(conflict('compile','s',{}), '导出预览为 PDF')
  assert.equal(conflict('compile','shift+p',{}), '展开或收起导言区')
  assert.equal(conflict('compile','shift+p',{preamble:'r'}), undefined)
  assert.equal(conflict('compile','r',{preamble:'r'}), '展开或收起导言区')
  assert.equal(formatShortcut('shift+d',true), '⌘⇧D')
  assert.equal(formatShortcut('shift+d',false), 'Ctrl+Shift+D')
  assert.equal(formatShortcut('enter',true), '⌘Enter')
})

test('compile binding can move, keeping Enter, and restoring defaults releases the custom key', () => {
  for (const mac of [true,false]) {
    assert.equal(press('T', null, mac), 'compile')
    const custom = {compile:'shift+b',duplicate:'t'}
    assert.equal(press('B',custom,mac,{shiftKey:true}), 'compile')
    assert.equal(press('Enter',custom,mac), 'compile')
    assert.equal(press('t',custom,mac), 'duplicate')
    assert.equal(press('B',{},mac,{shiftKey:true}), undefined)
    assert.equal(press('t',{},mac), 'compile')
    for (const flags of [{isComposing:true},{defaultPrevented:true},{shiftKey:true},{metaKey:false,ctrlKey:false},
      {altKey:true},{metaKey:true,ctrlKey:true},{metaKey:!mac,ctrlKey:mac}]) {
      assert.equal(press('t',{},mac,flags), undefined)
    }
    for (const spec of shortcuts.filter(s => s.editable)) {
      const key = binding(spec, {})
      assert.equal(press(key.at(-1),{},mac,{shiftKey:key.startsWith('shift+')}), spec.mac && !mac ? undefined : spec.id)
    }
  }
})

test('preview zoom and system editing keys keep their original behavior', () => {
  assert.equal(press('='), 'zoom-in')
  assert.equal(press('+',{},true,{shiftKey:true}), 'zoom-in')
  assert.equal(press('0'), 'zoom-reset')
  assert.equal(press('-'), 'zoom-out')
  for (const k of ['0','-','Enter']) assert.equal(press(k,{},true,{shiftKey:true}), undefined)
  for (const k of ['x','c','v','j','z','n','w','/']) assert.equal(press(k), undefined)
})

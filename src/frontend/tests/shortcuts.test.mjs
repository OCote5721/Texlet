import assert from 'node:assert/strict'
import test from 'node:test'
import {binding, conflict, formatShortcut, rebind, recordedShortcut, shortcuts, workspaceAction} from '../src/shortcuts.ts'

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

test('recorded keys use the same spelling and conflicts as the native and WebView bindings', () => {
  for (const mac of [true, false]) {
    const changes = {history:'b'}
    for (const [key, shift, expected] of [['R',false,'r'],['B',true,'shift+b'],['h',true,'shift+h'],['t',false,'t']]) {
      const result = recordedShortcut('compile',key,shift,mac,changes)
      assert.deepEqual(result, {key:expected,error:''})
      assert.equal(press(key,{...changes,compile:result.key},mac,{shiftKey:shift}), 'compile')
    }
    for (const [key, shift, label] of [['S',false,'导出预览为 PDF'],['w',false,'关闭窗口'],['b',false,'历史记录'],
      ['Enter',false,'编译公式（备用）'],['+',true,'放大预览'],['=',false,'放大预览'],['/',false,'切换行注释']]) {
      assert.equal(recordedShortcut('compile',key,shift,mac,changes).error, '已用于「' + label + '」')
    }
    for (const invalid of ['','1','F7','ä','ArrowUp','Dead']) {
      const result = recordedShortcut('compile',invalid,false,mac,changes)
      assert.equal(result.key, '')
      assert.ok(result.error.includes(mac ? '⌘' : 'Ctrl'))
    }
  }
})

test('unassigning shortcuts frees their keys and preserves the alternate compile command', () => {
  const compile = shortcuts.find(s => s.id === 'compile')
  const history = shortcuts.find(s => s.id === 'history')
  const original = {compile:'b'}
  const cleared = rebind(history, '', rebind(compile, '', original))
  assert.deepEqual(original, {compile:'b'})
  assert.deepEqual(cleared, {compile:'',history:''})
  assert.equal(binding(compile, cleared), '')
  assert.equal(formatShortcut('', true), '未设置')
  assert.equal(formatShortcut('', false), '未设置')
  assert.equal(conflict('duplicate', '', cleared), undefined)
  assert.equal(conflict('duplicate', 'shift+h', cleared), undefined)
  assert.match(recordedShortcut('compile','',false,true,cleared).error, /英文字母/)
  for (const mac of [true,false]) {
    for (const key of ['b','t','']) assert.equal(press(key, cleared, mac), undefined)
    assert.equal(press('h',cleared,mac,{shiftKey:true}), undefined)
    assert.equal(press('Enter',cleared,mac), 'compile')
    assert.equal(press('t',rebind(history,'t',cleared),mac), 'history')
    assert.equal(press('t',rebind(compile,'t',cleared),mac), 'compile')
  }
  assert.deepEqual(rebind(compile,'t',cleared), {history:''})
})

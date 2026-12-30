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
  assert.equal(conflict('compile','s',{}), '导出预览')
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
      if (!key) continue
      assert.equal(press(key.at(-1),{},mac,{shiftKey:key.includes('shift+'),altKey:key.startsWith('alt+')}), spec.mac && !mac ? undefined : spec.id)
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
    for (const [key, shift, label] of [['S',false,'导出预览'],['w',false,'关闭窗口'],['b',false,'历史记录与收藏库'],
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

test('Option+C uses the letter even if WebKit reports a symbol', () => {
  assert.equal(press('ç', {}, true, {altKey:true, code:'KeyC'}), 'copy')
  assert.equal(press('c', {}, true, {shiftKey:true}), undefined)
  assert.equal(press('c', {copy:'shift+c'}, true, {shiftKey:true}), 'copy')
  assert.equal(formatShortcut('alt+c',true), '⌘⌥C')
  assert.equal(recordedShortcut('copy','c',false,true,{},true).key,'alt+c')
  assert.equal(recordedShortcut('compile','c',false,true,{},true).error,'已用于「复制预览」')
  assert.ok(recordedShortcut('compile','c',false,false,{},true).error)
})

import { previewMenu } from '../src/previewMenu.ts'
test('both format submenus dispatch one-shot actions without shifting the other commands', () => {
  const log = []
  const make = (mac, ready, changes = {}) => previewMenu(mac, ready, 'pdf-outlined', changes,
    (...args) => log.push(args), clipboard => log.push(clipboard), () => log.push('duplicate'), () => log.push('history'))
  const {items,run} = make(true,true)
  assert.deepEqual(items.slice(0,2).map(x=>x.title), ['复制为','导出为'])
  assert.equal(items[0].choices[0].shortcut,'alt+c')
  assert.equal(items[1].choices[0].shortcut,'s')
  assert.equal(make(true,true,{copy:''}).items[0].choices[0].shortcut,'')
  assert.equal(make(true,true,{copy:'b'}).items[0].choices[0].shortcut,'b')
  for (const f of run) f()
  const options = ['', 'pdf-outlined', 'pdf', 'png', 'jpeg', 'tiff', 'svg', 'eps', 'text', 'mathml', 'rtfd']
  assert.deepEqual(log, [...options.map(id=>['copy',id]), ...options.map(id=>['save',id]), true,false,'duplicate','history'])
  assert.equal(make(false,true).items[0].title,'导出为')
  assert.equal(make(true,false).items[0].title,'粘贴公式')
  assert.equal(make(false,false).items[0].title,'打开公式…')
})

test('per-format bindings stay independent from the default and the submenu follows overrides', () => {
  const flags = { altKey:true, shiftKey:true, code:'KeyC' }
  assert.equal(press('Ç',{},true,flags),'copy:pdf-outlined')
  assert.equal(press('S',{},true,{...flags,code:'KeyS'}),'save:pdf-outlined')
  assert.equal(press('S',{},false,{...flags,code:'KeyS'}),'save:pdf-outlined')
  assert.equal(press('C',{},false,flags),undefined)
  assert.equal(recordedShortcut('save:svg','s',true,true,{},true).error,'已用于「导出为PDF（轮廓字体）」')
  const changes = {'copy:pdf-outlined':'','copy:svg':'alt+shift+c','save:mathml':'b'}
  assert.equal(press('Ç',changes,true,flags),'copy:svg')
  assert.equal(press('b',changes,true),'save:mathml')
  assert.equal(formatShortcut('alt+shift+s',true),'⌘⌥⇧S')
  const groups = previewMenu(true,true,'jpeg',changes).items
  assert.equal(groups[0].choices[0].shortcut,'alt+c')
  assert.equal(groups[0].choices[1].shortcut,'')
  assert.equal(groups[0].choices.find(item=>item.title==='SVG').shortcut,'alt+shift+c')
  assert.equal(groups[1].choices.find(item=>item.title.startsWith('MathML')).shortcut,'b')
})

test('the default transfer row names the imported original until compilation', () => {
  const calls = []
  const menu = previewMenu(true, true, 'pdf-outlined', {}, (...args)=>calls.push(args),
    ()=>{}, ()=>{}, ()=>{}, 'tiff')
  assert.equal(menu.items[0].choices[0].title, '原格式 · TIFF')
  assert.equal(menu.items[1].choices[0].title, '原格式 · TIFF')
  menu.run[0]()
  menu.run[menu.items[0].choices.length]()
  assert.deepEqual(calls,[['copy',''],['save','']])
})

test('favorite targets the preview and leaves the nested transfer indices intact', () => {
  for (const mac of [true, false]) {
    let saved = 0
    const menu = ready => previewMenu(mac, ready, 'pdf-outlined', {}, () => {}, () => {}, () => {}, () => {}, undefined, () => saved++)
    assert.equal(menu(false).items.some(i => i.icon === 'star'), false)
    const { items, run } = menu(true)
    const index = items.findIndex(i => i.icon === 'star')
    assert.equal(index, mac ? 2 : 1)
    run[items.slice(0,index).reduce((n,i) => n + i.choices.length,0)]()
    assert.equal(saved, 1)
  }
})

test('favorite follows both platform shortcuts and current menu binding', () => {
  for (const mac of [true, false]) {
    assert.equal(press('d', {}, mac), 'favorite')
    assert.equal(press('d', {}, mac, {shiftKey:true}), 'duplicate')
    assert.equal(press('d', {favorite:''}, mac), undefined)
    assert.equal(press('b', {favorite:'b'}, mac), 'favorite')
    const menu = previewMenu(mac,true,'png',{favorite:'b'},()=>{},()=>{},()=>{},()=>{},undefined,()=>{})
    assert.equal(menu.items.find(i => i.icon==='star').shortcut, 'b')
  }
})

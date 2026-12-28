import assert from 'node:assert/strict'
import test from 'node:test'
import { undo, redo, toggleLineComment } from '@codemirror/commands'
import { syntaxTree } from '@codemirror/language'
import { EditorSelection } from '@codemirror/state'
import { editorColors, palettes } from '../src/editorColors.ts'
import { bracketInput, removePair, texState, changeLanguage, changeEditing, insertIndent } from '../src/texEditor.ts'

function pane(doc, math = false) {
  const target = { state: texState(doc, math ? 'inline' : 'text') }
  target.dispatch = transaction => { target.state = transaction.state }
  return target
}

test('language changes preserve selection and isolated undo history', () => {
  const body = pane('E=mc^2', true)
  const preamble = pane(String.raw`\usepackage{amsmath}`)
  const other = pane('', true)
  body.dispatch(body.state.update({changes:{from: 0, to: 6, insert: 'x+y'}, selection: {anchor: 2}}))
  body.dispatch(body.state.update({effects: changeLanguage('text')}))
  assert.equal(body.state.selection.main.head, 2)
  assert.ok(undo(body))
  assert.equal(body.state.doc.toString(), 'E=mc^2')
  assert.ok(redo(body))
  assert.equal(body.state.doc.toString(), 'x+y')
  assert.equal(undo(preamble), false)
  assert.equal(undo(other), false)
  assert.equal(other.state.doc.length, 0)
})

test('LaTeX commands, comments and independent line numbers', () => {
  for (const math of [false, true]) {
    const doc = '\\frac{1}{2}\n% 中文注释'
    const editor = pane(doc, math)
    assert.equal(editor.state.doc.lineAt(0).number, 1)
    assert.equal(editor.state.doc.lines, 2)
    const tree = syntaxTree(editor.state)
    assert.match(tree.toString(), math ? /escape,tagName/ : /macroName/)
    assert.match(tree.toString(), /comment/)
    assert.ok(toggleLineComment(editor))
    assert.ok(editor.state.doc.line(1).text.startsWith('%'))
    assert.ok(undo(editor))
    assert.equal(editor.state.doc.toString(), doc)
  }
})

test('changing preferences keeps undo, tab indentation and LaTeX commands independent', () => {
  const editor = pane('abc')
  assert.ok(insertIndent(editor))
  assert.equal(editor.state.doc.toString(), '  abc')
  editor.dispatch(editor.state.update({ effects: changeEditing({ syntaxHighlight: false, tabSpaces: false, tabWidth: 4 }) }))
  assert.equal(editor.state.tabSize, 4)
  assert.ok(undo(editor))
  assert.equal(editor.state.doc.toString(), 'abc')
  assert.ok(insertIndent(editor))
  assert.equal(editor.state.doc.toString(), '\tabc')
  assert.ok(toggleLineComment(editor))
  assert.ok(editor.state.doc.toString().includes('%'))
  const multiline = pane('a\nb')
  multiline.dispatch(multiline.state.update({ selection: { anchor: 0, head: 3 },
    effects: changeEditing({ syntaxHighlight: true, tabSpaces: true, tabWidth: 4 }) }))
  assert.ok(insertIndent(multiline))
  assert.equal(multiline.state.doc.toString(), '    a\n    b')
  assert.ok(undo(multiline))
  assert.equal(multiline.state.doc.toString(), 'a\nb')
})

test('preamble switch is a single independent undoable change, including a blank template', async () => {
  const { replacePreamble } = await import('../src/texEditor.ts')
  const p = pane('custom')
  p.dispatch(p.state.update({changes:{from:6,insert:'!'},userEvent:'input.type'}))
  p.dispatch(replacePreamble(p.state, ''))
  assert.equal(p.state.doc.toString(), '')
  assert.ok(undo(p))
  assert.equal(p.state.doc.toString(), 'custom!')
  assert.ok(undo(p))
  assert.equal(p.state.doc.toString(), 'custom')
  assert.ok(redo(p))
  assert.ok(redo(p))
  assert.equal(p.state.doc.toString(), '')
})

test('pair, skip and delete literal delimiters while respecting TeX control sequences', () => {
  for (const [opening, closing] of ['{}','[]','()']) {
    const entry = pane('')
    entry.dispatch(bracketInput(entry.state, opening))
    assert.equal(entry.state.doc.toString(), opening + closing)
    assert.equal(entry.state.selection.main.head, 1)
    assert.equal(removePair(entry), true)
    assert.equal(entry.state.doc.length, 0)
    const existing = pane(opening + closing)
    existing.dispatch(existing.state.update({ selection: { anchor: 1 } }))
    existing.dispatch(bracketInput(existing.state, closing))
    assert.equal(existing.state.doc.toString(), opening + closing)
    assert.equal(existing.state.selection.main.head, 2)
    const escaped = pane('\\' + closing)
    escaped.dispatch(escaped.state.update({ selection: { anchor: 1 } }))
    assert.equal(bracketInput(escaped.state, opening), null)
    assert.equal(bracketInput(escaped.state, closing), null)
    const control = pane('\\' + opening + closing)
    control.dispatch(control.state.update({ selection: { anchor: 2 } }))
    assert.equal(removePair(control), false)
  }
  for (const text of ["'", '"', '$', '\\', '()']) assert.equal(bracketInput(pane('').state, text), null)
})

test('wrap multiple selections, keep orientation and disable pairing without clearing undo', () => {
  const entry = pane('a+b+c')
  entry.dispatch(entry.state.update({ selection: EditorSelection.create([
    EditorSelection.range(1,0), EditorSelection.range(4,5),
  ],1) }))
  entry.dispatch(bracketInput(entry.state, '{'))
  assert.equal(entry.state.doc.toString(), '{a}+b+{c}')
  assert.deepEqual(entry.state.selection.ranges.map(r => [r.anchor,r.head]), [[2,1],[7,8]])
  assert.equal(entry.state.selection.mainIndex, 1)
  entry.dispatch(entry.state.update({ effects:changeEditing({
    syntaxHighlight:true, pairBrackets:false, activeLine:true, tabWidth:2, tabSpaces:true,
  }) }))
  assert.equal(bracketInput(entry.state,'('), null)
  assert.ok(undo(entry))
  assert.equal(entry.state.doc.toString(), 'a+b+c')
})

test('syntax palettes are independent of editor UI and application appearance', () => {
  const settings = { theme: 'system', editorAppearance: 'auto', highlightLight:'github', highlightDark:'one' }
  const colors = (mode, isDark) => editorColors({ ...settings, editorAppearance:mode }, isDark)
  assert.equal(colors('auto', true)['--tex-command'], colors('dark', false)['--tex-command'])
  assert.equal(colors('auto', false)['--tex-command'], colors('light', true)['--tex-command'])
  assert.equal(colors('auto', true)['--input'], undefined)
  for (const {value} of palettes) {
    const prefs = { ...settings, editorAppearance: 'dark', theme:'light', highlightDark: value }
    const dark = editorColors(prefs, false)
    const light = editorColors({...prefs, editorAppearance:'light', highlightLight:value}, true)
    assert.equal(dark['--input'], colors('dark', false)['--input'])
    assert.equal(light['--input'], colors('light', false)['--input'])
    assert.notEqual(light['--tex-command'], dark['--tex-command'])
    assert.equal(dark.colorScheme, 'dark')
    assert.equal(light.colorScheme, 'light')
  }
})

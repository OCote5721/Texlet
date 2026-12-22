import assert from 'node:assert/strict'
import test from 'node:test'
import { undo, redo, toggleLineComment } from '@codemirror/commands'
import { syntaxTree } from '@codemirror/language'
import { texState, changeLanguage } from '../src/texEditor.ts'

function pane(doc, math = false) {
  const target = { state: texState(doc, math) }
  target.dispatch = transaction => { target.state = transaction.state }
  return target
}

test('language changes preserve selection and isolated undo history', () => {
  const body = pane('E=mc^2', true)
  const preamble = pane(String.raw`\usepackage{amsmath}`)
  const other = pane('', true)
  body.dispatch(body.state.update({changes:{from: 0, to: 6, insert: 'x+y'}, selection: {anchor: 2}}))
  body.dispatch(body.state.update({effects: changeLanguage(false)}))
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
    assert.match(tree.toString(), /tag/)
    assert.match(tree.toString(), /comment/)
    assert.ok(toggleLineComment(editor))
    assert.ok(editor.state.doc.line(1).text.startsWith('%'))
    assert.ok(undo(editor))
    assert.equal(editor.state.doc.toString(), doc)
  }
})

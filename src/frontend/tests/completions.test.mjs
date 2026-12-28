import assert from 'node:assert/strict'
import test from 'node:test'
import { CompletionContext } from '@codemirror/autocomplete'
import { undo } from '@codemirror/commands'
import { completionSource, commandCompletion, nextSnippetField, prevSnippetField } from '../src/completions.ts'
import { texState } from '../src/texEditor.ts'

const source = completionSource(() => '')
function complete(doc, { explicit = false, cursor = doc.length, get = source } = {}) {
  const editor = { state: texState(doc, 'inline', commandCompletion(true, () => '')) }
  editor.dispatch = tr => { editor.state = tr.state }
  editor.dispatch(editor.state.update({ selection: { anchor: cursor } }))
  const result = get(new CompletionContext(editor.state, cursor, explicit))
  if (!result) return null
  return {
    labels: result.options.map(item => item.label),
    accept(i = 0) {
      const item = result.options[i]
      item.apply(editor, item, result.from, result.to)
      return editor
    },
    first: result.options[0],
  }
}

test('only complete commands, never comments, line breaks, ordinary text or partial mid-word edits', () => {
  for (const text of ['abc', '\\', '\\f', '\\\\', '\\\\fra', '% \\fra', '\\\\% \\fra', '\\frac{a}', '\\alpha', '\\unknown']) {
    assert.equal(complete(text), null, text)
  }
  assert.equal(complete('\\fraction', { cursor: 4 }), null)
  assert.ok(complete('\\f', { explicit: true }).labels.includes('\\frac'))
  for (const text of ['\\% \\fra', '\\\\\\fra', '% abc\n\\fra', '中文\\fra']) {
    assert.deepEqual(complete(text).labels, ['\\frac', '\\dfrac', '\\tfrac'])
  }
  assert.equal(complete('\\alp').first.detail, 'α')
  assert.equal(complete('\\Gam').first.detail, 'Γ')
  assert.equal(complete('\\fra{a}{b}', { cursor: 4 }).first.apply, undefined)
})

test('a fraction is one undoable edit with two fields and a final exit', () => {
  const v = complete('x+\\fra').accept()
  const caret = () => v.state.selection.main.head
  assert.equal(v.state.doc.toString(), 'x+\\frac{}{}')
  assert.equal(caret(), 8)
  assert.equal(nextSnippetField(v), true)
  assert.equal(caret(), 10)
  assert.equal(prevSnippetField(v), true)
  assert.equal(caret(), 8)
  nextSnippetField(v)
  nextSnippetField(v)
  assert.equal(caret(), 11)
  assert.equal(nextSnippetField(v), false)
  assert.ok(undo(v))
  assert.equal(v.state.doc.toString(), 'x+\\fra')
})

test('environment completion inserts a matching end and respects indentation', () => {
  for (const text of ['  \\begin{pm', '  \\begin{pm}']) {
    const v = complete(text, {cursor: 11}).accept()
    assert.equal(v.state.doc.toString(), '  \\begin{pmatrix}\n    \n  \\end{pmatrix}')
    assert.equal(v.state.selection.main.head, v.state.doc.line(2).to)
    nextSnippetField(v)
    assert.equal(v.state.selection.main.head, v.state.doc.length)
  }
})

test('local names track the current preamble, skip comments and honor optional arguments', () => {
  let preamble = '% \\newcommand{\\myHidden}{}\n\\newcommand*{\\myPair}[3][x]{#1#2#3}\n\\DeclareMathOperator{\\myOp}{op}'
  const get = completionSource(() => preamble)
  const result = complete('\\my', { get })
  assert.deepEqual(result.labels, ['\\myPair', '\\myOp'])
  assert.equal(result.accept().state.doc.toString(), '\\myPair{}{}')
  assert.equal(complete('\\my'), null)
  preamble = '\\providecommand\\myNew[1]{#1}'
  assert.equal(complete('\\my', { get }).accept().state.doc.toString(), '\\myNew{}')
  preamble = ''
  assert.equal(complete('\\my', { get }), null)
})

test('Tab exits a nested root, then resumes the fraction and leaves the expression', () => {
  const v = complete('\\fra').accept()
  const type = text => v.dispatch(v.state.update(v.state.replaceSelection(text), { userEvent:'input.type' }))
  type('\\sq')
  const result = source(new CompletionContext(v.state, v.state.selection.main.head, false))
  const item = result.options[0]
  assert.equal(item.label, '\\sqrt')
  item.apply(v, item, result.from, result.to)
  type('1')
  assert.ok(nextSnippetField(v))
  assert.equal(v.state.selection.main.head, '\\frac{\\sqrt{1}'.length)
  assert.ok(nextSnippetField(v))
  assert.equal(v.state.selection.main.head, '\\frac{\\sqrt{1}}{'.length)
  type('2')
  assert.ok(nextSnippetField(v))
  assert.equal(v.state.doc.toString(), '\\frac{\\sqrt{1}}{2}')
  assert.equal(v.state.selection.main.head, v.state.doc.length)
  assert.equal(nextSnippetField(v), false)
})

test('exit argument navigation when undoing or leaving a command, and prefer complete matches', () => {
  const v = complete('\\fra').accept()
  v.dispatch(v.state.update({selection:{anchor:0}}))
  assert.equal(nextSnippetField(v), false)
  assert.ok(undo(v))
  assert.equal(nextSnippetField(v), false)
  assert.equal(complete('\\sin', {explicit:true}).first.label,'\\sin')
  const labels = complete('\\', {explicit:true}).labels
  assert.equal(new Set(labels).size, labels.length)
})

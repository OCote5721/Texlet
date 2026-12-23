import assert from 'node:assert/strict'
import test from 'node:test'
import { undo } from '@codemirror/commands'
import { texState } from '../src/texEditor.ts'
import { useCompilation } from '../src/useCompilation.ts'
import { detectMode, useFormula } from '../src/useFormula.ts'

const defaults = {
  defaultPreamble: 'header', defaultMode: 'Display', defaultSize: 20, defaultColor: '#000000',
}

test('Auto uses LaTeXiT 2.16.6 raw-body precedence, including comments and escapes', () => {
  const cases = {
    Display: ['', 'x^2', 'a+b', '$x', '$$', '\\[x', '\\begin{A}x\\end{B}', '\\(x\\)'],
    Align: ['a&=b', 'x\\\\y', '\\&', 'x % &', '\\begin{align}a&=b'],
    Text: ['$x$', '$$a\nb$$', 'before $x$ after', '\\[a&=b\\]', '\\begin{align*}a&=b\\\\c&=d\\end{align*}',
      '\\begin{equation}\\begin{pmatrix}a&b\\\\c&d\\end{pmatrix}\\end{equation}', 'x % $y$'],
  }
  for (const [mode, items] of Object.entries(cases)) {
    for (const body of items) assert.equal(detectMode(body), mode, body)
  }
})

test('defaults seed new windows without changing existing drafts', () => {
  const prefs = { ...defaults }
  const first = useFormula(prefs, true)
  Object.assign(prefs, { defaultMode: 'Auto', defaultSize: 22.5, defaultColor: '#123456', defaultPreamble: '' })
  const second = useFormula(prefs, false)
  assert.equal(second.body.value, '')
  assert.equal(second.requested.value, 'Auto')
  second.body.value = '$x$'
  assert.deepEqual(second.draft.value, { body: '$x$', mode: 'Text', size: 22.5, color: '#123456', preamble: '' })
  assert.deepEqual(first.draft.value, { body: 'E=mc^2', mode: 'Display', size: 20, color: '#000000', preamble: 'header' })
  Object.assign(prefs, defaults)
  assert.equal(second.size.value, 22.5)
  assert.equal(second.mode.value, 'Text')
})

test('paste, undo and mode changes never compile, manual requests use the current concrete mode', async () => {
  const editor = useFormula(defaults, false)
  const requests = []
  const state = useCompilation(editor.draft, {
    async Compile(input) {
      requests.push(input)
      return { revision: input.revision, image: 'result' }
    },
  })
  const cm = {
    state: texState(''),
    dispatch(tr) {
      cm.state = tr.state
      editor.body.value = cm.state.doc.toString()
    },
  }
  editor.requested.value = 'Auto'
  cm.dispatch(cm.state.update({ changes: { from: 0, insert: 'a&=b' }, userEvent: 'input.paste' }))
  assert.equal(editor.mode.value, 'Align')
  assert.ok(undo(cm))
  assert.equal(editor.mode.value, 'Display')
  editor.body.value = '$x$'
  assert.equal(requests.length, 0)
  await state.compile()
  assert.equal(requests[0].mode, 'Text')
  editor.requested.value = editor.mode.value
  assert.equal(state.stale.value, false)
  editor.requested.value = 'Inline'
  editor.body.value = 'x'
  assert.equal(state.stale.value, true)
  assert.equal(requests.length, 1)
  await state.compile()
  assert.equal(requests[1].mode, 'Inline')
})

test('PDF recovery opens an independent editable draft without applying preferences or compiling', async () => {
  const original = useFormula(defaults, true)
  original.body.value = 'unsaved'
  const data = { body: 'α+β', preamble: '', mode: 'Inline', color: '#336699', size: 20.5 }
  const recovered = useFormula(defaults, false, data)
  let calls = 0
  const { preview } = useCompilation(recovered.draft, { Compile() { calls++ } })
  assert.deepEqual(recovered.draft.value, data)
  recovered.body.value = 'changed'
  await Promise.resolve()
  assert.equal(calls, 0)
  assert.equal(preview.value, undefined)
  assert.equal(original.body.value, 'unsaved')
  assert.equal(useFormula(defaults, false).preamble.value, 'header')
})

import assert from 'node:assert/strict'
import test from 'node:test'
import { undo } from '@codemirror/commands'
import { zoomPercent, zoomPosition, zoomStep, fitPercent, previewPaper } from '../src/zoom.ts'
import { texState } from '../src/texEditor.ts'
import { useCompilation } from '../src/useCompilation.ts'
import { detectMode, formatPointSize, useFormula, useImports } from '../src/useFormula.ts'

test('point sizes show the decimal step and preserve imported precision', () => {
  assert.equal(formatPointSize(20), '20.0')
  assert.equal(formatPointSize(20.5), '20.5')
  assert.equal(formatPointSize(512), '512.0')
  assert.equal(formatPointSize(12.25), '12.25')
})

const defaults = {
  preambles: [{name: '默认', source: 'header'}], defaultPreambleIndex: 0, defaultMode: 'Display', defaultSize: 20, defaultColor: '#000000',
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

test('Display and Align keep one syntax scope while Auto changes the compilation mode', () => {
  const formula = useFormula({ ...defaults, defaultMode: 'Auto' }, false)
  for (const [body, mode] of [['E=mc^2', 'Display'], ['E&=mc^2', 'Align'], ['E=mc^2\\\\', 'Align'], ['E=mc^2', 'Display']]) {
    formula.body.value = body
    assert.equal(formula.syntax.value, 'block')
    assert.equal(formula.draft.value.mode, mode)
    assert.equal(formula.draft.value.body, body)
  }
  for (const [mode, scope] of [['Display', 'block'], ['Align', 'block'], ['Inline', 'inline'], ['Text', 'text']]) {
    formula.requested.value = mode
    assert.equal(formula.syntax.value, scope)
    assert.equal(formula.draft.value.mode, mode)
  }
})

test('defaults seed new windows without changing existing drafts', () => {
  const prefs = { ...defaults }
  const first = useFormula(prefs, true)
  Object.assign(prefs, { defaultMode: 'Auto', defaultSize: 22.5, defaultColor: '#123456', preambles: [{name: '默认', source: 'header'}, {name: '空', source: ''}], defaultPreambleIndex: 1 })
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

test('import, undo and redo restore the whole editor and its exportable preview without compiling', async () => {
  const formula = useFormula(defaults, false)
  const requests = []
  const output = useCompilation(formula.draft, {
    async Compile(input) {
      requests.push(input)
      return { revision: input.revision, resultID: requests.length, image: input.body }
    },
  })
  let ui = { zoom: 150, height: 0 }
  const history = useImports(formula, output, () => ui, saved => { ui = saved ?? { zoom: 100, height: ui.height } })
  const pdf = { body: 'α+β', preamble: '', mode: 'Inline', color: '#336699', size: 20.5 }
  formula.requested.value = 'Auto'
  formula.body.value = 'a&=b'
  const pending = history.compile()
  assert.equal(history.recover(pdf), false)
  await pending
  assert.equal(requests[0].auto, true)
  assert.equal(requests[0].mode, 'Align')
  formula.body.value = 'unsaved'
  assert.equal(history.recover(pdf), true)
  assert.equal(ui.height, 0)
  assert.deepEqual(formula.draft.value, pdf)
  assert.equal(output.preview.value, undefined)
  assert.equal(history.imported.value, true)
  assert.equal(requests.length, 1)
  assert.equal(history.step(false), true)
  assert.deepEqual(ui, { zoom: 150, height: 0 })
  assert.equal(history.imported.value, false)
  assert.equal(formula.body.value, 'unsaved')
  assert.equal(formula.requested.value, 'Auto')
  assert.equal(formula.preamble.value, 'header')
  assert.equal(output.preview.value.image, 'a&=b')
  assert.equal(output.stale.value, true)
  assert.ok(history.step(true))
  assert.deepEqual(formula.draft.value, pdf)
  assert.equal(requests.length, 1)
  await history.compile()
  assert.equal(requests[1].auto, false)
  assert.deepEqual(requests[1].retain, [1])
  assert.ok(history.step(false))
  assert.equal(output.preview.value.resultID, 1)
  assert.ok(history.step(true))
  assert.equal(output.preview.value.resultID, 2)
  assert.equal(output.stale.value, false)
  assert.ok(history.step(false))
  formula.body.value = 'new'
  assert.equal(history.step(true), false)
  assert.equal(useFormula(defaults, false).preamble.value, 'header')
})

test('import history preserves repeated imports within its window and evicts old entries', () => {
  const formula = useFormula(defaults, true)
  const output = useCompilation(formula.draft, {})
  const history = useImports(formula, output, () => null, () => {})
  for (let i = 1; i <= 6; i++) history.recover({ ...formula.draft.value, body: String(i) })
  for (let i = 5; i >= 2; i--) {
    assert.ok(history.step(false))
    assert.equal(formula.body.value, String(i))
  }
  assert.equal(history.step(false), false)
  assert.ok(history.step(true))
  history.recover({ ...formula.draft.value, body: 'other' })
  assert.equal(history.step(true), false)
  assert.ok(history.step(false))
  assert.equal(formula.body.value, '3')
})

test('vertical zoom is exponential, centred, reversible and bounded', () => {
  assert.deepEqual([-1, 0, .25, .5, .75, 1, 2].map(zoomPercent), [25, 25, 50, 100, 200, 400, 400])
  for (let i = 25; i <= 400; i++) assert.equal(zoomPercent(zoomPosition(i)), i)
  assert.equal(zoomStep(100, 1), 125)
  assert.equal(zoomStep(33, -1), 25)
  assert.equal(zoomStep(399, 1), 400)
  assert.equal(zoomStep(314, 0), 100)
})

test('fit limits oversized equations without enlarging short ones', () => {
  assert.equal(fitPercent(70, 24, 310, 180), 100)
  assert.equal(fitPercent(1200, 24, 310, 180), 25)
  assert.equal(fitPercent(1200, 1800, 310, 180), 10)
  assert.equal(fitPercent(24000, 60, 120, 80), .5)
  assert.equal(fitPercent(1400, 50, 0, 0), 100)
})

test('paper stays unchanged unless the compiled ink needs more contrast', () => {
  assert.deepEqual(previewPaper('#b8b8b8', '#000000'), { color: '#b8b8b8', dark: false })
  assert.deepEqual(previewPaper('#001122'), { color: '#001122', dark: true })
  assert.equal(previewPaper('#f5f5f3', '#ffffff').dark, true)
  assert.equal(previewPaper('#001122', '#112233').color, '#ffffff')
  assert.equal(previewPaper('#001122', '#ffffff').color, '#001122')
})

test('identity travels through editing, imports, undo and redo without triggering compilation', async () => {
  const seed = { formulaID: 'a'.repeat(32), body: 'x', preamble: '%one', mode: 'Auto', size: 20, color: '#336699' }
  const next = { ...seed, body: 'y', formulaID: 'b'.repeat(32) }
  const f = useFormula(defaults, true, seed)
  assert.deepEqual(f.draft.value, { body: 'x', preamble: '%one', mode: 'Display', size: 20, color: '#336699' })
  const calls = []
  const c = useCompilation(f.draft, { async Compile(req) { calls.push(req); return { revision: req.revision, image: 'ok' } } })
  const hist = useImports(f, c, () => null, () => {})
  f.body.value = 'other'
  await hist.compile()
  assert.equal(calls[0].formulaID, seed.formulaID)
  hist.recover(next)
  assert.equal(f.formulaID.value, next.formulaID)
  hist.step(false)
  assert.equal(f.formulaID.value, seed.formulaID)
  hist.step(true)
  assert.equal(calls.length, 1)
  await hist.compile()
  assert.equal(calls[1].formulaID, next.formulaID)
})

test('template matching favours the default and keeps custom drafts independent', async () => {
  const { matchingPreamble, freeName, nameProblem } = await import('../src/preambles.ts')
  const list = [{ name: '默认', source: 'header' }, { name: '空', source: '' }, { name: '副本', source: 'header\n' }]
  const prefs = { ...defaults, preambles: list, defaultPreambleIndex: 2 }
  assert.equal(matchingPreamble(list, 2, '\nheader '), 2)
  assert.equal(matchingPreamble(list, 1, 'header'), 0)
  assert.equal(matchingPreamble(list, 2, 'custom'), -1)
  assert.equal(matchingPreamble(list, 2, ''), 1)
  assert.equal(freeName(list, '副本'), '副本 2')
  assert.ok(nameProblem([...list, {name:'  副本 ' }]))
  assert.ok(nameProblem([{name:' '}]))
  assert.equal(nameProblem(list), '')
  const fresh = useFormula(prefs, false)
  const restored = useFormula(prefs, false, { preamble: '', body:'x', mode:'Text', size:12, color:'#000000', revision:0 })
  list[2].source = 'modified'
  assert.equal(fresh.preamble.value, 'header\n')
  assert.equal(restored.preamble.value, '')
  assert.equal(useFormula(prefs, false).preamble.value, 'modified')
})

test('imported previews track the imported revision and survive edits, failed compilation and undo', async () => {
  const formula = useFormula(defaults, false)
  const released = [], requests = []
  const output = useCompilation(formula.draft, {
    async ReleaseImports(ids) { released.push(...ids) },
    async Compile(input) {
      requests.push(input)
      return requests.length === 1 ? {revision:input.revision, message:'fail'} :
        {revision:input.revision, resultID:1, image:'compiled'}
    },
  })
  let zoom = 100
  const history = useImports(formula, output, () => zoom, value => { zoom = value ?? 100 })
  const source = id => ({ ...formula.draft.value, body:'x^' + -id, preview: {
    image:'original', originalFormat:'png', resultID:id, revision:0,
  } })
  history.recover(source(-1))
  assert.equal(output.stale.value,false)
  zoom = 225
  formula.body.value = 'edited'
  assert.equal(output.stale.value,true)
  history.recover(source(-2))
  assert.equal(output.stale.value,false)
  assert.equal(output.preview.value.resultID,-2)
  history.step(false)
  assert.equal(zoom,225)
  assert.equal(output.stale.value,true)
  assert.equal(output.preview.value.body,'x^1')
  assert.equal(formula.body.value,'edited')
  assert.equal(requests.length,0)
  await history.compile()
  assert.equal(output.preview.value.originalFormat,'png')
  assert.equal(output.failure.value.message,'fail')
  assert.deepEqual(released,[])
  history.step(true)
  assert.equal(output.preview.value.resultID,-2)
  await history.compile()
  assert.deepEqual(requests[1].retain,[])
  assert.equal(output.preview.value.originalFormat,undefined)
  assert.deepEqual(released,[-2])
  history.step(false)
  assert.equal(output.preview.value.resultID,-1)
  history.step(true)
  assert.equal(output.preview.value.image,'compiled')
})

test('original previews are released on eviction, discarded redo and rejected imports', async () => {
  const formula = useFormula(defaults, false)
  const released = []
  const output = useCompilation(formula.draft, {async ReleaseImports(ids) { released.push(...ids) }})
  const history = useImports(formula, output, () => null, () => {})
  const source = id => ({ ...formula.draft.value, preview:{ resultID:id, originalFormat:'pdf', image:'x' } })
  for (let i=1;i<=6;i++) history.recover(source(-i))
  assert.deepEqual(released,[-1])
  history.step(false)
  formula.body.value = 'branch'
  assert.deepEqual(released,[-1,-6])
  output.busy.value=true
  assert.equal(history.recover(source(-7)),false)
  assert.deepEqual(released,[-1,-6,-7])
  assert.equal(output.preview.value.resultID,-5)
})

test('MathML keeps the imported size and presentation through edits and undo', () => {
  const formula = useFormula(defaults, false)
  const output = useCompilation(formula.draft, {})
  const history = useImports(formula, output, () => ({}), () => {})
  const mathML = '<math xmlns="http://www.w3.org/1998/Math/MathML"><mi>x</mi></math>'
  history.recover({ ...formula.draft.value, size: 25, preview: { resultID: -1, originalFormat: 'mathml', mathML, image: '' } })
  formula.size.value = 32
  assert.equal(output.stale.value, true)
  history.recover({ ...formula.draft.value, preview: { resultID: -2, originalFormat: 'svg', image: 'vector' } })
  history.step(false)
  assert.equal(output.preview.value.mathML, mathML)
  assert.equal(output.preview.value.mathSize, 25)
  assert.equal(output.stale.value, true)
  history.step(true)
  assert.equal(output.preview.value.image, 'vector')
})

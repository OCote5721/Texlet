import assert from 'node:assert/strict'
import test from 'node:test'
import { shallowRef } from 'vue'
import { useCompilation } from '../src/useCompilation.ts'

function editor() {
  const draft = shallowRef({ preamble: 'header', body: 'x^2', size: 20, mode: 'Display', color: '#000000' })
  const requests = []
  let finish
  const state = useCompilation(draft, {
    Compile(request) {
      requests.push(request)
      return new Promise(resolve => { finish = result => resolve({ revision: request.revision, ...result }) })
    },
    async CancelCompile() { finish({ cancelled: true }) },
  })
  return { ...state, requests, finish: r => finish(r), edit: change => { draft.value = { ...draft.value, ...change } } }
}

test('explicit submit captures a snapshot and stale previews survive errors', async () => {
  const e = editor()
  e.edit({ body: 'x^3' })
  assert.equal(e.requests.length, 0)
  const work = e.compile()
  e.edit({ color: '#ff0000', body: 'x^4' })
  await e.compile()
  assert.equal(e.requests.length, 1)
  assert.equal(e.requests[0].body, 'x^3')
  assert.equal(e.requests[0].color, '#000000')
  e.finish({ image: 'first' })
  await work
  assert.equal(e.preview.value.color, '#000000')
  assert.ok(e.stale.value)
  const bad = e.compile()
  e.finish({ message: 'error', line: 1, section: '正文' })
  await bad
  assert.equal(e.preview.value.image, 'first')
  assert.equal(e.preview.value.body, 'x^3')
  assert.equal(e.failure.value.line, 1)
  e.edit({ preamble: 'fixed' })
  assert.equal(e.failure.value, undefined)
  const retry = e.compile()
  e.finish({ image: 'second' })
  await retry
  assert.equal(e.preview.value.image, 'second')
  assert.equal(e.stale.value, false)
})

test('cancellation and late diagnostics stay local to their window and revision', async () => {
  const a = editor(), b = editor()
  const one = a.compile(), two = b.compile()
  await a.cancel()
  await one
  assert.equal(a.busy.value, false)
  assert.equal(a.failure.value, undefined)
  assert.ok(b.busy.value)
  b.edit({ mode: 'Text' })
  b.finish({ message: 'old error', line: 8 })
  await two
  assert.equal(b.failure.value, undefined)
  const other = a.compile()
  a.finish({ image: 'wrong revision', revision: 123 })
  await other
  assert.equal(a.preview.value, undefined)
})

import { mathMarkup } from '../src/mathml.ts'
test('MathML conversion uses presentation markup only and fails on unknown macros', async () => {
  for (const [mode, body, tag] of [['Display','\\frac{1}{2}','mfrac'],['Align','x&=y\\\\a&=b','mtable'],
    ['Inline','x^2','msup'],['Text','\\[\\sqrt{x}\\]','msqrt'],['Text','hello $x$','mtext']]) {
    const markup = await mathMarkup(body + (mode==='Display' ? ' % private' : ''),mode)
    assert.match(markup,new RegExp('<'+tag+'[ >]'))
    assert.equal(markup.includes('display="block"'),mode!=='Inline')
    assert.doesNotMatch(markup,/annotation|private|<span/)
  }
  await assert.rejects(mathMarkup('\\myCustomMacro{x}','Display'),/MathML/)
  await assert.rejects(mathMarkup('\\href{https://example.org}{x}','Display'),/MathML/)
})

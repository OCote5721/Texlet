import test from 'node:test'
import assert from 'node:assert/strict'
import { syntaxTree, highlightingFor } from '@codemirror/language'
import { highlightTree, tags } from '@lezer/highlight'
import { texState, changeLanguage, changeEditing } from '../src/texEditor.ts'
import { texHighlight, tokenColors } from '../src/texLanguage.ts'
import { editorColors, palettes } from '../src/editorColors.ts'

const dark = editorColors({ editorAppearance: 'dark', highlightDark: 'one' }, false)
const classes = new Map(texHighlight.specs.map(({ tag, color }) => [texHighlight.style([tag]), color.slice(4, -1)]))

// Render each character through the real Lezer highlighter, independently of the WebView.
function painted(state) {
  const data = []
  highlightTree(syntaxTree(state), texHighlight, (from, to, cls) => {
    const key = classes.get(cls)
    assert.ok(key && dark[key], cls)
    for (let i = from; i < to; i++) data[i] = dark[key]
  })
  return data
}
function check(mode, runs) {
  const code = runs.map(([text]) => text).join('')
  const expected = runs.flatMap(([text, hex]) => Array(text.length).fill('#' + hex))
  const paintedCode = painted(texState(code, mode))
  for (let i = 0; i < code.length; i++) {
    if (!/\s/.test(code[i])) assert.equal(paintedCode[i], expected[i], code + ' at ' + i)
  }
}

test('One Dark Pro matches math names, symbols, prefixes and comments', () => {
  check('inline', [
    ['\\', 'd19a66'], ['frac', '61afef'], ['{', 'e5c07b'], ['\\', 'd19a66'], ['alpha', '98c379'],
    ['+x_', 'e5c07b'], ['1', 'd19a66'], ['}{', 'e5c07b'], ['\\', 'd19a66'], ['sqrt','61afef'],
    ['{','e5c07b'], ['2','d19a66'], ['}} ', 'e5c07b'], ['% note', '7f848e'],
  ])
  check('inline', [
    ['\\sin','d19a66'], ['(x)+','e5c07b'], ['\\','d19a66'], ['sum','98c379'],
    ['_{i=', 'e5c07b'], ['1', 'd19a66'], ['}^n','e5c07b'], ['\\','d19a66'], ['foo','61afef'],
    [' + ', 'e5c07b'], ['3.14', 'd19a66'], ['\\%', '56b6c2'], [' % 注释', '7f848e'],
  ])
})

test('text, preambles and literal text use distinct roles', () => {
  check('text', [
    ['\\documentclass','c678dd'], ['[','abb2bf'], ['10pt','e06c75'], [']{','abb2bf'],
    ['article','e5c07b'], ['}\n','abb2bf'], ['\\usepackage','c678dd'], ['{','abb2bf'],
    ['amsmath','e5c07b'], ['}\n','abb2bf'], ['\\newcommand','c678dd'], ['{','abb2bf'],
    ['\\RR','56b6c2'], ['}[1]{','abb2bf'], ['\\mathbb','56b6c2'], ['{','abb2bf'],
    ['R','e06c75'], ['} #1}\n','abb2bf'], ['\\verb','56b6c2'], ['|$%|','abb2bf'],
    [' % note', '7f848e'],
  ])
  check('text', [
    ['\\begin','56b6c2'], ['{','abb2bf'], ['verbatim','e06c75'], ['}\n$\\alpha%$\n','abb2bf'],
    ['\\end','56b6c2'], ['{','abb2bf'], ['verbatim','e06c75'], ['} ','abb2bf'], ['$x$', 'e5c07b'],
  ])
})

test('nested matrices and block math return to the enclosing context', () => {
  check('text', [
    ['正文 ', 'abb2bf'], ['$x+', 'e5c07b'], ['\\begin','56b6c2'], ['{','e5c07b'],
    ['pmatrix','e06c75'], ['}','e5c07b'], ['a','61afef'], ['&','c678dd'], ['b','61afef'],
    ['\\\\\n','c678dd'], ['c','61afef'], ['&','c678dd'], ['d','61afef'],
    ['\\end','56b6c2'], ['{','e5c07b'], ['pmatrix','e06c75'], ['}+z$', 'e5c07b'],
    [' 文本 ', 'abb2bf'], ['\\[ x+y \\]', '61afef'], [' end', 'abb2bf'],
  ])
  check('block', [['a ', '61afef'], ['&','c678dd'], ['=x^','61afef'], ['2','d19a66'], ['\\\\','c678dd']])
})

test('switching display context or highlighting preserves input and selection', () => {
  let state = texState('x_1','inline')
  state = state.update({selection:{anchor:1}}).state
  assert.equal(painted(state)[0], '#e5c07b')
  state = state.update({effects:changeLanguage('block')}).state
  assert.equal(painted(state)[0], '#61afef')
  assert.ok(highlightingFor(state, [tags.content]))
  state = state.update({effects:changeEditing({syntaxHighlight:false,tabWidth:2,tabSpaces:true})}).state
  assert.equal(highlightingFor(state, [tags.content]), null)
  assert.equal(state.selection.main.head, 1)
  assert.equal(state.doc.toString(), 'x_1')
})

test('every light and dark palette supplies all token colors independently of editor UI', () => {
  for (const {value} of palettes) for (const appearance of ['light','dark']) {
    const colors = editorColors({ editorAppearance:appearance, highlightLight:value, highlightDark:value }, false)
    for (const name of Object.values(tokenColors)) assert.ok(colors['--tex-' + name], value + ' ' + name)
    assert.notEqual(colors['--tex-function'], colors['--tex-symbol'])
    assert.equal(colors['--input'], appearance === 'light' ? '#fff' : '#181817')
  }
})

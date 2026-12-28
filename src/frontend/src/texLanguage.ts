import { HighlightStyle, StreamLanguage, syntaxHighlighting, type StreamParser } from '@codemirror/language'
import { tags } from '@lezer/highlight'
import { environments, operators, symbols } from './texCommands.ts'

// Keep grammar roles independent of the palette. In math mode a control word
// usually has two pieces: the backslash and the name (e.g. \alpha or \frac).
export const tokenColors = {
  keyword: 'command', tagName: 'function', atom: 'symbol', escape: 'slash',
  operator: 'operator', macroName: 'macro', number: 'number', comment: 'comment',
  bracket: 'bracket', variableName: 'variable', content: 'block', string: 'plain',
  typeName: 'package', attributeName: 'parameter',
} as const
type Token = keyof typeof tokenColors
export const texHighlight = HighlightStyle.define((Object.keys(tokenColors) as Token[]).map(name => ({
  tag: tags[name], color: 'var(--tex-' + tokenColors[name] + ')',
  ...(name === 'comment' ? { fontStyle: 'italic' } : {}),
})))
export const texColors = syntaxHighlighting(texHighlight)

export type SyntaxMode = 'text' | 'inline' | 'block'
type Scope = { mode: SyntaxMode; end?: string; parent?: Scope }
type State = {
  scope: Scope
  definitionAt?: number
  definitionDepth: number
  verbEnd?: number
  word?: Token
  argument?: Token | 'begin' | 'end'
  group?: { until: string; token: Token; enter?: string }
}
const mathEnvironments = new Set([...environments, 'displaymath', 'math', 'array', 'alignat', 'alignat*', 'flalign', 'flalign*'])
const functions = new Set([...operators, 'text'])
const definitions = new Set(['newcommand', 'renewcommand', 'providecommand'])
const directives = new Set([...definitions, 'documentclass', 'usepackage', 'RequirePackage',
  'newenvironment', 'renewenvironment', 'label', 'ref', 'eqref', 'cite', 'item'])
// LaTeX Workshop treats these aliases as ordinary math commands.
const aliases = new Set('iint iiint dots ne notin land lor to implies iff lvert rvert vert Vert lVert rVert'.split(' '))
const argumentsByName = new Map<string, Token>([
  ['usepackage', 'typeName'], ['RequirePackage', 'typeName'], ['documentclass', 'typeName'],
  ['ref', 'number'], ['eqref', 'number'], ['cite', 'number'], ['label', 'attributeName'],
  ['textbf', 'number'], ['textit', 'keyword'], ['emph', 'keyword'],
  ['section', 'tagName'], ['subsection', 'tagName'], ['chapter', 'tagName'],
])

function base(mode: SyntaxMode, bracket = false): Token {
  if (mode === 'text') return 'string'
  if (mode === 'block') return 'content'
  return bracket ? 'bracket' : 'variableName'
}

// Scopes are immutable so CodeMirror can reuse earlier line states on edits.
const token: StreamParser<State>['token'] = (stream, state): Token => {
  if (stream.sol()) state.definitionAt = undefined
  if (state.verbEnd !== undefined) {
    stream.pos = state.verbEnd
    state.verbEnd = undefined
    return 'string'
  }
  if (state.word) {
    const word = state.word
    state.word = undefined
    stream.eatWhile(/[A-Za-z@]/)
    return word
  }
  const ch = stream.next()!
  const { scope } = state
  const math = scope.mode !== 'text'
  if (scope.end === 'verbatim' && !state.argument && !state.group && !stream.string.startsWith('\\end{verbatim}', stream.start)) {
    if (!stream.skipTo('\\')) stream.skipToEnd()
    return 'string'
  }
  if (ch === '%') {
    stream.skipToEnd()
    return 'comment'
  }

  if (state.group) {
    const { until, token, enter } = state.group
    if (ch === until) {
      state.group = undefined
      if (enter) {
        const mode = mathEnvironments.has(enter) ? (enter === 'math' ? 'inline' : 'block') : 'text'
        state.scope = { mode, end: enter, parent: scope }
      }
      return base(scope.mode, true)
    }
    if (!'\\{[$}'.includes(ch)) {
      stream.eatWhile(c => c !== until && !'\\{}[$%'.includes(c))
      return token
    }
    state.group = undefined
  }
  if (state.argument) {
    const arg = state.argument
    if (/\s/.test(ch)) return base(scope.mode)
    if (ch === '[') {
      state.group = { until: ']', token: 'attributeName' }
      return base(scope.mode, true)
    }
    state.argument = undefined
    if (ch === '{') {
      if (arg === 'begin' || arg === 'end') {
        const match = stream.match(/^[A-Za-z]+\*?(?=\})/, false)
        if (Array.isArray(match)) {
          const name = match[0]
          const closing = arg === 'end' && name === scope.end
          if (closing && scope.parent) state.scope = scope.parent
          const scoped = mathEnvironments.has(name) || name === 'document' || name === 'verbatim'
          state.group = { until: '}', token: closing && name === 'document' ? 'string' : 'attributeName',
            enter: arg === 'begin' && scoped ? name : undefined }
        }
      } else {
        state.group = { until: '}', token: arg }
      }
      return base(state.scope.mode, true)
    }
  }

  // After a macro declaration's name and optional arity, recognize
  // literal arguments of commands inside the replacement body.
  if (ch === '{' && (state.definitionDepth || state.definitionAt === stream.start)) state.definitionDepth++
  if (ch === '}' && state.definitionDepth) state.definitionDepth--
  if (ch === '$') {
    const delimiter = stream.eat('$') ? '$$' : '$'
    if (!math) state.scope = { mode: delimiter === '$' ? 'inline' : 'block', end: delimiter, parent: scope }
    else if (scope.end === delimiter && scope.parent) state.scope = scope.parent
    return base(math ? scope.mode : state.scope.mode)
  }
  if (ch === '\\') {
    const word = stream.match(/^[A-Za-z@]+/)
    if (!Array.isArray(word)) {
      const next = stream.next()
      if (!next) return math ? 'escape' : 'macroName'
      if (next === '\\') return 'keyword'
      if (!math && (next === '(' || next === '[')) {
        state.scope = { mode: 'block', end: next === '(' ? ')' : ']', parent: scope }
        return 'content'
      }
      if (next === scope.end && scope.parent) {
        state.scope = scope.parent
        return 'content'
      }
      return math && '{}'.includes(next) ? base(scope.mode, true) : 'macroName'
    }
    const name = word[0]
    if (name === 'begin' || name === 'end') {
      state.argument = name
      return 'macroName'
    }
    if (!math) {
      if (name === 'verb' && stream.peek()) {
        stream.eat('*')
        const delimiter = stream.peek()
        if (delimiter) {
          const end = stream.string.indexOf(delimiter, stream.pos + 1)
          state.verbEnd = end === -1 ? stream.string.length : end + 1
        }
        return 'macroName'
      }
      if (definitions.has(name)) {
        const header = stream.match(/^\*?\s*(?:\{\s*\\[A-Za-z@]+\s*\}|\\[A-Za-z@]+)\s*(?:\[[^\]]*\]\s*){0,2}(?=\{)/, false)
        if (Array.isArray(header)) state.definitionAt = stream.pos + header[0].length
      }
      state.argument = argumentsByName.get(name)
      if (state.definitionDepth && stream.match(/^\{[A-Za-z]+\}/, false)) state.argument = 'attributeName'
      return directives.has(name) ? 'keyword' : 'macroName'
    }
    if (/^(?:left|right|middle|[bB]igg?[lrm]?)$/.test(name) && stream.match(/^(?:[()[\]|.<>]|\\(?:[{}|]|[lr]?(?:angle|vert|Vert|floor|ceil)))/)) {
      return base(scope.mode, true)
    }
    if (functions.has(name) && !/[\d_]/.test(stream.peek() ?? '')) return 'operator'
    state.word = symbols.has(name) && !aliases.has(name) ? 'atom' : 'tagName'
    stream.backUp(name.length)
    return 'escape'
  }
  if (ch === '&' && scope.mode === 'block') return 'keyword'
  if (math && (/\d/.test(ch) || (ch === '.' && /\d/.test(stream.peek() ?? '')))) {
    stream.eatWhile(/\d/)
    if (ch !== '.') stream.match(/^\.\d+/)
    return 'number'
  }
  if ('{}[]()'.includes(ch)) return base(scope.mode, true)
  stream.eatWhile(math ? /[^\\%$&.0-9()[\]{}]/ : /[^\\%$()[\]{}]/)
  return base(scope.mode)
}

function language(mode: SyntaxMode) {
  return StreamLanguage.define<State>({
    name: 'texlet-' + mode, startState: () => ({ scope: { mode }, definitionDepth: 0 }), token,
    languageData: { commentTokens: { line: '%' } },
  })
}
const languages = { text: language('text'), inline: language('inline'), block: language('block') }
export const parser = (mode: SyntaxMode) => languages[mode]

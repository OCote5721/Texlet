import { environments, operators, symbols } from './texCommands.ts'
import {
  acceptCompletion, autocompletion, pickedCompletion, startCompletion,
  type Completion, type CompletionContext, type CompletionResult,
} from '@codemirror/autocomplete'
import { Prec, StateEffect, StateField, Transaction, type StateCommand } from '@codemirror/state'
import { indentUnit } from '@codemirror/language'
import { Decoration, EditorView, keymap, WidgetType } from '@codemirror/view'

// CodeMirror's standard snippet replaces its parent on nested completion.
// Keep a stack of argument ranges so leaving a child resumes the outer field.
type Field = { from: number; to: number }
type Frame = { fields: Field[]; active: number }
const pushFields = StateEffect.define<number[]>()
const moveFields = StateEffect.define<number>()
const stops = StateField.define<Frame[]>({
  create: () => [],
  update(stack, tr) {
    if (tr.isUserEvent('undo') || tr.isUserEvent('redo') || tr.newSelection.ranges.length > 1) return []
    if (tr.docChanged) {
      stack = stack.map(({ fields, active }) => ({ active, fields: fields.map(({ from, to }) => ({
        from: tr.changes.mapPos(from, -1), to: tr.changes.mapPos(to, 1),
      })) }))
    }
    for (const effect of tr.effects) {
      if (effect.is(pushFields)) {
        stack = [...stack, { fields: effect.value.map(pos => ({ from: pos, to: pos })), active: 0 }]
      } else if (effect.is(moveFields)) {
        if (effect.value < 0) return []
        const last = stack.at(-1)!
        stack = stack.slice(0, -1)
        if (effect.value < last.fields.length - 1) stack.push({ ...last, active: effect.value })
      }
    }
    const selection = tr.newSelection.main
    for (let i = 0; i < stack.length; i++) {
      const { fields, active } = stack[i]
      if (selection.from < fields[active].from || selection.to > fields[active].to) return stack.slice(0, i)
    }
    return stack
  },
  provide: field => EditorView.decorations.from(field, stack => {
    const current = stack.at(-1)
    if (!current) return Decoration.none
    return Decoration.set(current.fields.slice(0, -1).filter(f => f.from === f.to)
      .map(f => emptyArgument.range(f.from)))
  }),
})
const emptyArgument = Decoration.widget({ widget: new class extends WidgetType {
  toDOM() {
    const span = document.createElement('span')
    span.className = 'cm-snippetFieldPosition'
    return span
  }
} })

function jump(direction: number): StateCommand {
  return ({ state, dispatch }) => {
    const frame = state.field(stops, false)?.at(-1)
    if (!frame || frame.active + direction < 0) return false
    const index = frame.active + direction
    const { from, to } = frame.fields[index]
    dispatch(state.update({ selection: { anchor: from, head: to }, effects: moveFields.of(index), scrollIntoView: true }))
    return true
  }
}
export const nextSnippetField = jump(1)
export const prevSnippetField = jump(-1)

function snippet(template: string, completion: Completion): Completion {
  return { ...completion, apply(view, picked, from, to) {
    const { state } = view
    const prefix = /^\s*/.exec(state.doc.lineAt(from).text)![0]
    const lines = template.replace(/\n(\t?)/g, (_, tab) => '\n' + prefix + (tab ? state.facet(indentUnit) : ''))
    const fields: number[] = []
    let insert = ''
    for (const part of lines.split('|')) {
      if (insert) fields.push(from + insert.length)
      insert += part
    }
    view.dispatch(state.update({
      changes: { from, to, insert }, selection: { anchor: fields[0] }, scrollIntoView: true,
      effects: pushFields.of(fields), annotations: [pickedCompletion.of(picked), Transaction.userEvent.of('input.complete')],
    }))
  } }
}

function command(name: string, count = 0, detail?: string): Completion {
  const label = '\\' + name
  if (!count) return { label, detail }
  return snippet(label + '{|}'.repeat(count) + '|', { label, displayLabel: label + '{}'.repeat(count), detail })
}

const commands: Completion[] = []
function add(names: string, count = 0) {
  for (const name of names.split(' ')) commands.push(command(name, count))
}
add('frac dfrac tfrac cfrac binom dbinom tbinom overset underset stackrel textcolor colorbox newcommand renewcommand providecommand DeclareMathOperator', 2)
add('sqrt text mathrm mathbf mathit mathsf mathtt mathcal mathbb mathfrak boldsymbol operatorname mathop mathbin mathrel mathord', 1)
add('hat widehat bar overline underline vec overrightarrow overleftarrow tilde widetilde dot ddot dddot acute grave breve check overbrace underbrace boxed phantom vphantom hphantom substack', 1)
add('usepackage documentclass color label ref eqref tag hspace vspace', 1)
for (const name of operators) commands.push(command(name))
add('Pr mod bmod')
add('pmod pod textrm textbf textit textsf texttt mbox', 1)
add('xrightarrow xleftarrow overleftrightarrow mathnormal ensuremath', 1)
add('genfrac', 6)
add('dotsc dotsb dotsm dotsi dotso idotsint injlim projlim varinjlim varprojlim varliminf varlimsup thickspace thinspace negthinspace')
add('left right middle big Big bigg Bigg bigl bigr Bigl Bigr limits nolimits displaystyle textstyle scriptstyle scriptscriptstyle quad qquad hfill nonumber notag')
for (const [name, glyph] of symbols) commands.push(command(name, 0, glyph))

const pairs = environments.map(name => {
  const label = '\\begin{' + name + '}'
  return snippet(label + '\n\t|\n\\end{' + name + '}|', { label, detail: '… \\end' })
})

// Scan control sequences without treating escaped percent signs or \\ as commands.
function code(line: string) {
  for (let i = 0; i < line.length; i++) {
    if (line[i] === '\\') i++
    else if (line[i] === '%') return line.slice(0, i)
  }
  return line
}

export function localCommands(source: string) {
  const names = new Map<string, Completion>()
  for (const line of source.split('\n')) {
    const pattern = /\\(?:newcommand|renewcommand|providecommand|DeclareMathOperator)\*?\s*(?:\{\s*\\([a-zA-Z]+)\s*\}|\\([a-zA-Z]+))\s*(?:\[(\d)\]\s*(\[)?)?/g
    for (const match of code(line).replace(/\\\\/g, '  ').matchAll(pattern)) {
      const name = match[1] ?? match[2]
      const count = Math.max(0, Number(match[3] ?? 0) - (match[4] ? 1 : 0))
      names.set('\\' + name, command(name, count, '导言区'))
    }
  }
  return names
}

// Each editor reads its own preamble lazily, including unsaved template changes.
export function completionSource(preamble: () => string) {
  let previous = ''
  let local = new Map<string, Completion>()
  function complete(ctx: CompletionContext, explicit = ctx.explicit): CompletionResult | null {
    const { state, pos } = ctx
    if (!state.selection.main.empty || state.selection.ranges.length !== 1) return null
    const line = state.doc.lineAt(pos)
    const before = line.text.slice(0, pos - line.from)
    const match = /\\([A-Za-z]*|begin\{[A-Za-z*]*)$/.exec(before)
    if (!match || (!explicit && match[1].length < 2) || code(before).length !== before.length) return null
    let start = match.index
    while (start > 0 && before[start - 1] === '\\') start--
    if ((match.index - start) % 2) return null
    const after = line.text.slice(pos - line.from)
    if (/^[A-Za-z]/.test(after)) return null
    const prefix = match[0]
    const source = preamble()
    if (source !== previous) {
      previous = source
      local = localCommands(source)
    }
    let options = [...local.values(), ...commands.filter(c => !local.has(c.label)), ...pairs]
      .filter(c => c.label.startsWith(prefix) || (prefix === '\\fra' || prefix === '\\frac') && /^\\[dt]frac$/.test(c.label))
    const env = prefix.startsWith('\\begin{')
    // Keep familiar dictionary order on ties, but rank an exact match first.
    options.sort((a, b) => Number(b.label === prefix) - Number(a.label === prefix))
    // Leave existing arguments and optional arguments intact.
    if (!env && /^[{\[]/.test(after)) {
      options = options.filter(c => !c.label.startsWith('\\begin{')).map(({ label, detail }) => ({ label, detail }))
    }
    if (!options.length || (!explicit && options.some(c => c.label === prefix && !c.apply))) return null
    return {
      from: line.from + match.index, to: pos + (env && after.startsWith('}') ? 1 : 0),
      options, filter: false,
      update: (_result, _from, _to, next) => complete(next, explicit),
    }
  }
  return complete
}

export function commandCompletion(automatic: boolean, preamble: () => string) {
  return [
    stops,
    // The standard macOS Option-I binding can enter a dead key in WKWebView.
    Prec.highest(keymap.of([
      { key: 'Mod-j', run: startCompletion },
      { key: 'Tab', run: acceptCompletion },
    ])),
    autocompletion({
      override: [completionSource(preamble)], activateOnTyping: automatic,
      activateOnTypingDelay: 110, interactionDelay: 0, icons: false,
    }),
    Prec.highest(keymap.of([
      { key: 'Tab', run: nextSnippetField, shift: prevSnippetField },
      { key: 'Escape', run: view => {
        if (!view.state.field(stops).length) return false
        view.dispatch({ effects: moveFields.of(-1) })
        return true
      } },
    ])),
  ]
}

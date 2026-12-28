import { deleteBracketPair, insertBracket } from '@codemirror/autocomplete'
import { Compartment, Facet, EditorSelection, EditorState, type Extension, type StateCommand } from '@codemirror/state'
import { EditorView, drawSelection, highlightActiveLine, keymap, lineNumbers } from '@codemirror/view'
import { defaultKeymap, history, historyKeymap, isolateHistory, indentMore, indentLess, insertTab } from '@codemirror/commands'
import { bracketMatching, HighlightStyle, StreamLanguage, syntaxHighlighting, indentUnit } from '@codemirror/language'
import { stex, stexMath } from '@codemirror/legacy-modes/mode/stex'
import type { Settings } from './bridge'
import { tags } from '@lezer/highlight'

const texLanguage = StreamLanguage.define(stex)
const mathLanguage = StreamLanguage.define(stexMath)
const texColors = syntaxHighlighting(HighlightStyle.define([
  { tag: [tags.tagName, tags.keyword], color: 'var(--tex-command)' },
  { tag: [tags.number, tags.atom], color: 'var(--tex-number)' },
  { tag: tags.comment, color: 'var(--tex-comment)', fontStyle: 'italic' },
  { tag: tags.bracket, color: 'var(--tex-bracket)' },
  { tag: tags.variableName, color: 'var(--tex-variable)' },
]))

type Options = Pick<Settings, 'syntaxHighlight' | 'tabWidth' | 'tabSpaces' | 'pairBrackets' | 'activeLine'>
const editing = new Compartment()

export const insertIndent: StateCommand = target => {
  const { state } = target
  if (state.selection.ranges.some(range => !range.empty)) return indentMore(target)
  const unit = state.facet(indentUnit)
  if (unit === '\t') return insertTab(target)
  target.dispatch(state.update(state.replaceSelection(unit), { userEvent: 'input', scrollIntoView: true }))
  return true
}

// TeX uses \{, \}, \( and \[ as control sequences, not literal bracket pairs.
function escaped(state: EditorState, pos: number) {
  let i = pos
  while (i > 0 && state.sliceDoc(i - 1, i) === '\\') i--
  return (pos - i) % 2 !== 0
}

export function bracketInput(state: EditorState, text: string) {
  if (!state.facet(pairing) || state.readOnly || text.length !== 1 ||
      state.selection.ranges.some(r => escaped(state, r.from))) return null
  if ('([{'.includes(text)) return insertBracket(state, text)
  // A closing delimiter may have come from a snippet or pasted source.
  if (!')]}'.includes(text) ||
      !state.selection.ranges.every(r => r.empty && state.sliceDoc(r.head, r.head + 1) === text)) return null
  return state.update({ selection: EditorSelection.create(
    state.selection.ranges.map(r => EditorSelection.cursor(r.head + 1)), state.selection.mainIndex),
    scrollIntoView: true, userEvent: 'select' })
}

export const removePair: StateCommand = target => {
  const { state } = target
  return state.facet(pairing) && state.selection.ranges.every(r => !escaped(state, r.head - 1))
    && deleteBracketPair(target)
}
const pairing = Facet.define<boolean, boolean>({ combine: values => values.includes(true) })
const bracketEditing = [
  pairing.of(true),
  EditorState.languageData.of(() => [{ closeBrackets: { brackets: ['(', '[', '{'], before: ')]},;:+-*/=^_&' } }]),
  EditorView.inputHandler.of((view, from, to, text) => {
    const { main } = view.state.selection
    if (view.compositionStarted || from !== main.from || to !== main.to) return false
    const transaction = bracketInput(view.state, text)
    if (!transaction) return false
    view.dispatch(transaction)
    return true
  }),
  keymap.of([{ key: 'Backspace', run: removePair }]),
]

function editingOptions(options: Options) {
  return [
    options.syntaxHighlight ? texColors : [],
    options.activeLine ? highlightActiveLine() : [],
    options.pairBrackets ? bracketEditing : [],
    EditorState.tabSize.of(options.tabWidth),
    indentUnit.of(options.tabSpaces ? ' '.repeat(options.tabWidth) : '\t'),
  ]
}

export function changeEditing(options: Options) {
  return editing.reconfigure(editingOptions(options))
}

const language = new Compartment()
const parser = (math: boolean) => math ? mathLanguage : texLanguage

export function changeLanguage(math: boolean) {
  return language.reconfigure(parser(math))
}

export function texState(doc: string, math: boolean, extra: Extension = [],
  options: Options = { syntaxHighlight: true, pairBrackets: true, activeLine: false, tabWidth: 2, tabSpaces: true }) {
  return EditorState.create({
    doc,
    extensions: [
      lineNumbers(), history(), bracketMatching(), drawSelection(),
      EditorState.allowMultipleSelections.of(true),
      EditorView.clickAddsSelectionRange.of(event => event.altKey),
      language.of(parser(math)), editing.of(editingOptions(options)),
      keymap.of([{ key: 'Tab', run: insertIndent, shift: indentLess }]),
      keymap.of([...historyKeymap, ...defaultKeymap]),
      extra,
    ],
  })
}

// One independent edit keeps typing before and after an explicit template switch undoable.
export function replacePreamble(state: EditorState, source: string) {
  return state.update({ changes: { from: 0, to: state.doc.length, insert: source },
    selection: { anchor: 0 }, scrollIntoView: true, annotations: isolateHistory.of('full') })
}

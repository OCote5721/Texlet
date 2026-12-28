import { Compartment, EditorState, type Extension, type StateCommand } from '@codemirror/state'
import { EditorView, keymap, lineNumbers } from '@codemirror/view'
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
  { tag: tags.bracket, color: 'var(--muted)' },
]))

type Options = Pick<Settings, 'syntaxHighlight' | 'tabWidth' | 'tabSpaces'>
const editing = new Compartment()

export const insertIndent: StateCommand = target => {
  const { state } = target
  if (state.selection.ranges.some(range => !range.empty)) return indentMore(target)
  const unit = state.facet(indentUnit)
  if (unit === '\t') return insertTab(target)
  target.dispatch(state.update(state.replaceSelection(unit), { userEvent: 'input', scrollIntoView: true }))
  return true
}

function editingOptions(options: Options) {
  return [
    options.syntaxHighlight ? texColors : [],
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
  options: Options = { syntaxHighlight: true, tabWidth: 2, tabSpaces: true }) {
  return EditorState.create({
    doc,
    extensions: [
      lineNumbers(), history(), bracketMatching(),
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

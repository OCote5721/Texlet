import { Compartment, EditorState, type Extension } from '@codemirror/state'
import { EditorView, keymap, lineNumbers } from '@codemirror/view'
import { defaultKeymap, history, historyKeymap } from '@codemirror/commands'
import { bracketMatching, HighlightStyle, StreamLanguage, syntaxHighlighting } from '@codemirror/language'
import { stex, stexMath } from '@codemirror/legacy-modes/mode/stex'
import { tags } from '@lezer/highlight'

const texLanguage = StreamLanguage.define(stex)
const mathLanguage = StreamLanguage.define(stexMath)
const texColors = syntaxHighlighting(HighlightStyle.define([
  { tag: [tags.tagName, tags.keyword], color: 'var(--tex-command)' },
  { tag: [tags.number, tags.atom], color: 'var(--tex-number)' },
  { tag: tags.comment, color: 'var(--tex-comment)', fontStyle: 'italic' },
  { tag: tags.bracket, color: 'var(--muted)' },
]))

const language = new Compartment()
const parser = (math: boolean) => math ? mathLanguage : texLanguage

export function changeLanguage(math: boolean) {
  return language.reconfigure(parser(math))
}

export function texState(doc: string, math: boolean, extra: Extension = []) {
  return EditorState.create({
    doc,
    extensions: [
      lineNumbers(), history(), bracketMatching(),
      language.of(parser(math)), texColors,
      EditorState.tabSize.of(2),
      keymap.of([...historyKeymap, ...defaultKeymap]),
      extra,
    ],
  })
}

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { closeCompletion } from '@codemirror/autocomplete'
import { Compartment, type EditorState } from '@codemirror/state'
import { undo, undoDepth } from '@codemirror/commands'
import { EditorView } from '@codemirror/view'
import { editorColors } from '../editorColors'
import { commandCompletion } from '../completions'
import type { SyntaxMode } from '../texLanguage'
import type { Settings } from '../bridge'
import { changeEditing, changeLanguage, texState, replacePreamble } from '../texEditor'

const props = defineProps<{ label: string; settings: Settings; autofocus?: boolean; syntax?: SyntaxMode; preamble?: string }>()
const value = defineModel<string>({ required: true })
const host = ref<HTMLElement>()
let view: EditorView | undefined

const systemTheme = matchMedia('(prefers-color-scheme: dark)')
const systemDark = ref(systemTheme.matches)
const colors = computed(() => editorColors(props.settings, systemDark.value))
function systemChanged() { systemDark.value = systemTheme.matches }
systemTheme.addEventListener('change', systemChanged)
onBeforeUnmount(() => systemTheme.removeEventListener('change', systemChanged))

const hints = new Compartment()
const completion = () => commandCompletion(props.settings.autoComplete, () => props.preamble ?? value.value)
function state() {
  return texState(value.value, props.syntax, [
    hints.of(completion()),
    EditorView.contentAttributes.of({
      'aria-label': props.label, 'aria-multiline': 'true', spellcheck: 'false',
      autocapitalize: 'off', autocorrect: 'off', autocomplete: 'off',
    }),
    EditorView.updateListener.of(update => {
      if (update.docChanged) value.value = update.state.doc.toString()
    }),
  ], props.settings)
}
onMounted(() => {
  view = new EditorView({ state: state(), parent: host.value })
  if (props.autofocus) view.focus()
  void document.fonts.ready.then(() => view?.requestMeasure())
})
watch(() => props.settings.autoComplete, enabled => {
  if (!view) return
  if (!enabled) closeCompletion(view)
  view.dispatch({ effects: hints.reconfigure(completion()) })
})
watch(() => props.syntax, () => {
  view?.dispatch({ effects: changeLanguage(props.syntax) })
})
watch([() => props.settings.syntaxHighlight, () => props.settings.pairBrackets, () => props.settings.activeLine,
  () => props.settings.lineWrapping, () => props.settings.tabSpaces, () => props.settings.tabWidth],
  () => view?.dispatch({ effects: changeEditing(props.settings) }))
watch([() => props.settings.editorFont, () => props.settings.editorSize],
  () => view?.requestMeasure(), { flush: 'post' })
watch(value, next => {
  // Only a replacement from outside the editor should reset its history.
  if (view && next !== view.state.doc.toString()) view.setState(state())
})
function locate(line: number) {
  if (!view || line < 1 || line > view.state.doc.lines) return
  const { from, to } = view.state.doc.line(line)
  view.dispatch({ selection: { anchor: from, head: to }, scrollIntoView: true })
  view.focus()
}
function restore(saved?: EditorState, focus = false) {
  if (!view) return
  // The view preferences may have changed while this snapshot was in the undo stack.
  view.setState(saved ? saved.update({
    effects: [hints.reconfigure(completion()), changeEditing(props.settings), changeLanguage(props.syntax)],
  }).state : state())
  if (focus) view.focus()
}
function replaceSource(source: string) {
  if (!view) return
  if (view.state.doc.toString() !== source) {
    view.dispatch(replacePreamble(view.state, source))
  }
  view.focus()
}
defineExpose({
  replaceSource,
  locate, restore, snapshot: () => view?.state, focused: () => view?.hasFocus,
  undo: () => view && undoDepth(view.state) > 0 && undo(view),
})
onBeforeUnmount(() => { view?.destroy(); view = undefined })
</script>

<template>
  <div ref="host" class="text-pane" :style="{
    ...colors,
    '--font-family': settings.editorFont === 'monospace' ? 'ui-monospace, monospace' : settings.editorFont,
    '--font-size': settings.editorSize + 'px',
    '--line-height': Math.ceil(settings.editorSize * 4 / 3) + 'px',
  }" />
</template>

<style scoped>
@font-face {
  font-family: 'JetBrains Mono NL';
  src: url('/fonts/JetBrainsMonoNL-Regular.ttf') format('truetype');
  font-weight: 400;
  font-display: swap;
}
.text-pane {
  min-height: 0; min-width: 0; overflow: hidden;
  color: var(--text); border: 1px solid var(--border); border-radius: 5px; background: var(--input);
}
.text-pane:focus-within { border-color: color-mix(in srgb, var(--text) 18%, var(--border)); }
[data-platform='darwin'] .text-pane { --editor-font: Monaco, Menlo; }
.text-pane :deep(.cm-editor) { height: 100%; outline: none; }
.text-pane :deep(.cm-scroller) {
  font: 400 var(--font-size)/var(--line-height) var(--font-family), var(--editor-font, Consolas), ui-monospace, monospace;
  font-variant-ligatures: none;
  overscroll-behavior: none; overflow: auto;
}
.text-pane :deep(.cm-content) { padding: var(--pane-inset, 2px) 0; caret-color: var(--accent); }
.text-pane :deep(.cm-line) { padding: 0 5px; }
.text-pane :deep(.cm-gutters) {
  color: var(--muted); font-size: calc(var(--font-size) - 1px);
  background: color-mix(in srgb, var(--panel) 52%, var(--input));
  border-right: 1px solid var(--divider);
}
.text-pane :deep(.cm-lineNumbers .cm-gutterElement) { min-width: 28px; padding-inline: 6px; }
.text-pane:focus-within :deep(.cm-gutters) { color: var(--text); }
.text-pane:not(:focus-within) :deep(.cm-activeLine) { background: transparent; }
.text-pane:focus-within :deep(.cm-activeLine) { background: color-mix(in srgb, var(--text) 6%, transparent); }
.text-pane :deep(.cm-editor .cm-cursor) { border-left: 1.5px solid var(--accent); }
.text-pane :deep(.cm-editor.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground),
.text-pane :deep(.cm-editor .cm-selectionBackground) { background: color-mix(in srgb, var(--accent) 30%, transparent); }
.text-pane :deep(.cm-matchingBracket) { background: color-mix(in srgb, var(--accent) 22%, transparent); }
.text-pane :deep(.cm-tooltip.cm-tooltip-autocomplete) {
  z-index: 10; background: var(--panel); color: var(--text); border-radius: 9px;
  border: 1px solid var(--border); padding: 4px; box-shadow: 0 4px 16px #0002;
}
.text-pane :deep(.cm-tooltip-autocomplete > ul) {
  max-height: 146px; min-width: 145px; font: 12px/20px var(--font-family), monospace;
}
.text-pane :deep(.cm-tooltip-autocomplete > ul > li) { padding: 0 7px; border-radius: 5px; }
.text-pane :deep(.cm-tooltip-autocomplete > ul > li[aria-selected]) {
  background: var(--accent); color: var(--accent-fg, white);
}
.text-pane :deep(.cm-completionDetail) { float: right; font: 13px/20px system-ui; margin-left: 1em; }
</style>

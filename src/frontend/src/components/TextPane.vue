<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { EditorState } from '@codemirror/state'
import { undo, undoDepth } from '@codemirror/commands'
import { EditorView } from '@codemirror/view'
import type { Settings } from '../bridge'
import { changeEditing, changeLanguage, texState, replacePreamble } from '../texEditor'

const props = defineProps<{ label: string; settings: Settings; autofocus?: boolean; math?: boolean }>()
const value = defineModel<string>({ required: true })
const host = ref<HTMLElement>()
let view: EditorView | undefined

function state() {
  return texState(value.value, !!props.math, [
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
watch(() => props.math, () => {
  view?.dispatch({ effects: changeLanguage(!!props.math) })
})
watch([() => props.settings.syntaxHighlight, () => props.settings.tabSpaces, () => props.settings.tabWidth],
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
    effects: [changeEditing(props.settings), changeLanguage(!!props.math)],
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
  border: 1px solid var(--border); border-radius: 5px; background: var(--input);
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
.text-pane :deep(.cm-matchingBracket) { background: color-mix(in srgb, var(--accent) 22%, transparent); }
</style>

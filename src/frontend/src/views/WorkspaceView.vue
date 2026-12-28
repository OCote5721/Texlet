<script setup lang="ts">
import { inject, onMounted, onUnmounted, ref, type Ref } from 'vue'
import { Events } from '@wailsio/runtime'
import { useFormula, useImports } from '../useFormula'
import { DesktopService, type CompileRequest, type Settings } from '../bridge'
import { useCompilation } from '../useCompilation'
import FormulaPreview from '../components/FormulaPreview.vue'
import SourceEditor from '../components/SourceEditor.vue'
import ModeSelector from '../components/ModeSelector.vue'
import FormulaControls from '../components/FormulaControls.vue'

const platform = inject<Ref<string>>('platform')!
const props = defineProps<{ settings: Settings; sample: boolean; seed: CompileRequest | null }>()
const formula = useFormula(props.settings, props.sample, props.seed)
const { body, preamble, requested, mode, size, color, draft } = formula
const preview = ref<InstanceType<typeof FormulaPreview>>()
const editor = ref<InstanceType<typeof SourceEditor>>()

const compilation = useCompilation(draft, DesktopService)
const { busy, cancelling, preview: result, stale, failure, cancel } = compilation
const { imported, recover, available, step, compile } = useImports(formula, compilation,
  () => ({ editor: editor.value?.snapshot(), zoom: preview.value?.manualZoom }),
  saved => {
    void editor.value?.restore(saved?.editor)
    preview.value?.restore(saved?.zoom)
  })
function waitForCompile() {
  preview.value?.inform('请等待当前编译完成或先取消编译', true)
}
const offImport = Events.On('workspace:import', e => {
  if (document.activeElement instanceof HTMLInputElement) document.activeElement.blur()
  if (!recover(e.data as CompileRequest)) waitForCompile()
})
onUnmounted(offImport)

function history(e: Event, redo: boolean) {
  if (e.target instanceof HTMLInputElement || !available(redo)) return
  e.preventDefault()
  e.stopPropagation()
  if (!redo && editor.value?.undoEdit()) return
  if (!step(redo)) waitForCompile()
}
function beforeInput(e: InputEvent) {
  if (e.inputType === 'historyUndo' || e.inputType === 'historyRedo') history(e, e.inputType === 'historyRedo')
}

function historyError(message: string) { preview.value?.inform(message, true) }
async function duplicate() {
  try {
    await DesktopService.DuplicateFormula({ ...draft.value, mode: requested.value, revision: 0 })
  } catch (err) { historyError(String(err)) }
}
function command(action: string) {
  switch (action) {
    case 'duplicate': void duplicate(); break
    case 'history': void DesktopService.OpenHistory(); break
    case 'open': case 'paste-pdf': void preview.value?.openPDF(action === 'paste-pdf'); break
    case 'save': case 'copy': void preview.value?.transfer(action); break
    case 'compile': void compile(); break
    case 'preamble': editor.value?.toggle(); break
    case 'zoom-in': preview.value?.adjust(1); break
    case 'zoom-out': preview.value?.adjust(-1); break
    case 'zoom-reset': preview.value?.adjust(0); break
  }
}
defineExpose({ command, historyError })

// Native menu equivalents take precedence on macOS. Also accept the unshifted = key.
function shortcut(e: KeyboardEvent) {
  if (e.defaultPrevented || e.isComposing || e.altKey || e.ctrlKey === e.metaKey) return
  if (e.metaKey !== (platform.value === 'darwin')) return
  if (e.key.toLowerCase() === 'z') return history(e, e.shiftKey)
  if (!e.shiftKey && e.ctrlKey && e.key.toLowerCase() === 'y') return history(e, true)
  let action: string
  if (!e.shiftKey && e.key === 'Enter') action = 'compile'
  else if (!e.shiftKey && e.key.toLowerCase() === 'o') action = 'open'
  else if (platform.value === 'darwin' && e.shiftKey && e.key.toLowerCase() === 'v') action = 'paste-pdf'
  else if (!e.shiftKey && e.key.toLowerCase() === 's') action = 'save'
  else if (platform.value === 'darwin' && e.shiftKey && e.key.toLowerCase() === 'c') action = 'copy'
  else if (e.key === '+' || e.key === '=') action = 'zoom-in'
  else if (!e.shiftKey && e.key === '-') action = 'zoom-out'
  else if (!e.shiftKey && e.key === '0') action = 'zoom-reset'
  else if (e.shiftKey && e.key.toLowerCase() === 'h') action = 'history'
  else if (e.shiftKey && e.key.toLowerCase() === 'd') action = 'duplicate'
  else if (e.shiftKey && e.key.toLowerCase() === 'p') action = 'preamble'
  else return
  e.preventDefault()
  if (action === 'compile') {
    // Commit a pending font size before taking the snapshot. CodeMirror also
    // binds Mod-Enter, so stop the command before it inserts a new line.
    if (e.target instanceof HTMLInputElement && e.target.type === 'number') e.target.blur()
    e.stopPropagation()
  }
  if (!e.repeat || action.startsWith('zoom-')) command(action)
}
onMounted(() => {
  window.addEventListener('keydown', shortcut, true)
  window.addEventListener('beforeinput', beforeInput, true)
})
onUnmounted(() => {
  window.removeEventListener('keydown', shortcut, true)
  window.removeEventListener('beforeinput', beforeInput, true)
})
</script>

<template>
  <main class="workbench" data-file-drop-target>
    <div class="panels" :class="{ compact: settings.compactEditor }"
      :style="{ '--min-editor': Math.max(94, Math.ceil(settings.editorSize * 4 / 3) + 70) + 'px' }">
      <FormulaPreview @duplicate="duplicate" :settings="settings" ref="preview" :imported="imported" :result="result" :stale="stale" :mac="platform==='darwin'" :failure="failure"
        @locate="(section, line) => editor?.locate(section, line)" />
      <SourceEditor :settings="settings" ref="editor" :syntax="mode === 'Text' ? 'text' : mode === 'Align' ? 'block' : 'inline'" v-model:source="body" v-model:preamble="preamble" />
    </div>
    <ModeSelector v-model="requested" :applied="mode" />
    <FormulaControls v-model:size="size" v-model:color="color" :busy="busy" :cancelling="cancelling"
      @compile="compile" @cancel="cancel" />
  </main>
</template>

<style scoped>
.workbench {
  display: flex;
  flex-direction: column;
  min-height: 0;
  flex: 1;
  gap: 13px;
  padding: 14px 16px 16px;
}
.panels {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template: repeat(2, minmax(0, 1fr)) / minmax(0, 1fr);
}
.panels.compact { grid-template-rows: minmax(0, 3fr) minmax(var(--min-editor), 1fr); }
@media (max-height: 450px) {
  .workbench { gap: 9px; padding-block: 10px; }
}
</style>

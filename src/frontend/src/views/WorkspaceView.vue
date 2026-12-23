<script setup lang="ts">
import { inject, onMounted, onUnmounted, ref, type Ref } from 'vue'
import { useFormula } from '../useFormula'
import { DesktopService, type CompileRequest, type Settings } from '../bridge'
import { useCompilation } from '../useCompilation'
import FormulaPreview from '../components/FormulaPreview.vue'
import SourceEditor from '../components/SourceEditor.vue'
import ModeSelector from '../components/ModeSelector.vue'
import FormulaControls from '../components/FormulaControls.vue'

const platform = inject<Ref<string>>('platform')!
const props = defineProps<{ initial: Settings; sample: boolean; imported: CompileRequest | null }>()
const { body, preamble, requested, mode, size, color, draft } = useFormula(props.initial, props.sample, props.imported)
const preview = ref<InstanceType<typeof FormulaPreview>>()
const editor = ref<InstanceType<typeof SourceEditor>>()

const { busy, cancelling, preview: result, stale, failure, compile, cancel } = useCompilation(draft, DesktopService)

function command(action: string) {
  switch (action) {
    case 'open': case 'paste-pdf': void preview.value?.openPDF(action === 'paste-pdf'); break
    case 'save': case 'copy': void preview.value?.transfer(action); break
    case 'compile': void compile(); break
    case 'preamble': editor.value?.toggle(); break
    case 'zoom-in': preview.value?.adjust(1); break
    case 'zoom-out': preview.value?.adjust(-1); break
    case 'zoom-reset': preview.value?.adjust(0); break
  }
}
defineExpose({ command })

// Native menu equivalents take precedence on macOS. Also accept the unshifted = key.
function shortcut(e: KeyboardEvent) {
  if (e.defaultPrevented || e.isComposing || e.altKey || e.ctrlKey === e.metaKey) return
  if (e.metaKey !== (platform.value === 'darwin')) return
  let action: string
  if (!e.shiftKey && e.key === 'Enter') action = 'compile'
  else if (!e.shiftKey && e.key.toLowerCase() === 'o') action = 'open'
  else if (platform.value === 'darwin' && e.shiftKey && e.key.toLowerCase() === 'v') action = 'paste-pdf'
  else if (!e.shiftKey && e.key.toLowerCase() === 's') action = 'save'
  else if (platform.value === 'darwin' && e.shiftKey && e.key.toLowerCase() === 'c') action = 'copy'
  else if (e.key === '+' || e.key === '=') action = 'zoom-in'
  else if (!e.shiftKey && e.key === '-') action = 'zoom-out'
  else if (!e.shiftKey && e.key === '0') action = 'zoom-reset'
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
onMounted(() => window.addEventListener('keydown', shortcut, true))
onUnmounted(() => window.removeEventListener('keydown', shortcut, true))
</script>

<template>
  <main class="workbench" data-file-drop-target>
    <div class="panels">
      <FormulaPreview ref="preview" :imported="!!imported" :result="result" :stale="stale" :mac="platform==='darwin'" :failure="failure"
        @locate="(section, line) => editor?.locate(section, line)" />
      <SourceEditor ref="editor" :show-preamble="!!imported" :math="mode !== 'Text'" v-model:source="body" v-model:preamble="preamble" />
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
@media (max-height: 450px) {
  .workbench { gap: 9px; padding-block: 10px; }
}
</style>

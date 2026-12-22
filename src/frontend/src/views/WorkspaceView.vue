<script setup lang="ts">
import { inject, onMounted, onUnmounted, ref, type Ref } from 'vue'
import FormulaPreview from '../components/FormulaPreview.vue'
import SourceEditor from '../components/SourceEditor.vue'
import ModeSelector from '../components/ModeSelector.vue'
import FormulaControls from '../components/FormulaControls.vue'

const platform = inject<Ref<string>>('platform')!
const props = defineProps<{ initialPreamble: string; sample: boolean }>()
// One independent draft per WebView. Settings only seed new sessions.
const body = ref(props.sample ? 'E=mc^2' : '')
const preamble = ref(props.initialPreamble)
const mode = ref('Display')
const auto = ref(false)
const size = ref(20)
const color = ref('#000000')
const preview = ref<InstanceType<typeof FormulaPreview>>()
const editor = ref<InstanceType<typeof SourceEditor>>()

function command(action: string) {
  switch (action) {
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
  if (e.key === '+' || e.key === '=') action = 'zoom-in'
  else if (!e.shiftKey && e.key === '-') action = 'zoom-out'
  else if (!e.shiftKey && e.key === '0') action = 'zoom-reset'
  else if (e.shiftKey && e.key.toLowerCase() === 'p') action = 'preamble'
  else return
  e.preventDefault()
  if (!e.repeat || action !== 'preamble') command(action)
}
onMounted(() => window.addEventListener('keydown', shortcut))
onUnmounted(() => window.removeEventListener('keydown', shortcut))
</script>

<template>
  <main class="workbench">
    <div class="panels">
      <FormulaPreview ref="preview" :sample="sample" />
      <SourceEditor ref="editor" :math="auto || mode !== 'Text'" v-model:source="body" v-model:preamble="preamble" />
    </div>
    <ModeSelector v-model:mode="mode" v-model:auto="auto" />
    <FormulaControls v-model:size="size" v-model:color="color" />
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

<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { Events } from '@wailsio/runtime'
import PreviewZoom from './PreviewZoom.vue'
import ActionMenu from './ActionMenu.vue'
import { DesktopService, type CompileResult } from '../bridge'
const props = defineProps<{
  imported: boolean
  mac: boolean
  result?: CompileResult
  stale: boolean
  failure?: Pick<CompileResult, 'message' | 'section' | 'line' | 'log'>
}>()
defineEmits<{ locate: [section: string, line: number] }>()
const expanded = ref(false)
watch(() => props.failure, () => { expanded.value = false })

const zoom = ref(100)
const slider = ref<InstanceType<typeof PreviewZoom>>()
function adjust(step: number) { slider.value?.adjust(step) }
function restore(value = 100) {
  zoom.value = value
  notice.value = ''
  fallback.value = false
  expanded.value = false
  if (anchor.value) anchor.value.scrollTo(0, 0)
}
const notice = ref('')
const problem = ref(false)
const transferring = ref(false)
let hideNotice: number | undefined
function inform(text: string, error = false) {
  window.clearTimeout(hideNotice)
  notice.value = text
  problem.value = error
  hideNotice = window.setTimeout(() => { notice.value = '' }, error ? 6000 : 1600)
}
async function transfer(action: 'copy' | 'save' | 'drag') {
  if (transferring.value) return
  if (!props.result) return inform('请先编译公式', true)
  transferring.value = true
  try {
    const message = await DesktopService.ExportPreview(props.result.resultID, action)
    if (message) inform(message)
  } catch (err) {
    inform(err instanceof Error ? err.message : String(err), true)
  } finally {
    transferring.value = false
  }
}

const offImportError = Events.On('workspace:import-error', e => inform(String(e.data), true))
onUnmounted(offImportError)
async function openPDF(clipboard: boolean) {
  if (transferring.value) return
  transferring.value = true
  try {
    await DesktopService.ImportPDF(clipboard)
  } catch (err) {
    inform(err instanceof Error ? err.message : String(err), true)
  } finally {
    transferring.value = false
  }
}

const anchor = ref<HTMLElement>()
const point = ref({ x: 0, y: 0 })
const fallback = ref(false)
const actions = computed(() => [
  { run: () => openPDF(false), title: '打开公式 PDF…', icon: 'folder', disabled: false, divider: false },
  ...(props.mac ? [{ run: () => openPDF(true), title: '粘贴公式 PDF', icon: 'doc.on.clipboard', disabled: false, divider: false }] : []),
  ...(props.result ? [{ run: () => transfer('save'), title: '导出预览为 PDF…', icon: 'square.and.arrow.up', disabled: false, divider: true }] : []),
  ...(props.result && props.mac ? [{ run: () => transfer('copy'), title: '复制预览为 PDF', icon: 'doc.on.doc', disabled: false, divider: false }] : []),
])
function choose(index: number) {
  fallback.value = false
  void actions.value[index]?.run()
}
async function menu(e: MouseEvent) {
  if (!anchor.value || transferring.value) return
  if (fallback.value) return choose(-1)
  const { clientX: x, clientY: y } = e
  point.value = { x, y }
  if (props.mac) {
    try {
      const items = actions.value.map(({ run, ...item }) => item)
      const index = await DesktopService.OpenActionMenu(0, x, y, y, items)
      if (index !== -2) return choose(index)
    } catch { /* Use the in-window menu if native presentation is unavailable. */ }
  }
  fallback.value = true
}

let start: { id: number; x: number; y: number } | undefined
function down(e: PointerEvent) {
  if (!props.mac || !props.result || e.button !== 0 || e.ctrlKey) return
  const target = e.currentTarget as HTMLElement
  target.setPointerCapture(e.pointerId)
  start = { id: e.pointerId, x: e.clientX, y: e.clientY }
}
function move(e: PointerEvent) {
  if (!start || start.id !== e.pointerId || !(e.buttons & 1)) return
  if (Math.hypot(e.clientX - start.x, e.clientY - start.y) < 4) return
  start = undefined
  const target = e.currentTarget as HTMLElement
  target.releasePointerCapture(e.pointerId)
  void transfer('drag')
}

onUnmounted(() => { window.clearTimeout(hideNotice) })
defineExpose({ zoom, adjust, restore, transfer, openPDF, inform })
</script>

<template>
  <div class="preview-row">
    <section class="preview" aria-label="公式预览" :class="{ failed: failure }">
      <div ref="anchor" class="canvas" :class="{ draggable: result && mac }"
        :title="result ? (mac ? '拖出 PDF，或右键选择复制和导出' : '右键导出 PDF') : '拖入公式 PDF，或右键打开文件'"
        @pointerdown="down" @pointermove="move" @lostpointercapture="start=undefined"
        @contextmenu.prevent="menu">
        <img v-if="result" :src="result.image" alt="XeLaTeX 排版结果" draggable="false"
          :style="{ width: result.width * zoom / 100 + 'px', height: result.height * zoom / 100 + 'px' }">
      </div>
      <div v-if="imported && !result && !failure" class="recovered" role="status">
        <strong>已从 PDF 恢复公式</strong>
        <span>请核对导言区和正文，确认来源可信后再编译。</span>
      </div>
      <span v-if="notice" class="notice" :class="{ problem }" role="status">{{ notice }}</span>
      <span v-else-if="stale" class="stale" role="status">预览已过期</span>
      <div v-if="failure" class="diagnostic" role="alert">
        <div class="summary">
          <span :title="failure.message">{{ failure.message }}</span>
          <button v-if="failure.section==='正文'||failure.section==='导言区'"
            @click="$emit('locate', failure.section, failure.line)">定位</button>
          <button :aria-expanded="expanded" @click="expanded=!expanded">{{ expanded ? '收起' : '详情' }}</button>
        </div>
        <pre v-if="expanded" tabindex="0">{{ failure.message + '\n' + failure.log }}</pre>
      </div>
      <ActionMenu v-if="fallback && anchor" :anchor="anchor" :point="point" :items="actions"
        @choose="choose" @close="fallback=false" />
    </section>
    <PreviewZoom ref="slider" v-model="zoom" />
  </div>
</template>

<style scoped>
.preview-row { display: flex; min-height: 0; }
.preview {
  flex: 1; min-width: 0;
  position: relative;
  background: var(--preview-paper);
  border-radius: 5px;
  border: 1px solid color-mix(in srgb, var(--preview-paper) 80%, black);
  overflow: hidden;
}
.canvas { position: absolute; inset: 0; display: flex; overflow: auto; color-scheme: light; }
.canvas img { margin: auto; flex: none; height: auto; }
.recovered {
  position: absolute; inset: 0; display: grid; align-content: center; justify-items: center;
  gap: 4px; padding: 12px; color: #414141; font-size: 12px; text-align: center; pointer-events: none;
}
.recovered strong { font-weight: 600; font-size: 13px; }
.canvas.draggable { cursor: grab; }
.canvas.draggable:active { cursor: grabbing; }
.stale, .diagnostic, .notice {
  position: absolute; background: color-mix(in srgb, var(--surface) 96%, transparent);
  font-size: 11px; box-shadow: 0 1px 4px #0002;
}
.stale { right: 7px; top: 7px; border-radius: 5px; padding: 2px 6px; color: var(--muted); }
.notice {
  left: 50%; top: 7px; transform: translateX(-50%); width: max-content; max-width: 94%;
  padding: 3px 8px; border-radius: 5px; overflow-wrap: anywhere; pointer-events: none;
}
.notice.problem { color: var(--danger); }
.diagnostic { bottom: 0; width: 100%; max-height: 90%; display: flex; flex-direction: column; }
.summary { padding: 3px 6px 3px 9px; display: flex; align-items: center; gap: 5px; }
.summary span {
  color: var(--danger); flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis;
  white-space: nowrap; -webkit-user-select: text; user-select: text;
}
.summary button { padding: 0 7px; min-height: 21px; font-size: 11px; }
pre {
  font: 11px/1.45 ui-monospace, monospace; margin: 0; padding: 6px 9px;
  white-space: pre-wrap; overflow-wrap: anywhere; overflow: auto; border-top: 1px solid var(--divider);
}
.failed .canvas { bottom: 27px; }
</style>

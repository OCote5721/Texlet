<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import ActionMenu from './ActionMenu.vue'
import { DesktopService, type CompileResult } from '../bridge'
const props = defineProps<{
  mac: boolean
  result?: CompileResult
  stale: boolean
  failure?: Pick<CompileResult, 'message' | 'section' | 'line' | 'log'>
}>()
defineEmits<{ locate: [section: string, line: number] }>()
const expanded = ref(false)
watch(() => props.failure, () => { expanded.value = false })

const zoom = ref(100)
const feedback = ref(false)
let timer: number | undefined

function adjust(step: number) {
  zoom.value = step === 0 ? 100 : Math.max(25, Math.min(400, zoom.value + step * 25))
  feedback.value = true
  window.clearTimeout(timer)
  timer = window.setTimeout(() => { feedback.value = false }, 1000)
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

const anchor = ref<HTMLButtonElement>()
const fallback = ref(false)
const actions = computed(() => [
  { title: '导出预览为 PDF…', icon: 'square.and.arrow.up', disabled: false, divider: false },
  ...(props.mac ? [{ title: '复制预览为 PDF', icon: 'doc.on.doc', disabled: false, divider: false }] : []),
])
function choose(index: number) {
  fallback.value = false
  if (index === 0 || index === 1) void transfer(index === 0 ? 'save' : 'copy')
}
async function menu(e: MouseEvent) {
  if (!props.result || !anchor.value || transferring.value) return
  if (fallback.value) return choose(-1)
  const rect = anchor.value.getBoundingClientRect()
  const popup = e.type === 'contextmenu'
  const x = popup ? e.clientX : rect.right
  const top = popup ? e.clientY : rect.top
  const bottom = popup ? e.clientY : rect.bottom
  if (props.mac) {
    try {
      const index = await DesktopService.OpenActionMenu(0, x, top, bottom, actions.value)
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

onUnmounted(() => { window.clearTimeout(timer); window.clearTimeout(hideNotice) })
defineExpose({ adjust, transfer })
</script>

<template>
  <section class="preview" aria-label="公式预览" :class="{ failed: failure }">
    <div class="canvas" :class="{ draggable: result && mac }"
      :title="result ? (mac ? '拖出 PDF，或右键选择复制和导出' : '右键导出 PDF') : undefined"
      @pointerdown="down" @pointermove="move" @lostpointercapture="start=undefined"
      @contextmenu.prevent="menu">
      <img v-if="result" :src="result.image" alt="XeLaTeX 排版结果" draggable="false"
        :style="{ width: result.width * zoom / 100 + 'px', height: result.height * zoom / 100 + 'px' }">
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
    <div v-if="result && !expanded" class="zoom" :class="{ feedback: feedback || fallback }" role="group" aria-label="预览缩放与导出">
      <button :disabled="zoom<=25" aria-label="缩小" @click="adjust(-1)">−</button>
      <button title="恢复实际大小" aria-live="polite" @click="adjust(0)">{{ zoom }}%</button>
      <button :disabled="zoom>=400" aria-label="放大" @click="adjust(1)">+</button>
      <button ref="anchor" title="导出预览" aria-label="导出预览" aria-haspopup="menu" :disabled="transferring"
        @click="menu">⋯</button>
    </div>
    <ActionMenu v-if="fallback && anchor" :anchor="anchor" :items="actions" @choose="choose" @close="fallback=false" />
  </section>
</template>

<style scoped>
.preview {
  position: relative;
  background: var(--preview-paper);
  border-radius: 5px;
  border: 1px solid color-mix(in srgb, var(--preview-paper) 80%, black);
  overflow: hidden;
}
.canvas { position: absolute; inset: 0; display: flex; overflow: auto; color-scheme: light; }
.canvas img { margin: auto; flex: none; height: auto; }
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
.failed .zoom { bottom: 34px; }
.failed .canvas { bottom: 27px; }
.zoom {
  position: absolute; right: 9px; bottom: 9px; display: flex; align-items: center;
  padding: 2px; border-radius: 9px; background: color-mix(in srgb, var(--surface) 93%, transparent);
  -webkit-backdrop-filter: blur(9px); backdrop-filter: blur(9px);
  box-shadow: 0 1px 5px #0002, 0 0 0 1px #0001; opacity: 0; pointer-events: none;
}
@media (prefers-reduced-motion: no-preference) { .zoom { transition: opacity 140ms; } }
.preview:hover .zoom, .zoom:has(:focus-visible), .zoom.feedback { opacity: 1; pointer-events: auto; }
.zoom button { padding: 0; width: 26px; background: transparent; font-size: 17px; }
.zoom button:nth-child(2) { width: 45px; font-size: 12px; font-variant-numeric: tabular-nums; }
.zoom button:hover:enabled { background: var(--hover); }
</style>

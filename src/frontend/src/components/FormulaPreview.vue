<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { Events } from '@wailsio/runtime'
import { fitPercent, previewPaper } from '../zoom'
import { previewMenu, type TransferAction } from '../previewMenu'
import type { Preview } from '../useCompilation'
import { mathMarkup } from '../mathml'
import formats from '../formats.json'
import PreviewZoom from './PreviewZoom.vue'
import ActionMenu from './ActionMenu.vue'
import { DesktopService, type CompileResult, type Settings } from '../bridge'
const props = defineProps<{
  imported: boolean
  mac: boolean
  settings: Settings
  result?: Preview
  stale: boolean
  failure?: Pick<CompileResult, 'message' | 'section' | 'line' | 'log'>
}>()
const emit = defineEmits<{ duplicate: []; locate: [section: string, line: number] }>()
const expanded = ref(false)
const copyState = ref<'idle' | 'copying' | 'copied' | 'failed'>('idle')
let clearCopy: number | undefined
watch(() => props.failure, () => {
  expanded.value = false
  copyState.value = 'idle'
  window.clearTimeout(clearCopy)
})
async function copyLog() {
  const failure = props.failure
  if (!failure?.log || copyState.value === 'copying') return
  window.clearTimeout(clearCopy)
  copyState.value = 'copying'
  const ok = await DesktopService.CopyCompileLog(failure.log).catch(() => false)
  if (props.failure !== failure) return
  copyState.value = ok ? 'copied' : 'failed'
  if (ok) clearCopy = window.setTimeout(() => { copyState.value = 'idle' }, 1600)
}
onUnmounted(() => window.clearTimeout(clearCopy))

const anchor = ref<HTMLElement>()
const themePaper = ref('#f5f5f3')
const systemTheme = matchMedia('(prefers-color-scheme: dark)')
function readPaper() {
  if (anchor.value) themePaper.value = getComputedStyle(anchor.value).getPropertyValue('--preview-paper').trim()
}
watch(() => props.settings.theme, readPaper, { flush: 'post' })
const paper = computed(() => previewPaper(
  props.settings.customPaper ? props.settings.previewPaper : themePaper.value,
  props.settings.previewContrast ? props.result?.color : undefined))
const area = ref({ width: 0, height: 0 })
const observer = new ResizeObserver(([entry]) => { area.value = entry.contentRect })
onMounted(() => {
  readPaper()
  systemTheme.addEventListener('change', readPaper)
  observer.observe(anchor.value!)
})
onUnmounted(() => {
  systemTheme.removeEventListener('change', readPaper)
  observer.disconnect()
})
// Measure the native MathML layout at 100%. Scaling a separate wrapper
// keeps zoom changes out of the ResizeObserver and fit calculation.
const mathNode = ref<HTMLElement>()
const mathBounds = ref({ width: 0, height: 0 })
watch(mathNode, (node, _, cleanup) => {
  mathBounds.value = { width: 0, height: 0 }
  if (!node || !props.result?.mathML) return
  const root = new DOMParser().parseFromString(props.result.mathML, 'application/xml').documentElement
  if (root.localName !== 'math' || root.namespaceURI !== 'http://www.w3.org/1998/Math/MathML') return
  node.replaceChildren(document.importNode(root, true))
  const measure = new ResizeObserver(([entry]) => { mathBounds.value = entry.contentRect })
  measure.observe(node)
  cleanup(() => measure.disconnect())
}, { flush: 'post' })

const manual = ref<number>()
watch(() => props.settings.previewFit, () => { manual.value = undefined })
const zoom = computed(() => {
  if (manual.value !== undefined) return manual.value
  if (!props.settings.previewFit || !props.result) return 100
  const bounds = props.result.mathML ? mathBounds.value : props.result
  return fitPercent(bounds.width, bounds.height, area.value.width - 12, area.value.height - 12)
})
const slider = ref<InstanceType<typeof PreviewZoom>>()
function adjust(step: number) { slider.value?.adjust(step) }
function restore(value?: number) {
  manual.value = value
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
async function transfer(action: TransferAction, override = '') {
  if (transferring.value) return
  if (!props.result) return inform('请先编译公式', true)
  transferring.value = true
  try {
    const { resultID, body, mode, originalFormat } = props.result
    if (originalFormat && override && override !== originalFormat) {
      return inform('当前为导入原件，请先编译再更换格式', true)
    }
    const format = originalFormat || override || props.settings.exportFormat
    const markup = !originalFormat && format === 'mathml' ? await mathMarkup(body, mode) : ''
    const message = await DesktopService.ExportPreview(resultID, action, override, markup)
    if (message) inform(message)
  } catch (err) {
    inform(err instanceof Error ? err.message : String(err), true)
  } finally {
    transferring.value = false
  }
}

const offImportError = Events.On('workspace:import-error', e => inform(String(e.data), true))
onUnmounted(offImportError)
async function openFormula(clipboard: boolean) {
  if (transferring.value) return
  transferring.value = true
  try {
    await DesktopService.ImportFormula(clipboard)
  } catch (err) {
    inform(err instanceof Error ? err.message : String(err), true)
  } finally {
    transferring.value = false
  }
}

const point = ref({ x: 0, y: 0 })
const fallback = ref(false)
const original = computed(() => props.result?.originalFormat)
const format = computed(() => formats.find(f => f.value === (original.value || props.settings.exportFormat))?.name)
async function favorite() {
  if (!props.result) return
  try {
    const added = await DesktopService.FavoritePreview(props.result.resultID)
    inform(added ? '已加入收藏库' : '已在收藏库中')
  } catch (err) { inform(String(err), true) }
}
const actions = computed(() => previewMenu(props.mac, !!props.result, props.settings.exportFormat,
  props.settings.shortcuts, transfer, openFormula, () => emit('duplicate'), () => DesktopService.OpenHistory(), original.value, favorite))
function choose(index: number) {
  fallback.value = false
  void actions.value.run[index]?.()
}
async function menu(e: MouseEvent) {
  if (!anchor.value || transferring.value) return
  if (fallback.value) return choose(-1)
  const { clientX: x, clientY: y } = e
  point.value = { x, y }
  if (props.mac) {
    try {
      const { items, run } = actions.value
      const index = await DesktopService.OpenActionMenu(0, x, y, y, items)
      if (index !== -2) { void run[index]?.(); return }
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
defineExpose({ favorite, manualZoom: manual, adjust, restore, transfer, openFormula, inform })
</script>

<template>
  <div class="preview-row">
    <section class="preview" aria-label="公式预览" :class="{ failed: failure, dark: paper.dark }"
      :style="{ '--paper': paper.color }">
      <div ref="anchor" class="canvas" :class="{ draggable: result && mac }"
        :title="result ? (mac ? `拖出 ${format}，或右键选择复制和导出` : `右键导出 ${format}`) : '拖入含源码的公式图片，或右键打开文件'"
        @pointerdown="down" @pointermove="move" @lostpointercapture="start=undefined"
        @contextmenu.prevent="menu">
        <div v-if="result?.mathML" :key="result.resultID" class="math-box"
          :style="{ width: mathBounds.width * zoom / 100 + 'px', height: mathBounds.height * zoom / 100 + 'px' }">
          <div ref="mathNode" class="math-content"
            :style="{ fontSize: result.mathSize + 'px', color: result.color, transform: 'scale(' + zoom / 100 + ')' }"></div>
        </div>
        <img v-else-if="result" :src="result.image" :alt="original ? '导入原件预览' : 'XeLaTeX 排版结果'" draggable="false"
          :style="{ width: result.width * zoom / 100 + 'px', height: result.height * zoom / 100 + 'px' }">
      </div>
      <div v-if="imported && !result && !failure" class="recovered" role="status">
        <strong>已恢复公式</strong>
        <span>请核对导言区和正文，确认来源可信后再编译。</span>
      </div>
      <span v-if="original && !notice && !failure" class="original" role="status"
        title="复制和导出保留原件及源码。请核对来源后再编译。">原件 · {{ format }}</span>
      <span v-if="notice" class="notice" :class="{ problem }" role="status">{{ notice }}</span>
      <span v-else-if="stale" class="stale" role="status">预览已过期</span>
      <div v-if="failure" class="diagnostic" role="alert">
        <div class="summary">
          <span :title="failure.message">{{ expanded ? '编译失败' : failure.message }}</span>
          <button v-if="expanded && failure.log" :disabled="copyState==='copying'" aria-live="polite"
            @click="copyLog">{{ copyState==='copied' ? '已复制' : '复制编译日志' }}</button>
          <button v-if="failure.section==='正文'||failure.section==='导言区'"
            @click="$emit('locate', failure.section, failure.line)">定位</button>
          <button :aria-expanded="expanded" @click="expanded=!expanded">{{ expanded ? '收起详情' : '展开详情' }}</button>
        </div>
        <div v-if="expanded" class="details" tabindex="0">
          <div v-if="copyState==='failed'" class="error">复制失败，请展开编译日志后手动选择并复制。</div>
          <div class="message">{{ failure.message }}</div>
          <details v-if="failure.log">
            <summary>编译日志</summary>
            <pre>{{ failure.log }}</pre>
          </details>
        </div>
      </div>
      <ActionMenu v-if="fallback && anchor" :anchor="anchor" :point="point" :items="actions.items"
        @choose="choose" @close="fallback=false" />
    </section>
    <PreviewZoom ref="slider" :zoom="zoom" :fit="settings.previewFit" @change="manual = $event" />
  </div>
</template>

<style scoped>
.preview-row { display: flex; min-height: 0; }
.preview {
  flex: 1; min-width: 0;
  position: relative;
  background: var(--paper);
  border-radius: 5px;
  border: 1px solid color-mix(in srgb, var(--paper) 80%, black);
  overflow: hidden;
}
.canvas { position: absolute; inset: 0; display: flex; overflow: auto; color-scheme: light; }
.dark .canvas { color-scheme: dark; }
.dark .recovered { color: white; }
.math-box, .canvas img { margin: auto; flex: none; height: auto; }
.math-box { position: relative; overflow: clip; overflow-clip-margin: 3px; pointer-events: none; }
.math-content { position: absolute; top: 0; left: 0; width: max-content; transform-origin: top left; line-height: normal; }
.recovered {
  position: absolute; inset: 0; display: grid; align-content: center; justify-items: center;
  gap: 4px; padding: 12px; color: #414141; font-size: 12px; text-align: center; pointer-events: none;
}
.recovered strong { font-weight: 600; font-size: 13px; }
.canvas.draggable { cursor: grab; }
.canvas.draggable:active { cursor: grabbing; }
.original, .stale, .diagnostic, .notice {
  position: absolute; background: color-mix(in srgb, var(--surface) 96%, transparent);
  font-size: 11px; box-shadow: 0 1px 4px #0002;
}
.original { left: 7px; }
.stale { right: 7px; }
.original, .stale { top: 7px; border-radius: 5px; padding: 2px 6px; color: var(--muted); }
.notice {
  left: 50%; top: 7px; transform: translateX(-50%); width: max-content; max-width: 94%;
  padding: 3px 8px; border-radius: 5px; overflow-wrap: anywhere; pointer-events: none;
}
.notice.problem { color: var(--error-text); }
.diagnostic { bottom: 0; width: 100%; max-height: 90%; display: flex; flex-direction: column; }
.summary { flex: none; padding: 3px 6px 3px 9px; display: flex; align-items: center; gap: 5px; }
.summary span {
  color: var(--error-text); flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis;
  white-space: nowrap; -webkit-user-select: text; user-select: text;
}
.summary button { padding: 0 7px; min-height: 21px; font-size: 11px; }
.details {
  padding: 7px 9px; overflow: auto; border-top: 1px solid var(--divider);
  overscroll-behavior: contain; line-height: 1.5;
}
.message, pre {
  white-space: pre-wrap; overflow-wrap: anywhere;
  -webkit-user-select: text; user-select: text;
}
.message { font-size: 12px; color: var(--error-text); }
summary { cursor: pointer; color: var(--muted); margin-top: 6px; }
pre { margin: 5px 0 0; font: 11px/1.45 ui-monospace, monospace; }
.failed .canvas { bottom: 27px; }
</style>

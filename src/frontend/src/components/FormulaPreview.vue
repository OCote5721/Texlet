<script setup lang="ts">
import { onUnmounted, ref, watch } from 'vue'
import type { CompileResult } from '../bridge'
const props = defineProps<{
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
onUnmounted(() => window.clearTimeout(timer))
defineExpose({ adjust })
</script>

<template>
  <section class="preview" aria-label="公式预览" :class="{ failed: failure }">
    <div class="canvas">
      <img v-if="result" :src="result.image" alt="XeLaTeX 排版结果" draggable="false"
        :style="{ width: result.width * zoom / 100 + 'px', height: result.height * zoom / 100 + 'px' }">
    </div>
    <span v-if="stale" class="stale" role="status">预览已过期</span>
    <div v-if="failure" class="diagnostic" role="alert">
      <div class="summary">
        <span :title="failure.message">{{ failure.message }}</span>
        <button v-if="failure.section==='正文'||failure.section==='导言区'"
          @click="$emit('locate', failure.section, failure.line)">定位</button>
        <button :aria-expanded="expanded" @click="expanded=!expanded">{{ expanded ? '收起' : '详情' }}</button>
      </div>
      <pre v-if="expanded" tabindex="0">{{ failure.message + '\n' + failure.log }}</pre>
    </div>
    <div v-if="result && !expanded" class="zoom" :class="{ feedback }" role="group" aria-label="预览缩放">
      <button :disabled="zoom<=25" aria-label="缩小" @click="adjust(-1)">−</button>
      <button title="恢复实际大小" aria-live="polite" @click="adjust(0)">{{ zoom }}%</button>
      <button :disabled="zoom>=400" aria-label="放大" @click="adjust(1)">+</button>
    </div>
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
.stale, .diagnostic {
  position: absolute; background: color-mix(in srgb, var(--surface) 96%, transparent);
  font-size: 11px; box-shadow: 0 1px 4px #0002;
}
.stale { right: 7px; top: 7px; border-radius: 5px; padding: 2px 6px; color: var(--muted); }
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

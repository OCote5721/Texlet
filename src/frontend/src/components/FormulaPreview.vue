<script setup lang="ts">
import { onUnmounted, ref } from 'vue'
defineProps<{ sample: boolean }>()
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
  <section class="preview" aria-label="静态公式预览">
    <div class="canvas">
      <img v-if="sample" src="/sample.svg" alt="E 等于 m c 平方" draggable="false" :style="{width: zoom + 'px'}">
    </div>
    <div class="zoom" :class="{ feedback }" role="group" aria-label="预览缩放">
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

<script setup lang="ts">
import { computed, onUnmounted, ref } from 'vue'
import { zoomPercent, zoomPosition, zoomStep } from '../zoom'

const props = defineProps<{ zoom: number; fit: boolean }>()
const emit = defineEmits<{ change: [value?: number] }>()
const position = computed(() => zoomPosition(Math.max(25, props.zoom)))
const label = computed(() => Number(props.zoom.toFixed(1)) + '%')
const feedback = ref(false)
const track = ref<HTMLElement>()
const pointer = ref<number>()
let timer: number | undefined
let grabOffset = 0

function set(value?: number) {
  emit('change', value)
  feedback.value = true
  window.clearTimeout(timer)
  timer = window.setTimeout(() => { feedback.value = false }, 1000)
}
function adjust(step: number) {
  if (step < 0 && props.zoom <= 25) return
  set(step ? zoomStep(Math.round(props.zoom), step) : undefined)
}
function move(e: PointerEvent) {
  if (pointer.value !== e.pointerId || !track.value) return
  const rect = track.value.getBoundingClientRect()
  set(zoomPercent((rect.bottom - e.clientY + grabOffset) / rect.height))
}
function start(e: PointerEvent) {
  if (e.button !== 0 || pointer.value !== undefined) return
  const rect = track.value!.getBoundingClientRect()
  const offset = e.clientY - (rect.bottom - rect.height * position.value)
  grabOffset = Math.abs(offset) <= 4 ? offset : 0
  pointer.value = e.pointerId
  track.value!.setPointerCapture(e.pointerId)
  move(e)
}
onUnmounted(() => window.clearTimeout(timer))
defineExpose({ adjust })
</script>

<template>
  <div class="zoom" role="group" aria-label="预览缩放">
    <button title="放大预览" aria-label="放大预览" :disabled="zoom >= 400" @click="adjust(1)">+</button>
    <div ref="track" class="track" role="slider" tabindex="0" aria-label="预览缩放"
      :title="fit ? '拖动缩放，双击恢复自动适应' : '拖动缩放，双击恢复 100%'" aria-orientation="vertical" :aria-valuemin="Math.min(25, zoom)" aria-valuemax="400"
      :aria-valuenow="zoom" :aria-valuetext="label" @pointerdown="start" @pointermove="move"
      @lostpointercapture="pointer=undefined" @dblclick="adjust(0)"
      @keydown.up.prevent="adjust(1)" @keydown.right.prevent="adjust(1)"
      @keydown.down.prevent="adjust(-1)" @keydown.left.prevent="adjust(-1)"
      @keydown.home.prevent="set(25)" @keydown.end.prevent="set(400)" @keydown.enter.prevent="adjust(0)">
      <span class="thumb" :style="{ bottom: position*100 + '%' }">
        <span v-if="feedback || pointer !== undefined" class="percent">{{ label }}</span>
      </span>
    </div>
    <button title="缩小预览" aria-label="缩小预览" :disabled="zoom <= 25" @click="adjust(-1)">−</button>
  </div>
</template>

<style scoped>
.zoom {
  display: flex; flex-direction: column; align-items: center; width: 20px;
  margin: -6px -11px -6px 1px; color: var(--muted); user-select: none;
}
.zoom button {
  padding: 0; width: 20px; height: 20px; line-height: 18px;
  background: transparent; color: inherit; font-size: 15px; font-weight: 500;
}
.zoom button:enabled:hover { color: var(--text); background: var(--hover); }
.track { position: relative; width: 20px; flex: 1; margin-block: 3px; touch-action: none; }
.track::before {
  content: ''; position: absolute; inset: 0 auto 0 50%; transform: translateX(-50%);
  width: 3px; border-radius: 2px; background: color-mix(in srgb, var(--text) 18%, transparent);
}
.thumb {
  position: absolute; left: 50%; transform: translate(-50%, 50%); width: 13px; height: 7px;
  border-radius: 4px; background: var(--muted); box-shadow: 0 0 0 0.5px #0002;
  pointer-events: none;
}
.track:is(:hover, :focus-visible) .thumb { background: var(--text); }
.percent {
  position: absolute; top: 50%; right: 20px; transform: translateY(-50%);
  background: var(--surface); color: var(--text); font-variant-numeric: tabular-nums;
  font-size: 11px; padding: 2px 6px; border-radius: 5px; box-shadow: 0 1px 5px #0002;
}
</style>

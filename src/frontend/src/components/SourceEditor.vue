<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import TextPane from './TextPane.vue'

const source = defineModel<string>('source',{required:true})
const preamble = defineModel<string>('preamble',{required:true})
const panel = ref<HTMLElement>()
const height = ref(0)
const limit = ref(0)
const displayed = computed(() => Math.min(height.value, limit.value))
let previous = 100
let startY = 0
let startHeight = 0
let observer: ResizeObserver

onMounted(() => {
  observer = new ResizeObserver(([entry]) => {
    limit.value = Math.max(0, Math.floor(entry.contentRect.height)-65)
  })
  observer.observe(panel.value!)
})
onUnmounted(() => observer.disconnect())

function resize(px: number) {
  height.value = px < 18 ? 0 : Math.min(limit.value, Math.max(38, px))
}
function toggle() {
  if (height.value) {
    previous = height.value
    height.value = 0
  } else resize(previous)
}
function start(e: PointerEvent) {
  if (e.button !== 0) return
  startHeight = displayed.value
  startY = e.clientY
  if (startHeight) previous = startHeight
  const handle = e.currentTarget as HTMLElement
  handle.setPointerCapture(e.pointerId)
}
function drag(e: PointerEvent) {
  if ((e.currentTarget as HTMLElement).hasPointerCapture(e.pointerId)) {
    resize(startHeight + e.clientY - startY)
  }
}
</script>

<template>
  <section ref="panel" class="editor" aria-label="公式编辑">
    <TextPane v-show="displayed" v-model="preamble" label="导言区" :style="{height: displayed+'px'}" />
    <div class="handle" role="separator" tabindex="0" aria-label="导言区高度"
      :aria-valuenow="displayed" :aria-valuemax="limit" aria-valuemin="0"
      title="拖动调整导言区，双击展开或收起"
      @pointerdown="start" @pointermove="drag" @dblclick="toggle"
      @keydown.enter.prevent="toggle" @keydown.space.prevent="toggle"
      @keydown.down.prevent="resize(displayed+24)" @keydown.up.prevent="resize(displayed-24)" />
    <TextPane v-model="source" class="body" label="公式正文" autofocus />
  </section>
</template>

<style scoped>
.editor { min-height: 0; display: flex; flex-direction: column; }
.body { flex: 1; }
.handle {
  flex: none; height: 14px; display: grid; place-items: center; touch-action: none;
  cursor: ns-resize; outline: none;
}
.handle::before { content:''; width: 28px; height: 4px; background: var(--border); border-radius: 2px; }
.handle:hover::before, .handle:focus-visible::before, .handle:active::before { background: var(--accent); }
</style>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref } from 'vue'
import type { Settings } from '../bridge'
import TextPane from './TextPane.vue'

const props = defineProps<{ math: boolean; settings: Settings }>()
const source = defineModel<string>('source',{required:true})
const preamble = defineModel<string>('preamble',{required:true})
const panel = ref<HTMLElement>()
const height = ref(0)
const limit = ref(0)
const displayed = computed(() => Math.min(height.value, limit.value))
let previous = 100
let pointer: number | null = null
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
  height.value = Math.max(0, Math.min(limit.value, px))
}
function toggle() {
  if (height.value) {
    previous = height.value
    height.value = 0
  } else {
    // A queued menu command can run before the first ResizeObserver measurement.
    height.value = Math.max(21, Math.ceil(props.settings.editorSize * 4 / 3) + 5, previous)
  }
}
function start(e: PointerEvent) {
  if (e.button !== 0 || pointer !== null) return
  pointer = e.pointerId
  startHeight = displayed.value
  startY = e.clientY
  if (startHeight) previous = startHeight
  const handle = e.currentTarget as HTMLElement
  handle.setPointerCapture(e.pointerId)
}
function drag(e: PointerEvent) {
  if (pointer === e.pointerId) resize(startHeight + e.clientY - startY)
}
function finish(e: PointerEvent) {
  if (pointer !== e.pointerId) return
  pointer = null
  if (e.type !== 'pointerup') {
    resize(startHeight)
    return
  }
  const px = startHeight + e.clientY - startY
  resize(px < 3 ? 0 : px)
}
const header = ref<InstanceType<typeof TextPane>>()
const body = ref<InstanceType<typeof TextPane>>()
async function locate(section: string, line: number) {
  if (section === '导言区') {
    if (displayed.value < 40) resize(Math.max(60, previous))
    await nextTick()
    header.value?.locate(line)
  } else if (section === '正文') body.value?.locate(line)
}
function snapshot() {
  return {
    header: header.value?.snapshot(), body: body.value?.snapshot(),
    headerFocused: header.value?.focused(), height: height.value, previous,
  }
}
async function restore(saved?: ReturnType<typeof snapshot>) {
  if (saved) {
    height.value = saved.height
    previous = saved.previous
  }
  await nextTick()
  header.value?.restore(saved?.header, !!saved?.headerFocused)
  body.value?.restore(saved?.body, !saved?.headerFocused)
}
// New imports start two fresh text histories. Neither pane's later edits
// may be discarded when undo is requested from the other one.
function undoEdit() {
  const first = header.value?.focused() ? header.value : body.value
  const other = first === body.value ? header.value : body.value
  return first?.undo() || other?.undo()
}
defineExpose({ toggle, locate, snapshot, restore, undoEdit })
</script>

<template>
  <section ref="panel" class="editor" aria-label="公式编辑">
    <div v-show="displayed" class="preamble" :style="{ '--preamble-height': displayed + 'px' }">
      <TextPane :settings="settings" ref="header" v-model="preamble" label="导言区" />
    </div>
    <div class="handle" role="separator" tabindex="0" aria-label="导言区高度"
      :aria-valuenow="displayed" :aria-valuemax="limit" aria-valuemin="0"
      title="拖动调整导言区，双击展开或收起"
      @pointerdown="start" @pointermove="drag" @pointerup="finish"
      @pointercancel="finish" @lostpointercapture="finish" @dblclick="toggle"
      @keydown.enter.prevent="toggle" @keydown.space.prevent="toggle"
      @keydown.down.prevent="resize(displayed+24)" @keydown.up.prevent="resize(displayed-24)" />
    <TextPane :settings="settings" ref="body" v-model="source" class="body" label="公式正文" :math="math" autofocus />
  </section>
</template>

<style scoped>
.editor { min-height: 0; display: flex; flex-direction: column; }
.preamble {
  flex: none; overflow: hidden; height: var(--preamble-height);
}
.preamble > .text-pane {
  height: 100%;
  /* Give the first line and both borders priority over vertical padding. */
  --pane-inset: clamp(0px, (var(--preamble-height) - var(--line-height) - 2px) / 2, 2px);
}
.body { flex: 1; }
.handle {
  flex: none; height: 14px; display: grid; place-items: center; touch-action: none;
  cursor: ns-resize; outline: none; position: relative;
}
.handle::before { content:''; width: 18px; height: 3px; background: var(--border); border-radius: 2px; }
.handle:hover::before, .handle:focus-visible::before, .handle:active::before { background: var(--accent); }
.handle:is(:hover, :focus-visible):not(:active)::after {
  content: '导言区'; position: absolute; left: calc(50% + 15px);
  color: var(--muted); font-size: 10px; line-height: 14px; pointer-events: none;
}
</style>

<script setup lang="ts">
import { computed, inject, type Ref, nextTick, onMounted, onUnmounted, ref } from 'vue'
import type { SyntaxMode } from '../texLanguage'
import { DesktopService, type Settings } from '../bridge'
import { matchingPreamble } from '../preambles'
import ActionMenu from './ActionMenu.vue'
import TextPane from './TextPane.vue'

const props = defineProps<{ syntax: SyntaxMode; settings: Settings }>()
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
const platform = inject<Ref<string>>('platform')!
const anchor = ref<HTMLButtonElement>()
const menuVisible = ref(false)
const actions = computed(() => {
  const list = props.settings.preambles!
  const match = matchingPreamble(list, props.settings.defaultPreambleIndex, preamble.value)
  return [
    ...list.map((item, i) => ({
      title: item.name, icon: i === match ? 'checkmark' : 'doc', disabled: false, divider: false,
      run: () => header.value?.replaceSource(item.source),
    })),
    { title: '将当前导言区另存为模板…', icon: 'doc.on.doc', disabled: false, divider: true,
      run: () => DesktopService.OpenPreambles(true, preamble.value) },
    { title: '管理模板…', icon: 'gearshape', disabled: false, divider: false,
      run: () => DesktopService.OpenPreambles(false, '') },
  ]
})
async function showPreambles() {
  if (!anchor.value) return
  if (platform.value === 'darwin') {
    const items = actions.value
    const {right,top,bottom} = anchor.value.getBoundingClientRect()
    try {
      const index = await DesktopService.OpenActionMenu(0, right, top, bottom, items.map(({run,...item}) => item))
      if (index !== -2) { items[index]?.run(); return }
    } catch { /* Fall back to the same commands in the WebView. */ }
  }
  menuVisible.value = true
}
function choose(index: number) {
  menuVisible.value = false
  actions.value[index]?.run()
}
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
      <button v-if="displayed>=20" class="templates" :data-appearance="settings.editorAppearance" type="button" title="导言区模板" aria-label="导言区模板"
        aria-haspopup="menu" ref="anchor" @click="showPreambles">
        <svg viewBox="0 0 16 16" width="14" height="14" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round">
          <path d="M2 4h12M2 8h12M2 12h7"/>
        </svg>
      </button>
    </div>
    <ActionMenu v-if="menuVisible && anchor" :anchor="anchor" :items="actions"
      @choose="choose" @close="menuVisible=false"/>
    <div class="handle" role="separator" tabindex="0" aria-label="导言区高度"
      :aria-valuenow="displayed" :aria-valuemax="limit" aria-valuemin="0"
      title="拖动调整导言区，双击展开或收起"
      @pointerdown="start" @pointermove="drag" @pointerup="finish"
      @pointercancel="finish" @lostpointercapture="finish" @dblclick="toggle"
      @keydown.enter.prevent="toggle" @keydown.space.prevent="toggle"
      @keydown.down.prevent="resize(displayed+24)" @keydown.up.prevent="resize(displayed-24)" />
    <TextPane :settings="settings" ref="body" :preamble="preamble" v-model="source" class="body" label="公式正文" :syntax="syntax" autofocus />
  </section>
</template>

<style scoped>
.editor { min-height: 0; display: flex; flex-direction: column; }
.templates { position:absolute; top:1px; left:1px; width:20px; height:18px; min-width:0; min-height:0; padding:0;
  display:grid; place-items:center; color:var(--muted); background:transparent; border:none; box-shadow:none; }
.templates[data-appearance='light'] { color:#575553; }
.templates[data-appearance='dark'] { color:#aaa7a4; }
.templates:hover { background:color-mix(in srgb, currentColor 12%, transparent); }
.preamble:has(.templates) :deep(.cm-lineNumbers .cm-gutterElement) { padding-left:21px; }
.preamble {
  position:relative; flex: none; overflow: hidden; height: var(--preamble-height);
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

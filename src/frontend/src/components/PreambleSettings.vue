<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { DesktopService, type Preamble, type Settings } from '../bridge'
import { freeName, nameProblem } from '../preambles'
import SelectMenu from './SelectMenu.vue'
import TextPane from './TextPane.vue'
import WarningDialog from './WarningDialog.vue'

const props = defineProps<{ settings: Settings; saving: boolean; windows: boolean }>()
const emit = defineEmits<{ save: [settings: Settings] }>()
const entries = ref<Preamble[]>([])
const selected = ref(0)
const preferred = ref<Preamble>()
const field = ref<HTMLInputElement>()
const list = ref<HTMLElement>()
const confirm = ref<'delete' | 'reset'>()
function revert() {
  entries.value = props.settings.preambles!.map(p => ({ ...p }))
  selected.value = props.settings.defaultPreambleIndex
  preferred.value = entries.value[selected.value]
}
revert()
const current = computed(() => entries.value[selected.value])
const choices = computed(() => entries.value.map((e,i) => ({ label:e.name || '未命名', value:String(i) })))
const defaultIndex = computed(() => entries.value.indexOf(preferred.value!))
const problem = computed(() => nameProblem(entries.value))
const dirty = computed(() => defaultIndex.value !== props.settings.defaultPreambleIndex ||
  entries.value.length !== props.settings.preambles!.length || entries.value.some((p,i) =>
    p.name !== props.settings.preambles![i].name || p.source !== props.settings.preambles![i].source))

async function add(source: string, base = '新导言区') {
  entries.value.push({ name: freeName(entries.value, base), source })
  selected.value = entries.value.length - 1
  await nextTick()
  list.value?.lastElementChild?.scrollIntoView({ block:'nearest' })
  field.value?.select()
}
function move(delta: number) {
  const target = selected.value + delta
  const [item] = entries.value.splice(selected.value, 1)
  entries.value.splice(target, 0, item)
  selected.value = target
  void nextTick(() => list.value?.children[target]?.scrollIntoView({ block:'nearest' }))
}
async function apply() {
  const action = confirm.value
  confirm.value = undefined
  if (action === 'delete' && entries.value.length > 1) {
    const [removed] = entries.value.splice(selected.value, 1)
    selected.value = Math.min(selected.value, entries.value.length - 1)
    if (removed === preferred.value) preferred.value = current.value
  } else if (action === 'reset') {
    const item = current.value
    item.source = (await DesktopService.DefaultSettings()).preambles![0].source
  }
}
function save() {
  if (problem.value || !dirty.value || props.saving) return
  for (const p of entries.value) p.name = p.name.trim()
  emit('save', { ...props.settings, preambles: entries.value.map(p => ({...p})), defaultPreambleIndex: defaultIndex.value })
}
defineExpose({ add })
</script>

<template>
  <h2>导言区</h2>
  <div class="collection">
    <div class="sidebar preamble-list">
      <div class="entries" ref="list" role="group" aria-label="导言区列表">
        <button v-for="(p,i) in entries" :key="i" :aria-pressed="selected===i" :title="p.name" @click="selected=i">
          <span>{{ p.name || '未命名' }}</span><span v-if="i===defaultIndex" aria-label="默认">✓</span>
        </button>
      </div>
      <div class="tools">
        <button title="新建导言区" aria-label="新建导言区" @click="add('')">＋</button>
        <button title="删除导言区" aria-label="删除导言区" :disabled="entries.length===1" @click="confirm='delete'">−</button>
        <button title="复制导言区" aria-label="复制导言区" @click="add(current.source, current.name.trim()+' 副本')">
          <svg viewBox="0 0 20 20" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.4">
            <rect x="7" y="7" width="10" height="11" rx="2"/><path d="M5 13H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h6a2 2 0 0 1 2 2v1"/>
          </svg>
        </button>
        <button title="上移" aria-label="上移" :disabled="!selected" @click="move(-1)">↑</button>
        <button title="下移" aria-label="下移" :disabled="selected===entries.length-1" @click="move(1)">↓</button>
      </div>
    </div>
    <div class="detail">
      <input type="text" v-model="current.name" ref="field" spellcheck="false" aria-label="导言区名称" placeholder="名称" @keydown.enter.prevent="save">
      <TextPane :key="selected" v-model="current.source" :settings="settings" label="导言区源码"/>
    </div>
  </div>
  <div class="setting-row default">
    <span>新建公式使用</span>
    <SelectMenu :model-value="String(defaultIndex)" :options="choices" aria-label="默认导言区"
      @update:model-value="preferred=entries[Number($event)]" />
  </div>
  <div class="actions">
    <button @click="confirm='reset'">恢复出厂内容…</button>
    <span role="status" class="error">{{ problem }}</span>
    <button v-if="dirty" :disabled="saving" @click="revert">撤销更改</button>
    <button class="primary" :disabled="!!problem || !dirty || saving" @click="save">保存</button>
  </div>
  <WarningDialog v-if="confirm" :platform="windows?'windows':'darwin'"
    :title="confirm==='delete'?'删除这套导言区？':'恢复出厂内容？'"
    :message="confirm==='delete'?'保存后将从模板列表移除，已打开的公式不变。':'将替换所选导言区的源码，保留名称。'"
    :target="current.name" :confirm-label="confirm==='delete'?'删除':'恢复'" @confirm="apply" @cancel="confirm=undefined"/>
</template>

<style scoped>
.collection { display:grid; grid-template-columns:minmax(134px, 26%) minmax(0,1fr); gap:12px; height:260px; }
.sidebar, .detail { display:flex; flex-direction:column; min-height:0; }
.sidebar { background:var(--input); border:1px solid var(--border); border-radius:7px; }
.entries, .detail .text-pane { flex:1; min-height:0; }
.entries { overflow:auto; padding:4px; }
.sidebar button { background:transparent; display:flex; align-items:center; padding:0; border:0; box-shadow:none; }
.entries button { width:100%; padding:5px 7px; gap:4px; justify-content:space-between; }
.entries button span:first-child { white-space:nowrap; overflow:hidden; text-overflow:ellipsis; }
.entries button[aria-pressed=true] { background:var(--accent); color:var(--accent-fg,#fff); }
.sidebar button:hover:not(:disabled,[aria-pressed=true]) { background:var(--control); }
.tools { border-top:1px solid var(--divider); padding:2px; display:flex; }
.tools button { justify-content:center; flex:1; height:24px; min-width:0; font-size:15px; }
.detail { gap:8px; }
.settings-scroll .detail input[type=text] { width:100%; min-width:0; text-align:left; background:var(--input); border-color:var(--border); }
.default { padding:12px 0; }
.default :deep(select), .default :deep(.select-trigger) { max-width:60%; }
.actions { display:flex; align-items:center; gap:8px; flex-wrap:wrap; }
.actions span { flex:1; font-size:12px; color:var(--error-text); }
</style>

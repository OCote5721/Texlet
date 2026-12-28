<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { binding, formatShortcut, primaryShortcut, recordedShortcut, shortcuts, type Shortcut, type Overrides } from '../shortcuts'
import { Events } from '@wailsio/runtime'
import { DesktopService } from '../bridge'

const props = defineProps<{ changes: Overrides; windows: boolean; saving: boolean; active: boolean }>()
const emit = defineEmits<{ save: [overrides: Overrides] }>()
const sections = { formula: '公式', preview: '文件与预览', editor: '编辑', window: '窗口' }
const groups = computed(() => Object.entries(sections).map(([id, group]) => ({
  group, items: shortcuts.filter(item => item.group === id && (!item.mac || !props.windows)),
})))
const editing = ref<Shortcut>()
const choice = ref('')
const error = ref('')
const ready = ref(false)
const changed = computed(() => Object.keys(props.changes ?? {}).length > 0)
const canSave = computed(() => ready.value && !!choice.value && !error.value && !props.saving)
let session = 0
let pending = Promise.resolve()

// Serialize start/stop requests so a delayed stop cannot cancel the next recording.
function listen(token: number) {
  pending = pending.then(async () => {
    const ok = await DesktopService.RecordShortcut(token).catch(() => false)
    if (!token || token !== session || !editing.value) return
    ready.value = ok
    if (!ok) error.value = '无法录入快捷键，请取消后重试'
  })
}
function edit(item: Shortcut) {
  editing.value = item
  choice.value = error.value = ''
  ready.value = props.windows
  session++
  if (!props.windows) listen(session)
}
function cancel() {
  if (!editing.value) return
  editing.value = undefined
  ready.value = false
  if (!props.windows) listen(0)
}
function commit() {
  const item = editing.value
  if (!item || !canSave.value) return
  const next = { ...props.changes }
  if (choice.value === item.key) delete next[item.id]
  else next[item.id] = choice.value
  cancel()
  emit('save', next)
}
function record(key: string, shift: boolean) {
  if (!editing.value || !ready.value) return
  const result = recordedShortcut(editing.value.id, key, shift, !props.windows, props.changes)
  choice.value = result.key
  error.value = result.error
}
function keydown(e: KeyboardEvent) {
  if (!editing.value) return
  const primary = primaryShortcut(e, !props.windows)
  e.preventDefault()
  e.stopImmediatePropagation()
  if (e.repeat || e.isComposing || ['Meta','Control','Alt','Shift'].includes(e.key)) return
  if (e.key === 'Escape' || e.key === 'Tab') return cancel()
  if (e.key === 'Enter' && !e.metaKey && !e.ctrlKey && !e.altKey && !e.shiftKey) return commit()
  record(primary ? e.key : '', e.shiftKey)
}
function outside(e: PointerEvent) {
  if (editing.value && !(e.target as Element).closest('.picker')) cancel()
}
const off = Events.On('settings:shortcut', e => {
  if (e.data.session === session) record(e.data.key, e.data.shift)
})
// Re-selecting the current AppKit toolbar item also stops its local monitor.
const offSelect = Events.On('settings:select', cancel)
const offOpen = Events.On('settings:open', cancel)
watch(() => props.active, cancel)
watch(editing, (item, _, cleanup) => {
  if (!item) return
  window.addEventListener('keydown', keydown, true)
  window.addEventListener('blur', cancel)
  window.addEventListener('pointerdown', outside, true)
  cleanup(() => {
    window.removeEventListener('keydown', keydown, true)
    window.removeEventListener('blur', cancel)
    window.removeEventListener('pointerdown', outside, true)
  })
}, { flush: 'sync' })
onUnmounted(() => {
  cancel()
  off()
  offSelect()
  offOpen()
})
</script>

<template>
  <div class="shortcuts">
    <div class="heading">
      <h2>快捷键</h2>
      <button :disabled="saving || !changed" @click="cancel(); emit('save', {})">恢复默认快捷键</button>
    </div>
    <div class="list" tabindex="0" aria-label="快捷键列表">
      <template v-for="section in groups" :key="section.group">
        <h3>{{ section.group }}</h3>
        <div class="settings-group">
          <div class="setting-row" v-for="item in section.items" :key="item.id">
            <span>{{ item.label }}</span>
            <div v-if="editing?.id===item.id" class="picker">
              <kbd class="recording" role="status">{{ choice ? formatShortcut(choice, !windows) : ready ? '请按快捷键…' : '准备中…' }}</kbd>
              <button @click="cancel">取消</button>
              <button class="primary" :disabled="!canSave" @click="commit">完成</button>
              <span v-if="error" role="alert">{{ error }}</span>
            </div>
            <button v-else-if="item.editable" class="key" :disabled="saving"
              :aria-label="'修改' + item.label + '快捷键 ' + formatShortcut(binding(item, changes), !windows)"
              @click="edit(item)">{{ formatShortcut(binding(item, changes), !windows) }}</button>
            <kbd v-else>{{ formatShortcut(item.key, !windows) }}</kbd>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>

<style scoped>
.heading, .picker { display:flex; align-items:center; gap:6px; }
.heading { justify-content:space-between; padding:10px 4px 2px 10px; }
.heading h2:first-of-type { margin:0; }
.list { max-height: 424px; overflow: auto; padding:0 4px 4px 0; }
h3 { margin:16px 10px 6px; font-weight:500; font-size:12px; color:var(--muted); }
.setting-row { flex-wrap:wrap; gap:6px; min-height:34px; padding-block:5px; }
kbd, .key { min-width:74px; text-align:center; font:500 12px system-ui; }
kbd { color:var(--muted); }
.picker { justify-content:flex-end; flex-wrap:wrap; margin-left:auto; }
.recording { padding:3px 8px; background:var(--input); border:1px solid var(--accent); color:var(--text); border-radius:5px; }
.picker [role=alert] { color:var(--error-text); flex-basis:100%; font-size:12px; text-align:right; }
</style>

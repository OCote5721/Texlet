<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { binding, formatShortcut, primaryShortcut, shortcutLetter, rebind, recordedShortcut, shortcuts, type Shortcut, type Overrides } from '../shortcuts'
import { Events } from '@wailsio/runtime'
import { DesktopService } from '../bridge'
import WarningDialog from './WarningDialog.vue'

const props = defineProps<{ changes: Overrides; windows: boolean; saving: boolean; active: boolean }>()
const emit = defineEmits<{ save: [overrides: Overrides] }>()
const sections = { formula: '公式', preview: '文件与预览', copyFormat: '复制为', saveFormat: '导出为', editor: '编辑', window: '窗口' }
const groups = computed(() => Object.entries(sections).map(([id, group]) => ({
  group, items: shortcuts.filter(item => item.group === id && (!item.mac || !props.windows)),
})).filter(section => section.items.length))
const editing = ref<Shortcut>()
const choice = ref('')
const error = ref('')
const ready = ref(false)
const confirmingReset = ref(false)
const changed = computed(() => Object.keys(props.changes ?? {}).length > 0)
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
  if (editing.value?.id === item.id) return cancel()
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
function save(item: Shortcut, key: string) {
  if (props.saving) return
  cancel()
  if (key !== binding(item, props.changes)) emit('save', rebind(item, key, props.changes))
}
function record(key: string, shift: boolean, option: boolean) {
  const item = editing.value
  if (!item || !ready.value) return
  const result = recordedShortcut(item.id, key, shift, !props.windows, props.changes, option)
  if (!result.error) return save(item, result.key)
  choice.value = result.key
  error.value = result.error
}
function caption(item: Shortcut) {
  if (editing.value?.id !== item.id) return formatShortcut(binding(item, props.changes), !props.windows)
  if (choice.value) return formatShortcut(choice.value, !props.windows)
  return ready.value ? '请按快捷键…' : '准备中…'
}
function keydown(e: KeyboardEvent) {
  if (!editing.value) return
  const primary = primaryShortcut(e, !props.windows, true)
  e.preventDefault()
  e.stopImmediatePropagation()
  if (e.repeat || e.isComposing || ['Meta','Control','Alt','Shift'].includes(e.key)) return
  if (e.key === 'Escape' || e.key === 'Tab') return cancel()
  if ((e.key === 'Backspace' || e.key === 'Delete') && !e.metaKey && !e.ctrlKey && !e.altKey && !e.shiftKey) {
    return save(editing.value, '')
  }
  record(primary ? shortcutLetter(e) : '', e.shiftKey, e.altKey)
}
function outside(e: PointerEvent) {
  if (editing.value && !(e.target as Element).closest('.picker')) cancel()
}
const off = Events.On('settings:shortcut', e => {
  if (e.data.session === session) record(e.data.key, e.data.shift, e.data.option)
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
      <button :disabled="saving || !changed" @click="cancel(); confirmingReset = true">恢复默认快捷键…</button>
    </div>
    <div class="list scroll-pane" tabindex="0" aria-label="快捷键列表">
      <template v-for="section in groups" :key="section.group">
        <h3>{{ section.group }}</h3>
        <div class="settings-group">
          <div class="setting-row" v-for="item in section.items" :key="item.id">
            <span>{{ item.label }}</span>
            <div v-if="item.editable" class="picker">
              <span v-if="editing?.id===item.id" class="hint" :class="{ error }" :title="error"
                :role="error ? 'alert' : 'status'">{{ error || 'Esc 取消' }}</span>
              <button v-if="binding(item, changes)" class="clear" :disabled="saving"
                :aria-label="'清除' + item.label + '快捷键'" title="清除快捷键（Delete）"
                @click="save(item, '')">
                <svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true">
                  <path d="M4 4l8 8M12 4l-8 8" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/>
                </svg>
              </button>
              <button class="key" :class="{ recording: editing?.id===item.id, empty: !binding(item, changes) }"
                :aria-invalid="editing?.id===item.id && !!error" :disabled="saving"
                :aria-label="'修改' + item.label + '快捷键 ' + caption(item)"
                :title="editing?.id===item.id ? '按组合键保存，Delete 清除，Esc 取消' : '点击录入快捷键'"
                @click="edit(item)">{{ caption(item) }}</button>
            </div>
            <kbd v-else>{{ formatShortcut(item.key, !windows) }}</kbd>
          </div>
        </div>
      </template>
    </div>
    <WarningDialog v-if="confirmingReset" :platform="windows ? 'windows' : 'darwin'"
      title="恢复默认快捷键？" message="自定义组合将被替换，已清除的快捷键也会恢复。"
      confirm-label="恢复默认" @cancel="confirmingReset = false"
      @confirm="confirmingReset = false; emit('save', {})" />
  </div>
</template>

<style scoped>
.heading, .picker { display:flex; align-items:center; gap:6px; }
.heading { justify-content:space-between; padding:10px 4px 2px 10px; }
.heading h2:first-of-type { margin:0; }
.list { max-height: 424px; padding:0 4px 4px 0; }
h3 { margin:16px 10px 6px; font-weight:500; font-size:12px; color:var(--muted); }
.setting-row { gap:8px; min-height:34px; padding-block:5px; }
.setting-row > span { flex:none; }
.picker { min-width:0; justify-content:flex-end; }
.hint { font-size:12px; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
.hint:not(.error), kbd, .key.empty:not(.recording) { color:var(--muted); }
kbd, .key { flex:none; width:88px; text-align:center; font:500 12px system-ui; }
.key { height:24px; padding:0 4px; }
[data-platform='windows'] :is(kbd, .key) { width:132px; }
.shortcuts .key.recording { background:var(--input); border-color:var(--accent); outline:none; }
.shortcuts .key[aria-invalid=true] { border-color:var(--error-text); }
.shortcuts .picker .clear {
  display:grid; place-items:center; min-width:22px; min-height:22px; padding:0; background:transparent;
  border:0; color:var(--muted); box-shadow:none;
}
.shortcuts .picker .clear:hover { background:var(--hover); color:var(--text); }
@media (hover:hover) {
  .setting-row:not(:hover, :focus-within) .clear:not(:has(+ .recording)) { opacity:0; pointer-events:none; }
}
</style>

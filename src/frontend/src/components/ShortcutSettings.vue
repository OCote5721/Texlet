<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { binding, conflict, formatShortcut, shortcuts, type Shortcut, type Overrides } from '../shortcuts'
import SelectMenu from './SelectMenu.vue'

const props = defineProps<{ changes: Overrides; windows: boolean; saving: boolean; active: boolean }>()
const emit = defineEmits<{ save: [overrides: Overrides] }>()
const sections = { formula: '公式', preview: '文件与预览', editor: '编辑', window: '窗口' }
const groups = computed(() => Object.entries(sections).map(([id, group]) => ({
  group, items: shortcuts.filter(item => item.group === id && (!item.mac || !props.windows)),
})))
const editing = ref<Shortcut>()
const shift = ref(false)
const letter = ref('')
const modifiers = computed(() => [
  { value: false, label: props.windows ? 'Ctrl' : '⌘' },
  { value: true, label: props.windows ? 'Ctrl+Shift' : '⌘⇧' },
])
const letters = [...'abcdefghijklmnopqrstuvwxyz'].map(value => ({ value, label: value.toUpperCase() }))
const choice = computed(() => (shift.value ? 'shift+' : '') + letter.value)
const taken = computed(() => editing.value && conflict(editing.value.id, choice.value, props.changes))
const changed = computed(() => Object.keys(props.changes ?? {}).length > 0)
function edit(item: Shortcut) {
  const value = binding(item, props.changes)
  shift.value = value.startsWith('shift+')
  letter.value = value.slice(-1)
  editing.value = item
}
function commit() {
  const item = editing.value
  if (!item || taken.value || props.saving) return
  const next = { ...props.changes }
  if (choice.value === item.key) delete next[item.id]
  else next[item.id] = choice.value
  editing.value = undefined
  emit('save', next)
}
watch(() => props.active, () => { editing.value = undefined })
</script>

<template>
  <div class="shortcuts" @keydown.esc="editing=undefined">
    <div class="heading">
      <h2>快捷键</h2>
      <button :disabled="saving || !changed" @click="editing=undefined; emit('save', {})">恢复默认快捷键</button>
    </div>
    <div class="list" tabindex="0" aria-label="快捷键列表">
      <template v-for="section in groups" :key="section.group">
        <h3>{{ section.group }}</h3>
        <div class="settings-group">
          <div class="setting-row" v-for="item in section.items" :key="item.id">
            <span>{{ item.label }}</span>
            <div v-if="editing?.id===item.id" class="picker">
              <SelectMenu v-model="shift" :options="modifiers" aria-label="修饰键"/>
              <SelectMenu v-model="letter" :options="letters" aria-label="字母键"/>
              <button @click="editing=undefined">取消</button>
              <button class="primary" :disabled="saving || !!taken" @click="commit">完成</button>
              <span v-if="taken" role="alert">已用于「{{ taken }}」</span>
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
.picker [role=alert] { color:var(--danger); flex-basis:100%; font-size:12px; text-align:right; }
</style>

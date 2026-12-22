<script setup lang="ts">
import { reactive, watch } from 'vue'
import { DesktopService as desktop, type Settings, type ToolStatus } from '../bridge'
import PathLabel from './PathLabel.vue'

const props = defineProps<{ active: boolean; settings: Settings; saving: boolean }>()
const emit = defineEmits<{ save: [value: Settings] }>()
const tools = [
  { key: 'xelatexPath', label: 'XeLaTeX' },
  { key: 'ghostscriptPath', label: 'Ghostscript' },
] as const
type Key = typeof tools[number]['key']
const status = reactive<Partial<Record<Key,ToolStatus>>>({})
const paths = reactive({ xelatexPath: props.settings.xelatexPath, ghostscriptPath: props.settings.ghostscriptPath })

async function check(key: Key) {
  const path = paths[key]
  delete status[key]
  try {
    const result = await desktop.CheckTool(key, path)
    if (path === paths[key]) status[key] = result
  } catch (e) {
    if (path === paths[key]) status[key] = { path: '', error: String(e) }
  }
}

for (const { key } of tools) {
  watch(() => props.settings[key], (value, previous) => {
    if (paths[key] === previous) paths[key] = value
  })
  watch([() => paths[key], () => props.active], () => {
    if (props.active) void check(key)
  }, { immediate: true })
}

async function choose(key: Key) {
  try {
    const path = await desktop.ChooseTool()
    if (path) paths[key] = path
  } catch (e) { status[key] = { path: '', error: '请手动填写完整路径 · ' + String(e) } }
}
</script>

<template>
  <h2>本机工具</h2>
  <div class="settings-group">
    <div v-for="{ key, label } in tools" :key="key" class="setting-row tool">
      <div class="path">
        <label :for="key">{{ label }}</label>
        <input :id="key" v-model.trim="paths[key]" :disabled="saving" spellcheck="false" placeholder="自动探测">
        <button :disabled="saving" @click="choose(key)">选择…</button>
        <button :disabled="saving || !paths[key]" @click="paths[key]=''">自动</button>
      </div>
      <div class="details subtle" role="status">
        <span v-if="status[key]?.error" class="error">{{ status[key]?.error }}</span>
        <PathLabel v-else-if="status[key]?.path" :path="status[key]!.path" />
        <span v-else>正在探测…</span>
      </div>
    </div>
  </div>
  <div class="setting-row actions">
    <button @click="tools.forEach(t => check(t.key))">重新探测</button>
    <button :disabled="saving || tools.every(t => paths[t.key]===settings[t.key]) ||
      tools.some(t => paths[t.key] && !status[t.key]?.path)"
      @click="emit('save', { ...settings, ...paths })">保存路径</button>
  </div>
  <p class="subtle">留空自动探测，保存后下次编译生效。仅编译可信源码，当前未启用系统沙盒。</p>
</template>

<style scoped>
.tool { display: block; padding-block: 9px; }
.path { display: flex; align-items: center; gap: 6px; }
.path label { flex: none; min-width: 78px; }
.path button { flex: none; padding-inline: 8px; }
.path input { flex: 1; font-size: 12px; }
.details { margin-top: 4px; font-size: 11px; overflow-wrap: anywhere; }
.actions { padding-inline: 0; }
</style>

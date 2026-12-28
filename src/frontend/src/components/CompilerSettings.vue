<script setup lang="ts">
import { reactive, watch } from 'vue'
import { DesktopService, type Settings } from '../bridge'

const props = defineProps<{ active: boolean; settings: Settings; saving: boolean }>()
const emit = defineEmits<{ save: [value: Settings] }>()
const tools = reactive([
  { key: 'xelatexPath' as const, label: 'XeLaTeX', text: '', error: '', ticket: 0 },
  { key: 'ghostscriptPath' as const, label: 'Ghostscript', text: '', error: '', ticket: 0 },
])
type Tool = typeof tools[number]

async function check(tool: Tool, path: string) {
  const ticket = ++tool.ticket
  tool.error = ''
  try {
    const result = await DesktopService.CheckTool(tool.key, path)
    if (ticket !== tool.ticket) return false
    if (!result.path || result.error) {
      tool.error = path ? '路径无效，请选择可执行文件' : '未找到 ' + tool.label + '，请手动选择'
      tool.text = path
      return false
    }
    tool.text = result.path
    return true
  } catch (e) {
    if (ticket === tool.ticket) tool.error = String(e)
    return false
  }
}

for (const tool of tools) {
  watch([() => props.active, () => props.settings[tool.key]], () => {
    if (props.active) {
      tool.text = props.settings[tool.key]
      void check(tool, tool.text)
    }
  }, { immediate: true })
}

async function commit(tool: Tool, path: string) {
  tool.text = path
  if (await check(tool, path) && path !== props.settings[tool.key]) {
    emit('save', { ...props.settings, [tool.key]: path })
  }
}
async function choose(tool: Tool) {
  try {
    const path = await DesktopService.ChooseTool()
    if (path) await commit(tool, path)
  } catch (e) { tool.error = '请选择文件或输入完整路径' }
}
async function detect() {
  const found = await Promise.all(tools.map(async tool => {
    const previous = props.settings[tool.key]
    if (await check(tool, '')) return tool.key
    if (previous && tool.error) {
      tool.text = previous
      tool.error = '自动探测失败，保留已保存的路径'
    }
  }))
  const next = { ...props.settings }
  for (const key of found) if (key) next[key] = ''
  if (tools.some(t => next[t.key] !== props.settings[t.key])) emit('save', next)
}
</script>

<template>
  <h2>编译工具</h2>
  <div class="settings-group">
    <div v-for="tool in tools" :key="tool.key" class="setting-row tool">
      <label :for="tool.key">{{ tool.label }}</label>
      <input :id="tool.key" v-model="tool.text" :title="tool.text" spellcheck="false" :disabled="saving"
        :aria-invalid="!!tool.error" @input="tool.ticket++; tool.error=''"
        @change="commit(tool, tool.text.trim())"
        @keydown.enter.prevent="($event.target as HTMLInputElement).blur()"
        @keydown.esc.prevent="check(tool, settings[tool.key])">
      <button :disabled="saving" :aria-label="'选择 ' + tool.label" @click="choose(tool)">选择…</button>
      <span v-if="tool.error" role="alert">{{ tool.error }}</span>
    </div>
  </div>
  <div class="reset-section">
    <button :disabled="saving" @click="detect" title="用探测结果替换手动路径">重新自动探测</button>
  </div>
</template>

<style scoped>
.tool { display:grid; grid-template-columns:84px minmax(0,1fr) auto; gap:5px 9px; padding:9px 12px; }
.tool label { text-align:right; }
.settings-scroll .tool input:not([type='checkbox']) { width:100%; min-width:0; font-size:12px;
  text-align:left; background:var(--input); border-color:var(--border); text-overflow:ellipsis; }
.tool span { grid-column:2/-1; font-size:12px; }
.tool span, .tool input[aria-invalid=true] { color:var(--error-text); }
</style>

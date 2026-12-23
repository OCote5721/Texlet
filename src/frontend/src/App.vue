<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, provide, ref } from 'vue'
import { Events, Window } from '@wailsio/runtime'
import { DesktopService as desktop, type Product, type Settings, type CompileRequest } from './bridge'
import { useFluentSettings } from './fluent/settingsFluent'
import WindowsCaption from './components/WindowsCaption.vue'
import WarningDialog from './components/WarningDialog.vue'
import WorkspaceView from './views/WorkspaceView.vue'
import SettingsView from './views/SettingsView.vue'
import './fluent/windows-winui3.css'
import './fluent/settings-fluent.css'
import './shell.css'

const query = new URLSearchParams(location.search)
const isSettings = query.has('settings')
const editorNumber = query.get('editor') ?? '1'
const platform = ref('')
provide('platform', platform)
const app = ref<Product>()
const imported = ref<CompileRequest | null>(null)
const prefs = ref<Settings>()
const section = ref('常规')
const error = ref('')
const saving = ref(false)
const reset = ref(false)
const settingsGeneration = ref(0)
const mica = ref(false)
const shell = ref<HTMLElement>()
const workspace = ref<InstanceType<typeof WorkspaceView>>()
const windows = computed(() => platform.value === 'windows')
const { useFluent } = useFluentSettings(() => platform.value, () => prefs.value?.theme ?? 'system', shell)
const systemTheme = matchMedia('(prefers-color-scheme: dark)')

async function syncChrome() {
  try {
    await desktop.SyncAppearance()
    if (windows.value) mica.value = await desktop.MicaEnabled()
  } catch (e) { error.value = String(e) }
}

async function save(next?: Settings) {
  if (saving.value) return
  reset.value = false
  saving.value = true
  try {
    const value = next ?? await desktop.DefaultSettings()
    await desktop.SaveSettings(value)
    prefs.value = value
    if (!next) settingsGeneration.value++
    error.value = ''
  } catch (e) { error.value = '保存失败 · ' + String(e) }
  finally { saving.value = false }
}

function keyboard(e: KeyboardEvent) {
  if (e.isComposing || e.defaultPrevented || reset.value) return
  if (platform.value === 'darwin' || !e.ctrlKey || e.metaKey || e.altKey || e.shiftKey) return
  if (e.key.toLowerCase() === 'n') {
    e.preventDefault()
    if (!e.repeat) void desktop.NewEditor()
  } else if (e.key.toLowerCase() === 'w') {
    e.preventDefault()
    if (!e.repeat) void Window.Close()
  } else if (e.key === ',') {
    e.preventDefault()
    void desktop.OpenSettings(false)
  }
}

// A native menu action can arrive while the initial settings call is pending.
const pendingCommands: string[] = []
const offCommand = Events.On('workspace:command', e => {
  if (isSettings) return
  if (workspace.value) workspace.value.command(e.data)
  else pendingCommands.push(e.data)
})
const offSettings = Events.On('settings:changed', e => {
  prefs.value = e.data as Settings
})
const offOpen = Events.On('settings:open', e => {
  if (!isSettings) return
  if (e.data === true) section.value = '关于'
  else if (section.value === '关于') section.value = '常规'
})

onMounted(async () => {
  window.addEventListener('keydown', keyboard)
  systemTheme.addEventListener('change', syncChrome)
  try {
    const [info, state, os, warning, draft] = await Promise.all([
      desktop.Product(), desktop.Settings(), desktop.Platform(), desktop.StartupWarning(),
      isSettings ? null : desktop.TakeImportedDraft()
    ])
    document.title = isSettings ? '设置' : info.name + '-' + editorNumber
    platform.value = os
    imported.value = draft
    prefs.value = state
    app.value = info
    error.value = warning
    await nextTick()
    for (const action of pendingCommands.splice(0)) workspace.value?.command(action)
    await syncChrome()
  } catch (e) { error.value = String(e) }
})
onUnmounted(() => {
  offCommand()
  offSettings()
  offOpen()
  window.removeEventListener('keydown', keyboard)
  systemTheme.removeEventListener('change', syncChrome)
})
</script>

<template>
  <div ref="shell" class="app-shell" :data-theme="prefs?.theme ?? 'system'" :data-platform="platform" :data-mica="mica || undefined">
    <WindowsCaption v-if="windows && !isSettings && app" :title="app.name + '-' + editorNumber" />
    <div v-if="error" role="alert" class="alert">{{ error }}</div>
    <template v-if="app && prefs">
      <main v-if="isSettings" class="workspace">
        <SettingsView :key="settingsGeneration" v-model:section="section" :app="app" :settings="prefs" :saving="saving"
          visible :windows="windows" :fluent="useFluent" @save="save" @reset="reset=true"/>
      </main>
      <WorkspaceView v-else ref="workspace" :imported="imported" :initial="prefs" :sample="editorNumber === '1'" />
    </template>
    <WarningDialog v-if="reset" :platform="platform" title="恢复默认设置？"
      message="公式默认值、外观、默认导言区、编译路径和导出偏好将恢复为初始值。已打开的公式保持不变。"
      confirm-label="恢复" @cancel="reset=false" @confirm="save()"/>
  </div>
</template>

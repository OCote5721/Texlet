<script setup lang="ts">
import { computed, onMounted, onUnmounted, provide, ref } from 'vue'
import { Events } from '@wailsio/runtime'
import { DesktopService as desktop, type Product, type Settings } from './bridge'
import { useFluentSettings } from './fluent/settingsFluent'
import WarningDialog from './components/WarningDialog.vue'
import WorkspaceView from './views/WorkspaceView.vue'
import SettingsView from './views/SettingsView.vue'
import './fluent/windows-winui3.css'
import './fluent/settings-fluent.css'
import './shell.css'

const isSettings = new URLSearchParams(location.search).has('settings')
const platform = ref('')
provide('platform', platform)
const app = ref<Product>()
const prefs = ref<Settings>()
const section = ref('外观')
const error = ref('')
const saving = ref(false)
const reset = ref(false)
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
    error.value = ''
  } catch (e) { error.value = '保存失败 · ' + String(e) }
  finally { saving.value = false }
}

function keyboard(e: KeyboardEvent) {
  if (e.isComposing || e.defaultPrevented || reset.value) return
  if (platform.value !== 'darwin' && e.ctrlKey && !e.metaKey && e.key === ',' && !e.altKey && !e.shiftKey) {
    e.preventDefault()
    void desktop.OpenSettings(false)
  }
}

const offCommand = Events.On('workspace:command', e => workspace.value?.command(e.data))
const offSettings = Events.On('settings:changed', e => {
  prefs.value = e.data as Settings
  if (!isSettings) void syncChrome()
})
const offOpen = Events.On('settings:open', e => {
  if (!isSettings) return
  if (e.data === true) section.value = '关于'
  else if (section.value === '关于') section.value = '外观'
})

onMounted(async () => {
  window.addEventListener('keydown', keyboard)
  systemTheme.addEventListener('change', syncChrome)
  try {
    const [info, state, os, warning] = await Promise.all([
      desktop.Product(), desktop.Settings(), desktop.Platform(), desktop.StartupWarning()
    ])
    document.title = isSettings ? '设置' : info.name
    platform.value = os
    prefs.value = state
    app.value = info
    error.value = warning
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
    <div v-if="error" role="alert" class="alert">{{ error }}</div>
    <template v-if="app && prefs">
      <main v-if="isSettings" class="workspace">
        <SettingsView v-model:section="section" :app="app" :settings="prefs" :saving="saving"
          visible :windows="windows" :fluent="useFluent" @save="save" @reset="reset=true"/>
      </main>
      <WorkspaceView v-else ref="workspace" />
    </template>
    <WarningDialog v-if="reset" :platform="platform" title="恢复默认设置？"
      message="外观和导出偏好将恢复为初始值，主窗口大小保持不变。"
      confirm-label="恢复" @cancel="reset=false" @confirm="save()"/>
  </div>
</template>

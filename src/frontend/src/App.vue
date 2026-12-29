<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, provide, ref } from 'vue'
import { Events, Window } from '@wailsio/runtime'
import { DesktopService as desktop, type Product, type Settings, type CompileRequest } from './bridge'
import { useFluentSettings } from './fluent/settingsFluent'
import WindowsCaption from './components/WindowsCaption.vue'
import WarningDialog from './components/WarningDialog.vue'
import WorkspaceView from './views/WorkspaceView.vue'
import HistoryView from './views/HistoryView.vue'
import SettingsView from './views/SettingsView.vue'
import './fluent/windows-winui3.css'
import './fluent/settings-fluent.css'
import './shell.css'

const query = new URLSearchParams(location.search)
const isSettings = query.has('settings')
const isHistory = query.has('history')
const isEditor = !isSettings && !isHistory
const seed = ref<CompileRequest | null>(null)
const editorNumber = query.get('editor') ?? '1'
const platform = ref('')
provide('platform', platform)
const app = ref<Product>()
const prefs = ref<Settings>()
const section = ref('常规')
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
    const value = next ?? {
      ...await desktop.DefaultSettings(), preambles: prefs.value!.preambles,
      defaultPreambleIndex: prefs.value!.defaultPreambleIndex,
    }
    await desktop.SaveSettings(value)
    prefs.value = value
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
  if (!isEditor) return
  if (workspace.value) workspace.value.command(e.data)
  else pendingCommands.push(e.data)
})
const offHistoryError = Events.On('history:error', event => {
  if (isEditor) workspace.value?.historyError(String(event.data))
  else error.value = String(event.data)
})
// Temporary overrides belong to one editor. Changing the global default resets them.
const temporaryCompletion = ref<boolean>()
const currentSettings = computed(() => {
  const current = prefs.value!
  return temporaryCompletion.value === undefined ? current : { ...current, autoComplete: temporaryCompletion.value }
})
const offCompletion = Events.On('workspace:completion', e => {
  if (isEditor) temporaryCompletion.value = e.data
})
const offSettings = Events.On('settings:changed', e => {
  if (prefs.value?.autoComplete !== e.data.autoComplete) temporaryCompletion.value = undefined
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
    const [info, state, os, warning] = await Promise.all([
      desktop.Product(), desktop.Settings(), desktop.Platform(), desktop.StartupWarning()
    ])
    if (isEditor) seed.value = await desktop.InitialDraft()
    document.title = isSettings ? '设置' : isHistory ? '历史记录与收藏库' : info.name + '-' + editorNumber
    platform.value = os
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
  offHistoryError()
  offCompletion()
  offSettings()
  offOpen()
  window.removeEventListener('keydown', keyboard)
  systemTheme.removeEventListener('change', syncChrome)
})
</script>

<template>
  <div ref="shell" class="app-shell" :data-theme="prefs?.theme ?? 'system'" :data-platform="platform" :data-mica="mica || undefined">
    <WindowsCaption v-if="windows && isEditor && app" :title="app.name + '-' + editorNumber"
      :completion="currentSettings.autoComplete" @toggle-completion="temporaryCompletion = !currentSettings.autoComplete" />
    <div v-if="error" role="alert" class="alert">{{ error }}</div>
    <template v-if="app && prefs">
      <main v-if="isSettings" class="workspace">
        <SettingsView v-model:section="section" :app="app" :settings="prefs" :saving="saving"
          visible :windows="windows" :fluent="useFluent" @save="save" @reset="reset=true"/>
      </main>
      <HistoryView v-else-if="isHistory" :mode="prefs.historyMode" :platform="platform" />
      <WorkspaceView v-else ref="workspace" :seed="seed" :settings="currentSettings" :sample="query.get('id') === '1'" />
    </template>
    <WarningDialog v-if="reset" :platform="platform" title="恢复默认设置？"
      message="所有偏好将重置。保留导言区模板、历史记录和已打开的公式。"
      confirm-label="恢复" @cancel="reset=false" @confirm="save()"/>
  </div>
</template>

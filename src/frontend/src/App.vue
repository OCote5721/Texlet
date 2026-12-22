<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, provide, ref, watch } from 'vue'
import { Events } from '@wailsio/runtime'
import { DesktopService as desktop } from './bridge'
import type { Settings, Product } from './bridge'
import { useCrossfade } from './useCrossfade'
import { useSlidingIndicator } from './fluent/useSlidingIndicator'
import { useFluentSettings } from './fluent/settingsFluent'
import ActionMenu from './components/ActionMenu.vue'
import WarningDialog from './components/WarningDialog.vue'
import HomeView from './views/HomeView.vue'
import GalleryView from './views/GalleryView.vue'
import SettingsView from './views/SettingsView.vue'
import './windows-toolbar.css'
import './fluent/windows-winui3.css'
import './fluent/settings-fluent.css'
import './shell.css'

const tabs = [
  { id: 'home', label: '主页' },
  { id: 'gallery', label: '组件' },
  { id: 'settings', label: '设置' },
] as const
type Page = typeof tabs[number]['id']
const page = ref<Page>('home')
const platform = ref('')
provide('platform', platform)
const app = ref<Product>()
const prefs = ref<Settings>({ theme: 'system', hideOnClose: false })
const section = ref('常规')
const error = ref('')
const saving = ref(false)
const macToolbar = ref(false)
const mica = ref(false)
const shell = ref<HTMLElement>()
const nav = ref<HTMLElement>()
const line = ref<HTMLElement>()
const more = ref<HTMLButtonElement>()
const menu = ref(false)
const modal = ref<'reset' | 'demo'>()
const direction = ref('')
const selected = computed(() => tabs.findIndex(t => t.id === page.value))
const windows = computed(() => platform.value === 'windows')
const { useFluent } = useFluentSettings(() => platform.value, () => prefs.value.theme, shell)
useSlidingIndicator(nav, line, () => selected.value, () => windows.value, 20)
const leaving = useCrossfade(page, id => document.getElementById('page-' + id),
  () => windows.value ? false : 'fade', 180)
const systemTheme = matchMedia('(prefers-color-scheme: dark)')
async function syncChrome() {
  if (!platform.value) return
  try {
    macToolbar.value = await desktop.SyncToolbar(selected.value, !!modal.value, prefs.value.theme)
    if (windows.value) mica.value = await desktop.MicaEnabled()
  } catch { macToolbar.value = false }
}
watch([selected, modal, () => prefs.value.theme], syncChrome)
function navigate(id: string) {
  menu.value = false
  if (modal.value) return
  if (id === 'quit') { void desktop.Quit(); return }
  if (id === 'about') { section.value = '关于'; id = 'settings' }
  const next = tabs.findIndex(t => t.id === id)
  if (next < 0 || next === selected.value) return
  direction.value = next > selected.value ? 'from-right' : 'from-left'
  page.value = tabs[next].id
}
async function save(settings: Settings) {
  if (saving.value) return
  saving.value = true
  try {
    await desktop.SaveSettings(settings)
    prefs.value = settings
    error.value = ''
  } catch (e) { error.value = '保存失败 · ' + String(e) }
  finally { saving.value = false }
}
function confirm() {
  if (modal.value === 'reset') void save({ theme:'system', hideOnClose: !!app.value?.tray })
  modal.value = undefined
}
function keyboard(e: KeyboardEvent) {
  if (e.isComposing || e.defaultPrevented || modal.value) return
  if (e.key === 'Escape') {
    if (menu.value) menu.value = false
    else if (document.activeElement instanceof HTMLElement) document.activeElement.blur()
  }
  if ((e.metaKey || e.ctrlKey) && !e.altKey && /^[123]$/.test(e.key)) {
    e.preventDefault()
    navigate(tabs[Number(e.key) - 1].id)
  }
}
const off = Events.On('navigation:open', e => navigate(String(e.data)))
onMounted(async () => {
  window.addEventListener('keydown', keyboard)
  systemTheme.addEventListener('change', syncChrome)
  try {
    const [info, state, os, warning] = await Promise.all([
      desktop.Product(), desktop.Settings(), desktop.Platform(), desktop.StartupWarning()
    ])
    document.title = info.name
    app.value = info
    prefs.value = state
    error.value = warning
    platform.value = os
    await nextTick()
    await syncChrome()
  } catch (e) { error.value = String(e) }
})
onUnmounted(() => {
  off()
  window.removeEventListener('keydown', keyboard)
  systemTheme.removeEventListener('change', syncChrome)
})
</script>

<template>
  <div ref="shell" class="app-shell" :data-theme="prefs.theme" :data-platform="platform" :data-mica="mica || undefined">
    <header class="titlebar">
      <template v-if="!macToolbar">
        <nav ref="nav" class="primary-tabs" aria-label="主导航">
          <button v-for="tab in tabs" :key="tab.id" :class="{selected:page===tab.id}"
            :aria-current="page===tab.id ? 'page' : undefined" @click="navigate(tab.id)">{{ tab.label }}</button>
          <span v-if="windows" ref="line" class="nav-indicator" aria-hidden="true"/>
        </nav>
        <div class="toolbar-actions">
          <button ref="more" title="更多" class="toolbar-button more-button" aria-label="更多"
            :aria-expanded="menu" @click="menu=!menu">
            <svg class="toolbar-svg" width="20" height="20" viewBox="0 0 20 20">
              <circle cx="10" cy="10" r="8"/><circle v-for="x in [6,10,14]" :key="x" class="dot" :cx="x" cy="10" r="1"/>
            </svg>
          </button>
        </div>
      </template>
    </header>
    <ActionMenu v-if="menu && more" :anchor="more" :items="[{title:'关于',icon:'info.circle'}, {title:'退出',icon:'quit',divider:true}]"
      @close="menu=false" @choose="navigate($event === 0 ? 'about' : 'quit')"/>
    <div v-if="error" role="alert" class="alert">{{ error }}</div>
    <main v-if="app" class="workspace" :data-nav-dir="direction">
      <section v-for="tab in tabs" v-show="page===tab.id || leaving===tab.id" :id="'page-'+tab.id"
        :key="tab.id" :inert="page!==tab.id" :aria-label="tab.label">
        <HomeView v-if="tab.id==='home'" :app="app" :active="page==='home'" @navigate="navigate"/>
        <GalleryView v-else-if="tab.id==='gallery'" :fluent="useFluent" :active="page==='gallery'" @dialog="modal='demo'"/>
        <SettingsView v-else v-model:section="section" :app="app" :settings="prefs" :saving="saving"
          :visible="page==='settings'" :windows="windows" :fluent="useFluent" @save="save" @reset="modal='reset'"/>
      </section>
    </main>
    <WarningDialog v-if="modal" :platform="platform" :title="modal==='reset'?'恢复默认设置？':'清除示例记录？'"
      :message="modal==='reset'?'外观和窗口行为将恢复为初始值。':'这是确认对话框示例，不会更改任何文件。'"
      :confirm-label="modal==='reset'?'恢复':'清除'" @cancel="modal=undefined" @confirm="confirm"/>
  </div>
</template>

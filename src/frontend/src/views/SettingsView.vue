<script setup lang="ts">
import { computed, ref, watch, onMounted, onUnmounted, nextTick } from 'vue'
import type { Product, Settings } from '../bridge'
import { DesktopService } from '../bridge'
import WarningDialog from '../components/WarningDialog.vue'
import { formatPointSize, modes } from '../useFormula'
import formats from '../formats.json'
import { palettes } from '../editorColors'
import ShortcutSettings from '../components/ShortcutSettings.vue'
import AboutPane from '../components/AboutPane.vue'
import CompilerSettings from '../components/CompilerSettings.vue'
import PreambleSettings from '../components/PreambleSettings.vue'
import { Events } from '@wailsio/runtime'
import SelectMenu from '../components/SelectMenu.vue'
import SettingStatus from '../components/SettingStatus.vue'
import SettingNumber from '../components/SettingNumber.vue'
import ToggleRow from '../components/ToggleRow.vue'
import { useSlidingIndicator } from '../fluent/useSlidingIndicator'
import { useCrossfade } from '../useCrossfade'

const props = defineProps<{ app:Product, settings:Settings, saving:boolean, windows:boolean, fluent:boolean, visible:boolean }>()
const emit = defineEmits<{ save:[value:Settings], reset:[] }>()
const section=defineModel<string>('section',{required:true})
const themes=[{value:'system',label:'跟随系统'},{value:'light',label:'浅色'},{value:'dark',label:'深色'}]
const editorModes = [{value:'auto',label:'跟随应用'}, {value:'light',label:'浅色'}, {value:'dark',label:'深色'}]
const modeOptions = ['Auto', ...modes].map(value => ({ value, label: value }))
const graphical = computed(() => !['text', 'mathml'].includes(props.settings.exportFormat))
const formatOptions = formats.map(({ value, label }) => ({
  value, label: value === 'pdf-outlined' ? label + ' (Recommended)' : label,
}))
const tabs = ['常规','外观','编辑','模板','编译','导出','历史','快捷键','关于']
const fonts = computed(() => [
  { value: 'JetBrains Mono NL', label: 'JetBrains Mono NL' },
  { value: 'monospace', label: '系统等宽字体' },
  ...(props.windows ? ['Consolas'] : ['Monaco', 'Menlo']).map(value => ({ value, label: value })),
  { value: 'Courier New', label: 'Courier New' },
])
const sides = [
  { key: 'top', label: '上' }, { key: 'bottom', label: '下' },
  { key: 'left', label: '左' }, { key: 'right', label: '右' },
] as const
const pivot = ref<HTMLElement>()
const paperModes = [{value:'theme',label:'跟随主题'}, {value:'custom',label:'自定义'}]
function paperMode(mode: string) {
  const previewPaper = props.settings.previewPaper ||
    getComputedStyle(pivot.value!).getPropertyValue('--preview-paper').trim()
  emit('save', { ...props.settings, customPaper: mode === 'custom', previewPaper })
}
const historyModes = [
  { value: 'smart', label: '复制、拖出或导出时' },
  { value: 'all', label: '每次编译成功时' },
  { value: 'off', label: '关闭' },
]
const pendingDays = ref<number>()
const daysKey = ref(0)
function changeDays(value: number) {
  if (value > 0 && (!props.settings.historyDays || value < props.settings.historyDays)) {
    pendingDays.value = value
  } else emit('save', { ...props.settings, historyDays: value })
}
function finishDays(confirmed: boolean) {
  if (confirmed && pendingDays.value) emit('save', { ...props.settings, historyDays: pendingDays.value })
  pendingDays.value = undefined
  daysKey.value++
}
const colorWarning = ref(false)
function saveColor(event: Event) {
  const input = event.target as HTMLInputElement
  const hex = input.value.trim().replace(/^#/, '').toLowerCase()
  colorWarning.value = !/^[0-9a-f]{6}$/.test(hex)
  input.value = colorWarning.value ? props.settings.defaultColor : '#' + hex
  if (!colorWarning.value && input.value !== props.settings.defaultColor) {
    emit('save', { ...props.settings, defaultColor: input.value })
  }
}
const line=ref<HTMLElement>()
const index=computed(()=>tabs.indexOf(section.value))
useSlidingIndicator(pivot,line,()=>index.value,()=>props.windows && props.visible,16)
const slide=ref('')
watch(index,(now,old)=>{slide.value=now>old?'from-right':'from-left'})
const leaving=useCrossfade(section,key=>document.getElementById('pane-'+key),
  ()=>!props.windows && props.visible?'fade':false,150)
const native = ref(false)
const templates = ref<InstanceType<typeof PreambleSettings>[]>([])
const offSelect = Events.On('settings:select', e => {
  if (tabs[e.data]) section.value = tabs[e.data]
})
const offTemplates = Events.On('settings:preambles', async e => {
  section.value = '模板'
  await nextTick()
  if (e.data.saveAs) await templates.value[0]?.add(e.data.source)
})
let observer: ResizeObserver | undefined
let last = ''
function layout() {
  if (!observer) return
  const pane = document.querySelector<HTMLElement>('#pane-' + section.value + ' > .pane-content')
  if (!pane?.offsetHeight) return
  const height = pane.offsetHeight + 32
  const key = index.value + '-' + height
  if (key === last) return
  last = key
  void DesktopService.SettingsLayout(tabs, index.value, height).then(ok => { native.value = ok })
    .catch(() => { last = '' })
}
onMounted(() => {
  if (props.windows) return
  observer = new ResizeObserver(layout)
  document.querySelectorAll('.pane-content').forEach(pane => observer!.observe(pane))
  layout()
})
watch(index, layout, { flush: 'post' })
onUnmounted(() => {
  observer?.disconnect()
  offSelect()
  offTemplates()
})
</script>

<template>
  <div class="settings-page">
    <nav v-show="!native" ref="pivot" class="settings-tabs" aria-label="设置分类" :style="{'--tabs':tabs.length,'--tab-index':index}">
      <button v-for="key in tabs" :key="key" :class="{selected:section===key}" :aria-pressed="section===key"
        @click="section=key">{{key}}</button>
      <span v-if="windows" ref="line" class="nav-indicator" aria-hidden="true"/>
    </nav>
    <div class="panes">
      <div v-for="key in tabs" v-show="section===key || leaving===key" :key="key"
        :id="'pane-'+key" class="settings-scroll" :inert="section!==key" :data-slide="slide">
        <div class="pane-content">
          <template v-if="key==='常规'">
            <h2>新建公式</h2>
            <div class="settings-group">
              <div class="setting-row">
                <span>默认模式</span>
                <SelectMenu :model-value="settings.defaultMode" :options="modeOptions" aria-label="默认模式" :disabled="saving"
                  @update:model-value="$emit('save',{...settings, defaultMode:$event})"/>
              </div>
              <SettingNumber label="默认字号（pt）" :model-value="settings.defaultSize" :min="1" :max="512" :step-size="0.5" :format="formatPointSize"
                :active="section===key" :disabled="saving" @update:model-value="$emit('save',{...settings, defaultSize:$event})"/>
              <div class="setting-row">
                <label for="default-color-hex">默认颜色</label>
                <div class="color-fields">
                  <input id="default-color-hex" type="text" spellcheck="false" aria-label="默认颜色十六进制值"
                    :value="settings.defaultColor" :disabled="saving" @change="saveColor" @input="colorWarning=false"
                    @keydown.enter.prevent="($event.target as HTMLInputElement).blur()" />
                  <input type="color" aria-label="选择默认颜色" :value="settings.defaultColor"
                    :disabled="saving" @change="saveColor" />
                </div>
              </div>
              <SettingStatus v-if="colorWarning" :status="{ error: true, message: '请输入六位十六进制颜色，如 #0066DA。已恢复原值。' }" />
            </div>
            <template v-if="app.tray">
              <h2>窗口行为</h2>
              <div class="settings-group">
                <ToggleRow :fluent="fluent" :model-value="settings.hideOnClose" :disabled="saving"
                  :label="windows?'关闭窗口时隐藏到托盘':'关闭窗口时保留在菜单栏'"
                  @update:model-value="$emit('save',{...settings, hideOnClose:$event})"/>
              </div>
              <p class="subtle">关闭主窗口后，可通过{{windows?'托盘':'菜单栏'}}图标重新打开。选择「退出」会完全退出应用。</p>
            </template>
          </template>
          <template v-else-if="key==='外观'">
            <h2>界面</h2>
            <div class="settings-group">
              <div class="setting-row">
                <span>主题</span>
                <SelectMenu :model-value="settings.theme" :options="themes" aria-label="主题" :disabled="saving"
                  @update:model-value="$emit('save',{...settings,theme:$event})"/>
              </div>
            </div>
            <h2>工作台</h2>
            <div class="settings-group">
              <ToggleRow label="缩小编辑区" :fluent="fluent" :model-value="settings.compactEditor"
                :disabled="saving" @update:model-value="$emit('save',{...settings,compactEditor:$event})"/>
              <ToggleRow label="预览自动适应窗口" :fluent="fluent" :model-value="settings.previewFit"
                :disabled="saving" @update:model-value="$emit('save',{...settings,previewFit:$event})"/>
              <div class="setting-row">
                <span>预览背景</span>
                <div class="color-fields">
                  <input v-if="settings.customPaper" type="color" aria-label="自定义预览背景"
                    :value="settings.previewPaper" :disabled="saving"
                    @change="$emit('save',{...settings,previewPaper:($event.target as HTMLInputElement).value})" />
                  <SelectMenu :model-value="settings.customPaper ? 'custom' : 'theme'" :options="paperModes"
                    aria-label="预览背景" :disabled="saving" @update:model-value="paperMode"/>
                </div>
              </div>
              <ToggleRow label="自动调整背景对比度" :fluent="fluent" :model-value="settings.previewContrast"
                :disabled="saving" @update:model-value="$emit('save',{...settings,previewContrast:$event})"/>
            </div>
          </template>
          <template v-else-if="key==='编辑'">
            <h2>源码编辑器</h2>
            <div class="settings-group">
              <div class="setting-row">
                <span>字体</span>
                <SelectMenu :model-value="settings.editorFont" :options="fonts" aria-label="编辑器字体"
                  :disabled="saving" @update:model-value="$emit('save',{...settings,editorFont:$event})"/>
              </div>
              <SettingNumber label="字号（px）" :model-value="settings.editorSize" :min="9" :max="32"
                :active="section===key" :disabled="saving" @update:model-value="$emit('save',{...settings,editorSize:$event})"/>
              <div class="setting-row">
                <span>编辑器外观</span>
                <SelectMenu :model-value="settings.editorAppearance" :options="editorModes" aria-label="编辑器外观"
                  :disabled="saving" @update:model-value="$emit('save',{...settings,editorAppearance:$event})"/>
              </div>
              <ToggleRow label="自动换行" :fluent="fluent" :model-value="settings.lineWrapping"
                :disabled="saving" @update:model-value="$emit('save',{...settings,lineWrapping:$event})"/>
              <ToggleRow label="突出显示当前行" :fluent="fluent" :model-value="settings.activeLine"
                :disabled="saving" @update:model-value="$emit('save',{...settings,activeLine:$event})"/>
            </div>
            <div class="settings-group">
              <ToggleRow label="语法高亮" :fluent="fluent" :model-value="settings.syntaxHighlight"
                :disabled="saving" @update:model-value="$emit('save',{...settings,syntaxHighlight:$event})"/>
              <div class="setting-row">
                <span>浅色高亮主题</span>
                <SelectMenu :model-value="settings.highlightLight" :options="palettes" aria-label="浅色高亮主题"
                  :disabled="saving || !settings.syntaxHighlight" @update:model-value="$emit('save',{...settings,highlightLight:$event})"/>
              </div>
              <div class="setting-row">
                <span>深色高亮主题</span>
                <SelectMenu :model-value="settings.highlightDark" :options="palettes" aria-label="深色高亮主题"
                  :disabled="saving || !settings.syntaxHighlight" @update:model-value="$emit('save',{...settings,highlightDark:$event})"/>
              </div>
            </div>
            <div class="settings-group">
              <ToggleRow label="自动配对括号" :fluent="fluent" :model-value="settings.pairBrackets"
                :disabled="saving" @update:model-value="$emit('save',{...settings,pairBrackets:$event})"/>
              <ToggleRow label="自动提示 LaTeX 命令" :title="windows ? '手动补全 Ctrl+J' : '手动补全 ⌘J'"
                :fluent="fluent" :model-value="settings.autoComplete"
                :disabled="saving" @update:model-value="$emit('save',{...settings,autoComplete:$event})"/>
              <ToggleRow label="Tab 键插入空格" :fluent="fluent" :model-value="settings.tabSpaces"
                :disabled="saving" @update:model-value="$emit('save',{...settings,tabSpaces:$event})"/>
              <SettingNumber label="缩进宽度" :model-value="settings.tabWidth" :min="1" :max="8"
                :active="section===key" :disabled="saving" @update:model-value="$emit('save',{...settings,tabWidth:$event})"/>
            </div>
          </template>
          <PreambleSettings v-else-if="key==='模板'" ref="templates" :settings="settings" :saving="saving"
            :windows="windows" @save="$emit('save',$event)" />
          <CompilerSettings v-else-if="key==='编译'" :active="section===key" :settings="settings"
            :saving="saving" @save="$emit('save',$event)" />
          <template v-else-if="key==='导出'">
            <h2>导出偏好</h2>
            <div class="settings-group">
              <div class="setting-row">
                <span>默认格式</span>
                <SelectMenu :model-value="settings.exportFormat" :options="formatOptions" aria-label="默认格式" :disabled="saving"
                  @update:model-value="$emit('save',{...settings,exportFormat:$event})"/>
              </div>
              <SettingNumber v-if="graphical" label="导出比例（%）" :model-value="settings.exportScale" :min="1" :max="1000"
                :active="section===key" :disabled="saving" @update:model-value="$emit('save',{...settings,exportScale:$event})"/>
              <SettingNumber v-if="formats.find(f => f.value === settings.exportFormat)?.bitmap" label="分辨率（dpi）" :model-value="settings.pngDpi"
                :min="72" :max="1200" :active="section===key" :disabled="saving"
                @update:model-value="$emit('save',{...settings,pngDpi:$event})"/>
              <ToggleRow v-if="settings.exportFormat!=='text'" label="嵌入可编辑源码" :fluent="fluent" :model-value="settings.embedSource"
                :disabled="saving" @update:model-value="$emit('save',{...settings,embedSource:$event})"/>
              <ToggleRow v-if="graphical && settings.exportFormat!=='jpeg'" label="添加白色背景" :fluent="fluent" :model-value="settings.includeBackground"
                :disabled="saving" @update:model-value="$emit('save',{...settings,includeBackground:$event})"/>
            </div>
            <h2 v-if="graphical">额外留白（pt）</h2>
            <div v-if="graphical" class="settings-group">
              <SettingNumber v-for="side in sides" :key="side.key" :label="side.label"
                :model-value="settings.margins[side.key]" :min="0" :max="144" :step-size="0.5"
                :active="section===key" :disabled="saving"
                @update:model-value="$emit('save',{...settings,margins:{...settings.margins,[side.key]:$event}})"/>
            </div>
          </template>
          <template v-else-if="key==='历史'">
            <h2>本机历史记录</h2>
            <div class="settings-group">
              <div class="setting-row">
                <span>记录方式</span>
                <SelectMenu :model-value="settings.historyMode" :options="historyModes" aria-label="记录方式"
                  :disabled="saving" @update:model-value="$emit('save',{...settings,historyMode:$event})"/>
              </div>
              <SettingNumber label="保留天数" :model-value="settings.historyDays" :min="0" :max="3650" automatic="不限"
                :reset-key="daysKey" :active="section===key" :disabled="saving" @update:model-value="changeDays"/>
            </div>
            <button class="open-history" @click="DesktopService.OpenHistory()">打开历史记录与收藏库…</button>
          </template>
          <ShortcutSettings v-else-if="key==='快捷键'" :active="section===key" :windows="windows"
            :changes="settings.shortcuts" :saving="saving" @save="$emit('save',{...settings,shortcuts:$event})"/>
          <AboutPane v-else :app="app" />
          <div v-if="key==='常规'" class="reset-section">
            <button :disabled="saving" @click="$emit('reset')">恢复默认偏好…</button>
          </div>
        </div>
      </div>
    </div>
    <WarningDialog v-if="pendingDays" :platform="windows ? 'windows' : 'darwin'" title="缩短历史保留期限？"
      :message="'将立即删除超过 ' + pendingDays + ' 天未使用的版本。删除后无法撤销。'"
      confirm-label="确认并清理" @confirm="finishDays(true)" @cancel="finishDays(false)" />
  </div>
</template>

<style scoped>
.color-fields { display: flex; align-items: center; gap: 8px; }
.color-fields input[type=text] { width: 83px; font: 12px ui-monospace, monospace; }
.color-fields input[type=color] { width: 46px; height: 24px; padding: 3px; }
.color-fields input::-webkit-color-swatch-wrapper { padding: 0; }
.color-fields input::-webkit-color-swatch { border-radius: 3px; border: 1px solid #0002; }
.pane-content { display:flow-root; }
.open-history { margin-top: 14px; }
.settings-group + .settings-group { margin-top: 12px; }
.settings-scroll h2 { margin:18px 8px 8px; }
.settings-scroll h2:first-child { margin-top:4px; }
.settings-scroll p.subtle { margin:8px 8px 14px; font-size:12px; }
:global(.app-shell[data-platform="darwin"] .workspace) { padding:14px 8px; }
.settings-tabs button { min-width:0; padding-inline:4px; }
</style>

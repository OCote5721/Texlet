<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { Product, Settings } from '../bridge'
import { DesktopService } from '../bridge'
import WarningDialog from '../components/WarningDialog.vue'
import { modes } from '../useFormula'
import AboutPane from '../components/AboutPane.vue'
import CompilerSettings from '../components/CompilerSettings.vue'
import TextPane from '../components/TextPane.vue'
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
const formats = [
  {value:'pdf-outlined', label:'PDF（轮廓字体）'},
  {value:'pdf', label:'PDF'},
  {value:'png', label:'PNG（暂不可用）', disabled:true},
]
const modeOptions = ['Auto', ...modes].map(value => ({ value, label: value }))
const tabs = ['常规','外观','编辑','编译','导出','历史','关于']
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
  { value: 'smart', label: '智能记录' },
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
const preamble = ref(props.settings.defaultPreamble)
watch(() => props.settings.defaultPreamble, (next, previous) => {
  if (preamble.value === previous) preamble.value = next
})
const line=ref<HTMLElement>()
const index=computed(()=>tabs.indexOf(section.value))
useSlidingIndicator(pivot,line,()=>index.value,()=>props.windows && props.visible,16)
const slide=ref('')
watch(index,(now,old)=>{slide.value=now>old?'from-right':'from-left'})
const leaving=useCrossfade(section,key=>document.getElementById('pane-'+key),
  ()=>!props.windows && props.visible?'fade':false,150)
</script>

<template>
  <div class="settings-page">
    <nav ref="pivot" class="settings-tabs" aria-label="设置分类" :style="{'--tabs':tabs.length,'--tab-index':index}">
      <button v-for="key in tabs" :key="key" :class="{selected:section===key}" :aria-pressed="section===key"
        @click="section=key">{{key}}</button>
      <span v-if="windows" ref="line" class="nav-indicator" aria-hidden="true"/>
    </nav>
    <div class="panes">
      <div v-for="key in tabs" v-show="section===key || leaving===key" :key="key"
        :id="'pane-'+key" class="settings-scroll" :inert="section!==key" :data-slide="slide">
        <template v-if="key==='常规'">
          <h2>新建公式</h2>
          <div class="settings-group">
            <div class="setting-row">
              <span>默认模式</span>
              <SelectMenu :model-value="settings.defaultMode" :options="modeOptions" aria-label="默认模式" :disabled="saving"
                @update:model-value="$emit('save',{...settings, defaultMode:$event})"/>
            </div>
            <SettingNumber label="默认字号（pt）" :model-value="settings.defaultSize" :min="1" :max="512" :step-size="0.5"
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
          <p class="subtle">仅影响新窗口。Auto 根据正文选择排版模式，仍需手动编译。</p>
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
          <p class="subtle">预览设置不影响导出。<template v-if="settings.previewFit">长公式会缩小显示，手动缩放后双击滑块恢复自动适应。</template></p>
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
            <ToggleRow label="语法高亮" :fluent="fluent" :model-value="settings.syntaxHighlight"
              :disabled="saving" @update:model-value="$emit('save',{...settings,syntaxHighlight:$event})"/>
            <ToggleRow label="Tab 键插入空格" :fluent="fluent" :model-value="settings.tabSpaces"
              :disabled="saving" @update:model-value="$emit('save',{...settings,tabSpaces:$event})"/>
            <SettingNumber label="缩进宽度" :model-value="settings.tabWidth" :min="1" :max="8"
              :active="section===key" :disabled="saving" @update:model-value="$emit('save',{...settings,tabWidth:$event})"/>
          </div>
          <p class="subtle">字体和字号只影响源码显示。按 Esc 再按 Tab 可移出编辑器。</p>
          <h2>默认导言区</h2>
          <TextPane :settings="settings" v-model="preamble" label="默认导言区" class="default-preamble" />
          <div class="setting-row">
            <span class="setting-note subtle">保存后仅用于新窗口</span>
            <button :disabled="saving || preamble===settings.defaultPreamble"
              @click="$emit('save',{...settings, defaultPreamble:preamble})">保存导言区</button>
          </div>
        </template>
        <CompilerSettings v-else-if="key==='编译'" :active="section===key" :settings="settings"
          :saving="saving" @save="$emit('save',$event)" />
        <template v-else-if="key==='导出'">
          <h2>导出偏好</h2>
          <div class="settings-group">
            <div class="setting-row">
              <span>默认格式</span>
              <SelectMenu :model-value="settings.exportFormat" :options="formats" aria-label="默认格式" :disabled="saving"
                @update:model-value="$emit('save',{...settings,exportFormat:$event})"/>
            </div>
            <SettingNumber label="导出比例（%）" :model-value="settings.exportScale" :min="1" :max="1000"
              :active="section===key" :disabled="saving" @update:model-value="$emit('save',{...settings,exportScale:$event})"/>
            <ToggleRow label="嵌入可编辑源码" :fluent="fluent" :model-value="settings.embedSource"
              :disabled="saving" @update:model-value="$emit('save',{...settings,embedSource:$event})"/>
            <ToggleRow label="添加白色背景" :fluent="fluent" :model-value="settings.includeBackground"
              :disabled="saving" @update:model-value="$emit('save',{...settings,includeBackground:$event})"/>
          </div>
          <p v-if="settings.exportFormat==='png'" class="error">请先选择 PDF 格式，当前版本尚不支持 PNG。</p>
          <p class="subtle">保存、复制和拖出使用相同设置。{{ settings.embedSource
            ? '接收者可从 PDF 恢复编译时的正文和完整导言区，包括注释。'
            : 'PDF 不嵌入可编辑源码，请另行保存正文和导言区。' }}</p>
          <h2>额外留白（pt）</h2>
          <div class="settings-group">
            <SettingNumber v-for="side in sides" :key="side.key" :label="side.label"
              :model-value="settings.margins[side.key]" :min="0" :max="144" :step-size="0.5"
              :active="section===key" :disabled="saving"
              @update:model-value="$emit('save',{...settings,margins:{...settings.margins,[side.key]:$event}})"/>
          </div>
          <p class="subtle">缩放后再添加留白。设为 0 可保持原来的裁切尺寸。</p>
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
          <p class="subtle" v-if="settings.historyMode==='smart'">复制、拖出或保存 PDF 成功时记录。同一公式的多个版本归在一起，重复使用会更新使用时间。</p>
          <p class="subtle" v-else-if="settings.historyMode==='off'">已停止新增记录。已有版本仍按保留天数清理。</p>
          <p class="subtle" v-else>成功编译即记录。再次使用相同版本只更新使用时间。</p>
          <p class="subtle">历史包含正文、完整导言区和预览图，与 PDF 源码嵌入开关无关。保留天数按各版本最近使用时间计算，0 表示不限。</p>
          <button @click="DesktopService.OpenHistory()">打开历史记录…</button>
        </template>
        <AboutPane v-else :app="app" />
        <div v-if="key!=='关于'" class="reset-section">
          <button :disabled="saving" @click="$emit('reset')">恢复默认设置…</button>
        </div>
      </div>
    </div>
    <WarningDialog v-if="pendingDays" :platform="windows ? 'windows' : 'darwin'" title="缩短历史保留期限？"
      :message="'将立即删除超过 ' + pendingDays + ' 天未使用的版本。删除后无法撤销。'"
      confirm-label="确认并清理" @confirm="finishDays(true)" @cancel="finishDays(false)" />
  </div>
</template>

<style scoped>
@media (max-width: 470px) {
  .settings-tabs button { min-width: 45px; padding-inline: 7px; }
}
.color-fields { display: flex; align-items: center; gap: 8px; }
.color-fields input[type=text] { width: 83px; font: 12px ui-monospace, monospace; }
.color-fields input[type=color] { width: 46px; height: 24px; padding: 3px; }
.color-fields input::-webkit-color-swatch-wrapper { padding: 0; }
.color-fields input::-webkit-color-swatch { border-radius: 3px; border: 1px solid #0002; }
.default-preamble { height: clamp(100px, 100vh - 250px, 260px); }
</style>

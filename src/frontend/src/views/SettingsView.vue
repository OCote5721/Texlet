<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { Product, Settings } from '../bridge'
import { modes } from '../useFormula'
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
  {value:'png', label:'PNG'},
]
const modeOptions = ['Auto', ...modes].map(value => ({ value, label: value }))
const tabs = ['常规','外观','编辑','编译','导出','关于']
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
const pivot=ref<HTMLElement>()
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
        </template>
        <template v-else-if="key==='编辑'">
          <h2>默认导言区</h2>
          <TextPane v-model="preamble" label="默认导言区" class="default-preamble" />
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
            <ToggleRow label="包含背景颜色" :fluent="fluent" :model-value="settings.includeBackground"
              :disabled="saving" @update:model-value="$emit('save',{...settings,includeBackground:$event})"/>
            <ToggleRow label="嵌入公式源码" :fluent="fluent" :model-value="settings.embedSource"
              :disabled="saving" @update:model-value="$emit('save',{...settings,embedSource:$event})"/>
          </div>
          <p class="subtle">当前版本仅保存偏好，导出功能尚未接入。</p>
        </template>
        <div v-else class="about-heading">
          <img src="/mark.svg" width="96" height="96" alt=""/>
          <h2>{{app.name}}</h2>
          <div class="version-row">
            <strong>{{app.version}}</strong>
            <span class="channel" :data-channel="app.channel.toLowerCase()">{{app.channel}}</span>
            <span class="subtle">Build {{app.build}}</span>
          </div>
          <div v-if="app.channel==='DEV' && app.builtAt" class="version-row subtle">
            <span v-if="app.revision">Git {{ app.revision }}</span>
            <time :datetime="app.builtAt">{{ new Date(app.builtAt).toLocaleString() }}</time>
          </div>
        </div>
        <div v-if="key!=='关于'" class="reset-section">
          <button :disabled="saving" @click="$emit('reset')">恢复默认设置…</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.color-fields { display: flex; align-items: center; gap: 8px; }
.color-fields input[type=text] { width: 83px; font: 12px ui-monospace, monospace; }
.color-fields input[type=color] { width: 46px; height: 24px; padding: 3px; }
.color-fields input::-webkit-color-swatch-wrapper { padding: 0; }
.color-fields input::-webkit-color-swatch { border-radius: 3px; border: 1px solid #0002; }
.default-preamble { height: clamp(100px, 100vh - 250px, 260px); }
</style>

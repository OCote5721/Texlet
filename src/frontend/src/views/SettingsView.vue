<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { Product, Settings } from '../bridge'
import SelectMenu from '../components/SelectMenu.vue'
import ToggleRow from '../components/ToggleRow.vue'
import { useSlidingIndicator } from '../fluent/useSlidingIndicator'
import { useCrossfade } from '../useCrossfade'

const props = defineProps<{ app:Product, settings:Settings, saving:boolean, windows:boolean, fluent:boolean, visible:boolean }>()
defineEmits<{ save:[value:Settings], reset:[] }>()
const section=defineModel<string>('section',{required:true})
const themes=[{value:'system',label:'跟随系统'},{value:'light',label:'浅色'},{value:'dark',label:'深色'}]
const tabs = computed(()=>props.app.tray ? ['常规','外观','关于'] : ['外观','关于'])
if (!tabs.value.includes(section.value)) section.value='外观'
const pivot=ref<HTMLElement>()
const line=ref<HTMLElement>()
const index=computed(()=>tabs.value.indexOf(section.value))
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
          <h2>窗口行为</h2>
          <div class="settings-group">
            <ToggleRow :fluent="fluent" :model-value="settings.hideOnClose" :disabled="saving"
              :label="windows?'关闭窗口时隐藏到托盘':'关闭窗口时保留在菜单栏'"
              @update:model-value="$emit('save',{...settings, hideOnClose:$event})"/>
          </div>
          <p class="subtle">关闭主窗口后，可通过{{windows?'托盘':'菜单栏'}}图标重新打开。选择「退出」会完全退出应用。</p>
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
        <div v-else class="about-heading">
          <img src="/mark.svg" width="96" height="96" alt=""/>
          <h2>{{app.name}}</h2>
          <div class="version-row">
            <strong>{{app.version}}</strong>
            <span class="channel" :data-channel="app.channel.toLowerCase()">{{app.channel}}</span>
            <span class="subtle">Build {{app.build}}</span>
          </div>
        </div>
        <div v-if="key!=='关于'" class="reset-section">
          <button :disabled="saving" @click="$emit('reset')">恢复默认设置…</button>
        </div>
      </div>
    </div>
  </div>
</template>

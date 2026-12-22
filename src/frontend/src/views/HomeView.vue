<script setup lang="ts">
import { ref, onUnmounted } from 'vue'
import { Events } from '@wailsio/runtime'
import { DesktopService } from '../bridge'
import type { Product } from '../bridge'
import PathLabel from '../components/PathLabel.vue'
const props = defineProps<{ app: Product, active: boolean }>()
defineEmits<{navigate:[page:string]}>()
const path = ref('')
const error = ref('')
function select(value:string) {
  if (!value) return
  path.value = value
  error.value = ''
}
async function choose(){
  try { select(await DesktopService.ChooseFile()) }
  catch(e){ error.value=String(e) }
}
const stop = Events.On('file:selected', e=>{ if(props.active) select(String(e.data)) })
const invalid = Events.On('file:invalid', ()=>{ if(props.active) error.value='请拖入普通文件。' })
onUnmounted(()=>{ stop(); invalid() })
</script>

<template>
  <div class="home scroll-pane" data-file-drop-target>
    <div class="intro">
      <img src="/mark.svg" alt="" width="100" height="100"/>
      <h1>{{ app.name }}</h1>
      <p class="subtle">将文件拖到这里，或从本机选择一个文件。</p>
      <div class="actions">
        <button class="primary" @click="choose">选择文件…</button>
        <button @click="$emit('navigate','gallery')">浏览组件</button>
      </div>
      <p v-if="error" class="error" role="alert">{{error}}</p>
      <div v-if="path" class="selection" role="status">
        <PathLabel :path="path"/>
        <button @click="path=''" title="移除选择" aria-label="移除选择">×</button>
      </div>
    </div>
  </div>
</template>

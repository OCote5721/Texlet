<script setup lang="ts">
import { computed, ref, onUnmounted } from 'vue'
import SelectMenu from '../components/SelectMenu.vue'
import SettingNumber from '../components/SettingNumber.vue'
import TaskCard from '../components/TaskCard.vue'
import ToggleRow from '../components/ToggleRow.vue'

defineProps<{ fluent:boolean, active:boolean }>()
defineEmits<{dialog:[]}>()
const text = ref('')
const layout = ref('compact')
const variants = [{label:'紧凑',value:'compact'}, {label:'宽松',value:'relaxed'}]
const amount = ref(2)
const enabled = ref(true)
const show = ref(true)
const percent = ref(42)
const timer = ref<number>()
const state = computed(()=>percent.value===100?'completed':timer.value!==undefined?'running':'paused')
function pause(){
  clearInterval(timer.value)
  timer.value = undefined
}
function toggle(){
  if (timer.value!==undefined) return pause()
  if (percent.value===100) percent.value=0
  timer.value=window.setInterval(()=>{
    if (++percent.value>=100) pause()
  }, 100)
}
onUnmounted(pause)
</script>

<template>
  <div class="settings-page">
    <div class="settings-scroll" :class="{roomy:layout==='relaxed'}">
      <h2>表单控件</h2>
      <div class="settings-group">
        <div class="setting-row fluent-row">
          <span class="setting-label">示例名称</span>
          <fluent-text-input v-if="fluent" placeholder="预览任务" aria-label="示例名称" :value.prop="text"
            @input="text=($event.target as HTMLInputElement).value"/>
          <input v-else v-model="text" aria-label="示例名称" placeholder="预览任务"/>
        </div>
        <div class="setting-row"><span>行间距</span>
          <SelectMenu v-model="layout" :options="variants" aria-label="行间距"/>
        </div>
        <ToggleRow v-model="enabled" label="允许编辑数量" :fluent="fluent"/>
        <SettingNumber v-model="amount" label="数量" :min="1" :max="99" :active="active" :disabled="!enabled"/>
        <div class="setting-row check-row"><label><input v-model="show" type="checkbox"/>显示进度示例</label></div>
      </div>
      <template v-if="show">
        <h2>任务卡片</h2>
        <TaskCard :title="text.trim() || '预览任务'" :percent="percent" :status="state"
          :detail="({running:'进行中',paused:'已暂停',completed:'已完成'})[state]+' · '+amount+' 项'">
          <button @click="toggle">{{ state==='running'?'暂停':state==='completed'?'重新开始':'继续' }}</button>
        </TaskCard>
      </template>
      <div class="reset-section">
        <button disabled>不可用</button>
        <button class="danger" @click="$emit('dialog')">测试警告弹窗…</button>
      </div>
    </div>
  </div>
</template>

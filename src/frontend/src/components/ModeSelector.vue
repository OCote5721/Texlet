<script setup lang="ts">
const auto = defineModel<boolean>('auto', {required:true})
const mode = defineModel<string>('mode', {required:true})
const modes = ['Align','Display','Inline','Text']
</script>

<template>
  <div class="mode-row">
    <button class="auto" :aria-pressed="auto" title="自动识别模式（当前仅保存选择）" @click="auto=!auto">Auto</button>
    <div class="segments" role="group" aria-label="公式模式">
      <button v-for="item in modes" :key="item" :aria-pressed="mode===item"
        @click="mode=item; auto=false">{{item}}</button>
    </div>
  </div>
</template>

<style scoped>
.mode-row, .segments { display: flex; align-items: center; }
.mode-row { gap: 10px; }
.mode-row button { font-size: 13px; padding: 0 4px; line-height: 22px; border: 0; }
.auto { min-width: 45px; color: var(--muted); box-shadow: inset 0 0 0 1px var(--border); background: transparent; }
.auto[aria-pressed=true] { background: var(--accent); color: white; box-shadow: none; }
.segments { flex: 1; background: var(--control); padding: 2px; border-radius: 8px; }
.segments button { flex: 1; background: transparent; }
.segments button[aria-pressed=true] {
  font-weight: 550; background: var(--selected); box-shadow: 0 1px 3px #0002, 0 0 0 .5px #0001;
}
</style>

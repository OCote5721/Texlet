<script setup lang="ts">
const auto = defineModel<boolean>('auto', {required:true})
const mode = defineModel<string>('mode', {required:true})
const modes = ['Align','Display','Inline','Text']
</script>

<template>
  <div class="mode-row">
    <button class="auto" :aria-pressed="auto" title="自动识别模式（当前仅保存选择）" @click="auto=!auto">Auto</button>
    <div class="segments" role="group" aria-label="公式模式">
      <button v-for="item in modes" :key="item" :aria-pressed="!auto && mode===item"
        @click="mode=item; auto=false">{{item}}</button>
    </div>
  </div>
</template>

<style scoped>
.mode-row, .segments { display: flex; align-items: center; }
.mode-row { gap: 8px; }
.mode-row button {
  min-height: 0; height: 22px; font-size: 12px; padding: 0 4px;
  line-height: 18px; border: 0; border-radius: 5px;
}
.auto { min-width: 40px; box-shadow: inset 0 0 0 1px var(--border); background: transparent; }
.auto[aria-pressed=true] { background: var(--accent); color: var(--accent-fg); box-shadow: none; }
.auto[aria-pressed=true] + .segments { color: var(--muted); }
.segments { flex: 1; background: var(--control); padding: 1px; border-radius: 6px; }
.segments button { flex: 1; position: relative; height: 20px; background: transparent; }
.segments button[aria-pressed=false] + button[aria-pressed=false]::before {
  content: ''; position: absolute; left: 0; top: 4px; bottom: 4px; width: 1px;
  background: var(--text); opacity: .14;
}
.segments button[aria-pressed=true] {
  font-weight: 500; background: var(--selected); box-shadow: 0 1px 1px #0002;
}
</style>

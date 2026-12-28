<script setup lang="ts">
import { modes } from '../useFormula'

const requested = defineModel<string>({ required: true })
defineProps<{ applied: string }>()
</script>

<template>
  <div class="mode-row">
    <button class="auto" :aria-pressed="requested==='Auto'" title="根据正文识别模式，仍需手动编译"
      @click="requested = requested==='Auto' ? applied : 'Auto'">Auto</button>
    <div class="segments" role="group" aria-label="公式模式">
      <button v-for="item in modes" :key="item" :aria-pressed="requested===item"
        :class="{ inferred: requested==='Auto' && applied===item }"
        :aria-label="requested==='Auto' && applied===item ? item + '（自动识别）' : item"
        @click="requested=item">{{item}}</button>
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
.auto[aria-pressed=true] + .segments {
  background: color-mix(in srgb, var(--control) 56%, transparent);
  color: color-mix(in srgb, var(--text) 64%, var(--surface));
}
.segments .inferred {
  font-weight: 500;
  color: color-mix(in srgb, var(--text) 78%, var(--surface));
  background: color-mix(in srgb, var(--selected) 40%, transparent);
}
.auto[aria-pressed=true] + .segments button:is(:hover, :focus-visible) {
  color: var(--text);
  background: var(--hover);
}
.segments { flex: 1; background: var(--control); padding: 1px; border-radius: 6px; }
.segments button { flex: 1; position: relative; height: 20px; background: transparent; }
.segments button[aria-pressed=false]:not(.inferred) + button[aria-pressed=false]:not(.inferred)::before {
  content: ''; position: absolute; left: 0; top: 4px; bottom: 4px; width: 1px;
  background: var(--text); opacity: .14;
}
.segments button[aria-pressed=true] {
  font-weight: 500; background: var(--selected); box-shadow: 0 1px 1px #0002;
}
</style>

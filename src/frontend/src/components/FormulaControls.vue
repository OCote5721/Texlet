<script setup lang="ts">
import { formatPointSize } from '../useFormula'

const size = defineModel<number>('size', {required:true})
const color = defineModel<string>('color', {required:true})
defineProps<{ busy: boolean; cancelling: boolean; shortcut: string }>()
defineEmits<{ compile: []; cancel: [] }>()

function update(event: Event) {
  const input = event.target as HTMLInputElement
  if (input.validity.valid) size.value = input.valueAsNumber
  input.value = formatPointSize(size.value)
}
</script>

<template>
  <footer>
    <label>字号
      <span class="size">
        <input type="number" min="1" max="512" step="0.5" required :value="formatPointSize(size)" @change="update"
          @keydown.enter="($event.target as HTMLInputElement).blur()" aria-label="公式字号"/>
        <span>pt</span>
      </span>
    </label>
    <label>颜色 <input type="color" v-model="color" aria-label="公式颜色"/></label>
    <button class="compile" :disabled="cancelling" :class="{ busy }"
      :title="busy ? '取消编译' : '使用 XeLaTeX 编译可信源码（' + shortcut + '）'"
      @click="busy ? $emit('cancel') : $emit('compile')">
      {{ cancelling ? '取消中…' : busy ? '取消' : 'LaTeX' }}
    </button>
  </footer>
</template>

<style scoped>
footer, label, .size { display: flex; align-items: center; }
footer { gap: clamp(10px, 5vw, 24px); font-size: 12px; }
label { gap: 6px; }
.size, footer input[type=color] {
  background: var(--input); border: 1px solid var(--border); border-radius: 5px;
  height: 24px;
}
.size { padding: 0 5px; gap: 2px; }
.size:focus-within { outline: 2px solid var(--accent); }
footer input[type=number] {
  width: calc(4ch + 20px); min-height: 0; height: 100%; padding: 0; background: transparent; border: none; outline: none;
  font-variant-numeric: tabular-nums;
}
.size span { color: var(--muted); font-size: 12px; }
footer input[type=color] { width: 46px; padding: 3px; }
input[type=color]::-webkit-color-swatch-wrapper { padding: 0; }
input[type=color]::-webkit-color-swatch { border-radius: 3px; border: 1px solid #0002; }
.compile {
  margin-left: auto; width: 76px; padding: 0 6px; font-size: 12px; font-weight: 500;
  background: var(--accent); color: var(--accent-fg); border-radius: 5px; height: 24px;
}
.compile:hover:enabled { background: color-mix(in srgb, var(--accent), black 8%); }
.compile.busy, .compile.busy:hover { color: var(--text); background: var(--control); }
.busy:enabled::before {
  content: ''; display: inline-block; width: 9px; height: 9px; margin-right: 6px;
  border-radius: 50%; border: 1.5px solid var(--muted); border-right-color: transparent;
}
@media (prefers-reduced-motion: no-preference) {
  .busy:enabled::before { animation: spin .85s linear infinite; }
}
@keyframes spin { to { transform: rotate(360deg); } }
</style>

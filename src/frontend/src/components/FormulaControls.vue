<script setup lang="ts">
const size = defineModel<number>('size', {required:true})
const color = defineModel<string>('color', {required:true})
const compileHint = '编译引擎尚未接入，修改源码不会更新预览'

function update(event: Event) {
  const input = event.target as HTMLInputElement
  if (input.validity.valid) size.value = input.valueAsNumber
  input.value = String(size.value)
}
</script>

<template>
  <footer>
    <label>字号
      <span class="size">
        <input type="number" min="1" max="512" step="0.5" required :value="size" @change="update"
          @keydown.enter="($event.target as HTMLInputElement).blur()" aria-label="公式字号"/>
        <span>pt</span>
      </span>
    </label>
    <label>颜色 <input type="color" v-model="color" aria-label="公式颜色"/></label>
    <span class="compile" :title="compileHint" tabindex="0" :aria-label="compileHint">
      <button disabled aria-label="LaTeX，编译引擎尚未接入">LaTeX</button>
    </span>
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
.size { padding: 0 6px; gap: 4px; }
.size:focus-within { outline: 2px solid var(--accent); }
footer input[type=number] {
  width: 55px; min-height: 0; height: 100%; padding: 0; background: transparent; border: none; outline: none;
  font-variant-numeric: tabular-nums;
}
.size span { color: var(--muted); font-size: 12px; }
footer input[type=color] { width: 46px; padding: 3px; }
input[type=color]::-webkit-color-swatch-wrapper { padding: 0; }
input[type=color]::-webkit-color-swatch { border-radius: 3px; border: 1px solid #0002; }
.compile { margin-left: auto; position: relative; display: flex; }
.compile button {
  background: var(--accent); color: var(--accent-fg); border-radius: 5px; height: 24px;
  padding: 0 16px; font-weight: 500; font-size: 12px; pointer-events: none;
}
.compile:focus-visible::before {
  content: attr(title); position: absolute; bottom: 110%; right: 0; white-space: nowrap;
  background: var(--text); color: var(--input); padding: 4px 8px; border-radius: 6px;
}
</style>

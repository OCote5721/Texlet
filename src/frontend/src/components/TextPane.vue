<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'

const props = defineProps<{ label: string; autofocus?: boolean }>()
const value = defineModel<string>({required: true})
const field = ref<HTMLTextAreaElement>()
const scroll = ref(0)
const lines = computed(() => value.value.split('\n').length)

onMounted(() => { if (props.autofocus) field.value?.focus() })
</script>

<template>
  <div class="text-pane">
    <div class="gutter" aria-hidden="true">
      <div :style="{transform: 'translateY(-' + scroll + 'px)'}">
        <div v-for="n in lines" :key="n">{{n}}</div>
      </div>
    </div>
    <textarea ref="field" v-model="value" :aria-label="label" wrap="off" spellcheck="false"
      autocapitalize="off" autocomplete="off" autocorrect="off" @scroll="scroll=field?.scrollTop ?? 0" />
  </div>
</template>

<style scoped>
.text-pane {
  display: flex; min-height: 0; min-width: 0;
  overflow: hidden; border: 1px solid var(--border); border-radius: 5px;
  background: var(--input); font: 14px/21px ui-monospace, Menlo, Consolas, monospace;
}
.text-pane:focus-within { border-color: color-mix(in srgb, var(--text) 18%, var(--border)); }
.text-pane:has(textarea:focus-visible) .gutter { color: var(--text); }
.gutter {
  overflow: hidden; min-width: 34px; text-align: right; color: var(--muted);
  font-size: 11px; background: color-mix(in srgb, var(--panel) 52%, var(--input));
  border-right: 1px solid var(--divider);
}
.gutter > div { padding: var(--pane-inset, 8px) 8px 0; }
.text-pane textarea {
  width: 0; min-height: 0; flex: 1; resize: none; padding: var(--pane-inset, 8px) 10px; background: transparent;
  font: inherit; border: none; outline: none; tab-size: 2; color: var(--text);
  white-space: pre; overflow: auto; overscroll-behavior: none; caret-color: var(--accent);
}
</style>

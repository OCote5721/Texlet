<script setup lang="ts">
import { onUnmounted, ref } from 'vue'
import { Browser, Events } from '@wailsio/runtime'
import type { Product } from '../bridge'
import license from '../../../../LICENSE?raw'

defineProps<{ app: Product }>()
const repository = 'https://github.com/OCote5721/Texlet'
const failed = ref(false)
const dialog = ref<HTMLDialogElement>()

async function openRepository() {
  failed.value = false
  try { await Browser.OpenURL(repository) }
  catch { failed.value = true }
}

// Closing the settings window hides its WebView. Never leave a modal over a reopened pane.
const offOpen = Events.On('settings:open', () => {
  dialog.value?.close()
  failed.value = false
})
onUnmounted(offOpen)
</script>

<template>
  <div class="about-heading">
    <img src="/mark.svg" width="96" height="96" alt="">
    <h2>{{ app.name }}</h2>
    <div class="version-row">
      <strong>{{ app.version }}</strong>
      <span class="channel" :data-channel="app.channel.toLowerCase()">{{ app.channel }}</span>
      <span class="subtle">Build {{ app.build }}</span>
    </div>
    <div class="links">
      <a :href="repository" @click.prevent="openRepository">GitHub</a>
      <span aria-hidden="true">·</span>
      <button class="text-link" aria-haspopup="dialog" @click="dialog?.showModal()">开源协议 (GPL-3.0)</button>
    </div>
    <div v-if="failed" role="alert" class="alert">请在浏览器中打开 {{ repository }}</div>
  </div>
  <dialog ref="dialog" aria-labelledby="license-title">
    <header>
      <strong id="license-title">开源协议 · GNU GPL v3</strong>
      <button autofocus @click="dialog?.close()">完成</button>
    </header>
    <pre tabindex="0">{{ license }}</pre>
  </dialog>
</template>

<style scoped>
.links { display: flex; align-items: center; gap: 6px; color: var(--muted); }
.links a, .links .text-link {
  background: none;
  color: var(--link);
  text-decoration: none;
  border: 0;
  border-radius: 3px;
  font: inherit;
  padding: 3px;
  cursor: pointer;
}
.links a:hover, .links .text-link:hover { text-decoration: underline; background: none; }
dialog[open] {
  display: flex;
  flex-direction: column;
  width: min(720px, 94vw);
  height: min(760px, 92vh);
  padding: 0;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--surface);
  color: var(--text);
  box-shadow: 0 10px 32px #0003;
}
dialog::backdrop { background: #0003; }
header { display: flex; align-items: center; justify-content: space-between; padding: 10px 16px; border-bottom: 1px solid var(--divider); }
pre {
  margin: 0;
  padding: 12px 16px;
  overflow: auto;
  overscroll-behavior: contain;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  font: 12px/1.5 ui-monospace, Consolas, monospace;
}
</style>

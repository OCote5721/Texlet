<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { Window } from '@wailsio/runtime'

defineProps<{ title: string; completion: boolean }>()
defineEmits<{ toggleCompletion: [] }>()
const pinned = ref(false)
const changing = ref(false)
const maximised = ref(false)
const error = ref('')

async function togglePin() {
  if (changing.value) return
  changing.value = true
  try {
    await Window.SetAlwaysOnTop(!pinned.value)
    pinned.value = !pinned.value
    error.value = ''
  } catch {
    error.value = '无法调整置顶状态，请重试'
  } finally {
    changing.value = false
  }
}

async function syncSize() {
  maximised.value = await Window.IsMaximised()
}
onMounted(() => {
  void syncSize()
  window.addEventListener('resize', syncSize)
})
onUnmounted(() => window.removeEventListener('resize', syncSize))
</script>

<template>
  <header class="caption">
    <div class="title" @dblclick="Window.ToggleMaximise()">
      <img src="/mark.svg" width="16" height="16" alt="" draggable="false">
      <span>{{ title }}</span>
    </div>
    <button class="completion" :title="completion ? '关闭此窗口的自动补全' : '开启此窗口的自动补全'"
      aria-label="自动补全" :aria-pressed="completion" @click="$emit('toggleCompletion')">
      <svg viewBox="0 0 16 16" aria-hidden="true">
        <path d="M1 3h14M1 7h8M1 11h5"/>
        <path :d="completion ? 'M8 11l2 2 5-5' : 'M9 11h6'"/>
      </svg>
    </button>
    <button class="pin" :title="pinned ? '取消置顶' : '置顶此窗口'" aria-label="置顶此窗口"
      :aria-pressed="pinned" @click="togglePin">
      <svg viewBox="0 0 16 16" width="15" height="15" aria-hidden="true">
        <path d="M9 1.5 14.5 7l-1.6.5-3.2 3.2.1 2.4-6.9-6.9 2.4.1 3.2-3.2Z"/>
        <path d="M6.3 9.7 2 14"/>
      </svg>
    </button>
    <button title="最小化" aria-label="最小化" @click="Window.Minimise()">
      <svg viewBox="0 0 12 12" aria-hidden="true"><path d="M1 6.5h10"/></svg>
    </button>
    <button :title="maximised ? '还原' : '最大化'" :aria-label="maximised ? '还原' : '最大化'" @click="Window.ToggleMaximise()">
      <svg viewBox="0 0 12 12" aria-hidden="true">
        <path v-if="maximised" d="M3.5 3.5v-2h7v7h-2M1.5 3.5h7v7h-7z"/>
        <path v-else d="M1.5 1.5h9v9h-9z"/>
      </svg>
    </button>
    <button class="close" title="关闭" aria-label="关闭" @click="Window.Close()">
      <svg viewBox="0 0 12 12" aria-hidden="true"><path d="m1 1 10 10M1 11 11 1"/></svg>
    </button>
  </header>
  <div v-if="error" role="alert" class="alert">{{ error }}</div>
</template>

<style scoped>
.caption { display: flex; flex: none; height: 32px; }
.title {
  --wails-draggable: drag;
  display: flex;
  flex: 1;
  align-items: center;
  gap: 9px;
  min-width: 0;
  padding-left: 12px;
  font-size: 12px;
}
.title span { overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.title > * { pointer-events: none; }
.caption button {
  display: grid;
  place-items: center;
  width: 46px;
  border: 0;
  padding: 0;
  border-radius: 0;
  background: transparent;
  outline-offset: -3px;
}
.caption button:hover { background: color-mix(in srgb, currentColor 8%, transparent); }
.caption .close:hover { background: #c42b1c; color: white; }
.caption button:active { opacity: .7; }
svg { stroke: currentColor; fill: none; width: 12px; height: 12px; }
.caption .completion, .caption .pin { width: 32px; color: var(--muted); }
.caption .completion[aria-pressed=true], .caption .pin[aria-pressed=true] { color: var(--accent); }
.completion svg { width: 16px; height: 16px; stroke-width: 1.4; stroke-linecap: round; }
.pin svg { width: 15px; height: 15px; stroke-linejoin: round; stroke-linecap: round; stroke-width: 1.25; }
.pin[aria-pressed=true] path:first-child { fill: currentColor; }
@media (forced-colors: active) {
  .caption button:hover { background: Highlight; color: HighlightText; }
}
</style>

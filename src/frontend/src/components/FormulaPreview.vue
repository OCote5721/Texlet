<script setup lang="ts">
import { ref } from 'vue'
const zoom = ref(100)
</script>

<template>
  <section class="preview" aria-label="静态公式预览">
    <div class="canvas">
      <img src="/sample.svg" alt="E 等于 m c 平方" draggable="false" :style="{width: zoom + 'px'}">
    </div>
    <span class="sample" title="编译引擎尚未接入，修改源码不会更新预览">静态示例</span>
    <div class="zoom" role="group" aria-label="预览缩放">
      <button :disabled="zoom<=25" aria-label="缩小" @click="zoom-=25">−</button>
      <button title="恢复实际大小" aria-live="polite" @click="zoom=100">{{ zoom }}%</button>
      <button :disabled="zoom>=400" aria-label="放大" @click="zoom+=25">+</button>
    </div>
  </section>
</template>

<style scoped>
.preview {
  position: relative;
  background: white;
  color: #222;
  border-radius: 9px;
  border: 1px solid #0002;
  box-shadow: 0 1px 2px #00000008;
  color-scheme: light;
  overflow: hidden;
}
.canvas { position: absolute; inset: 0; display: flex; overflow: auto; }
.canvas img { margin: auto; flex: none; height: auto; }
.sample {
  position: absolute; bottom: 9px; left: 11px; font-size: 11px; color: #75757a;
}
.zoom {
  position: absolute; right: 9px; bottom: 9px; display: flex; align-items: center;
  padding: 2px; border-radius: 9px; background: #f6f6f8ed; backdrop-filter: blur(9px);
  box-shadow: 0 1px 5px #0002, 0 0 0 1px #0001; opacity: 0; pointer-events: none;
}
@media (prefers-reduced-motion: no-preference) { .zoom { transition: opacity 140ms; } }
.preview:hover .zoom, .zoom:has(:focus-visible) { opacity: 1; pointer-events: auto; }
.zoom button { padding: 0; width: 26px; background: transparent; font-size: 17px; }
.zoom button:nth-child(2) { width: 45px; font-size: 12px; font-variant-numeric: tabular-nums; }
.zoom button:hover:enabled { background: #0001; }
</style>

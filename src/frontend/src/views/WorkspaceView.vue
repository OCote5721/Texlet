<script setup lang="ts">
import { ref } from 'vue'
import FormulaPreview from '../components/FormulaPreview.vue'
import SourceEditor from '../components/SourceEditor.vue'
import ModeSelector from '../components/ModeSelector.vue'
import FormulaControls from '../components/FormulaControls.vue'

const body = ref('E=mc^2')
const preamble = ref(String.raw`\documentclass[10pt]{article}
\usepackage{amsmath}
\usepackage{amssymb}
\usepackage{xcolor}`)
const mode = ref('Display')
const auto = ref(false)
const size = ref(20)
const color = ref('#000000')
</script>

<template>
  <main class="workbench">
    <div class="panels">
      <FormulaPreview />
      <SourceEditor v-model:source="body" v-model:preamble="preamble" />
    </div>
    <ModeSelector v-model:mode="mode" v-model:auto="auto" />
    <FormulaControls v-model:size="size" v-model:color="color" />
  </main>
</template>

<style scoped>
.workbench {
  display: flex;
  flex-direction: column;
  min-height: 0;
  flex: 1;
  gap: 13px;
  padding: 14px 16px 16px;
}
.panels {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template: repeat(2, minmax(0, 1fr)) / minmax(0, 1fr);
}
@media (max-height: 450px) {
  .workbench { gap: 9px; padding-block: 10px; }
}
</style>

<script setup lang="ts">
defineProps<{ label: string, fluent: boolean, modelValue: boolean, disabled?: boolean }>()
defineEmits<{ 'update:modelValue': [value:boolean] }>()
</script>
<template>
  <div class="setting-row fluent-row">
    <span class="setting-label">{{ label }}</span>
    <fluent-switch v-if="fluent" :aria-label="label" :checked.prop="modelValue" :disabled.prop="!!disabled"
      @change="$emit('update:modelValue', ($event.target as HTMLInputElement).checked)"/>
    <input v-else type="checkbox" role="switch" :aria-label="label" :checked="modelValue" :disabled="disabled"
      @change="$emit('update:modelValue', ($event.target as HTMLInputElement).checked)"/>
  </div>
</template>

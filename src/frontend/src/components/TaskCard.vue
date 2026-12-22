<script setup lang="ts">
defineProps<{ title:string, detail:string, percent:number, status:'running'|'paused'|'completed'|'failed' }>()
</script>
<template>
  <article class="task-card" :data-status="status" :data-transferring="status==='running'">
    <div class="spread"><strong>{{ title }}</strong><slot/></div>
    <div class="progress" role="progressbar" :aria-label="title" :aria-valuenow="percent">
      <span :style="{width:percent+'%'}"/>
    </div>
    <p class="subtle">{{ detail }} · {{ percent }}%</p>
  </article>
</template>

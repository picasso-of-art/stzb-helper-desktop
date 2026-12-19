<script setup>
import { NAlert, NCard } from 'naive-ui'

defineProps({
  title: { type: String, default: '' },
  desc: { type: String, default: '' }
})
</script>

<template>
  <div class="page-card">
    <n-card :title="title">
      <template #header-extra>
        <span style="font-size: 12px; opacity: 0.6">待重建</span>
      </template>
      <p v-if="desc" style="margin: 0 0 14px; font-size: 13px; opacity: 0.75">{{ desc }}</p>
      <n-alert type="info" :show-icon="false">
        该页面尚未从原版 bundle 还原为源码组件。路由、侧边栏与后端接口均已就绪，
        可参照 <code>pages/TeamUser.vue</code> 的写法直接实现，或从侧边栏中移除本项。
      </n-alert>
    </n-card>
  </div>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { NButton, NCard, NInput, NSpace, NTag, useMessage } from 'naive-ui'
import { api } from '../api'

const message = useMessage()
const logs = ref([])
const loading = ref(false)
const autoRefresh = ref(false)
const keyword = ref('')
let timer = null

const filtered = computed(() => {
  const k = keyword.value.trim()
  if (!k) return logs.value
  return logs.value.filter((l) => l.includes(k))
})

async function load () {
  loading.value = true
  try {
    const res = await api.GetLogs()
    if (res.code === 200 && Array.isArray(res.data)) logs.value = res.data
    else message.error(res.msg || '读取日志失败')
  } finally {
    loading.value = false
  }
}

function toggleAuto () {
  autoRefresh.value = !autoRefresh.value
  if (autoRefresh.value) {
    timer = setInterval(load, 3000)
  } else if (timer) {
    clearInterval(timer)
    timer = null
  }
}

onMounted(load)
onUnmounted(() => { if (timer) clearInterval(timer) })
</script>

<template>
  <div class="page-logs" style="display: flex; flex-direction: column; gap: 16px">
    <n-card class="page-card" size="small">
      <n-space align="center">
        <n-tag size="small" :bordered="false">共 {{ logs.length }} 条</n-tag>
        <n-button size="small" :loading="loading" @click="load">刷新</n-button>
        <n-button size="small" :type="autoRefresh ? 'primary' : 'default'" @click="toggleAuto">
          {{ autoRefresh ? '停止自动刷新' : '自动刷新' }}
        </n-button>
        <n-input v-model:value="keyword" size="small" placeholder="过滤关键字..." clearable style="width: 220px" />
      </n-space>
    </n-card>

    <n-card class="page-card">
      <pre
        style="margin: 0; max-height: 66vh; overflow: auto; white-space: pre-wrap; word-break: break-all; font-family: 'Cascadia Code', Consolas, monospace; font-size: 12px; line-height: 1.6"
      >{{ filtered.length ? filtered.join('\n') : '暂无日志' }}</pre>
    </n-card>
  </div>
</template>

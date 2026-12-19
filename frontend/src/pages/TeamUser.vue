<script setup>
import { computed, onMounted, ref } from 'vue'
import { NButton, NCard, NDataTable, NInput, NSpace, NTag, useMessage } from 'naive-ui'
import { api } from '../api'

const message = useMessage()
const members = ref([])
const loading = ref(false)
const keyword = ref('')

function fmtTime (v) {
  if (!v) return '—'
  const ms = v > 1e12 ? v : v * 1000
  return new Date(ms).toLocaleDateString('zh-CN')
}

const filtered = computed(() => {
  const k = keyword.value.trim()
  if (!k) return members.value
  return members.value.filter((m) =>
    (m.name || '').includes(k) || (m.group || '').includes(k)
  )
})

const columns = [
  { title: '名称', key: 'name', width: 160 },
  {
    title: '分组', key: 'group', width: 110,
    render: (r) => r.group || '未分组'
  },
  { title: '势力', key: 'power', width: 100, align: 'right', render: (r) => (r.power || 0).toLocaleString() },
  { title: '武勋', key: 'wu', width: 110, align: 'right', render: (r) => (r.wu || 0).toLocaleString() },
  { title: '总贡献', key: 'contribute_total', width: 110, align: 'right', render: (r) => (r.contribute_total || 0).toLocaleString() },
  { title: '周贡献', key: 'contribute_week', width: 110, align: 'right', render: (r) => (r.contribute_week || 0).toLocaleString() },
  { title: '坐标', key: 'pos', width: 120, render: (r) => (r.pos ? String(r.pos) : '—') },
  { title: '进盟时间', key: 'join_time', width: 120, render: (r) => fmtTime(r.join_time) }
]

async function load () {
  loading.value = true
  try {
    const res = await api.GetTeamUser()
    if (res.code === 200 && Array.isArray(res.data)) members.value = res.data
    else message.error(res.msg || '读取同盟成员失败')
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page-teamuser" style="display: flex; flex-direction: column; gap: 12px">
    <n-card class="page-card" size="small">
      <n-space align="center" justify="space-between">
        <n-space align="center">
          <span style="font-size: 16px; font-weight: 600">同盟成员</span>
          <n-tag size="small" :bordered="false">成员数量 {{ members.length }}</n-tag>
        </n-space>
        <n-space align="center">
          <n-input v-model:value="keyword" size="small" placeholder="搜索成员或分组..." clearable style="width: 220px" />
          <n-button size="small" :loading="loading" @click="load">刷新</n-button>
        </n-space>
      </n-space>
    </n-card>

    <n-card class="page-card" size="small">
      <n-data-table
        :columns="columns"
        :data="filtered"
        :loading="loading"
        :bordered="false"
        size="small"
        :pagination="{ pageSize: 20, showSizePicker: true, pageSizes: [20, 50, 100] }"
      />
    </n-card>
  </div>
</template>

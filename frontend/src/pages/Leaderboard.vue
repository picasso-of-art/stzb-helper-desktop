<script setup>
import { computed, h, onMounted, ref } from 'vue'
import { NButton, NCard, NDataTable, NEmpty, NSpace, NTag, useMessage } from 'naive-ui'
import { api } from '../api'

const message = useMessage()

const snap = ref({ kind: 'power', updated_at: 0, total: 0, self: null, rows: [], region_stat: [] })
const loading = ref(false)

// 州名：5~13 取自原版前端；原版未定义 1~4，按 司隶/兖州/豫州/雍州 补齐
const REGION_NAMES = {
  1: '司隶', 2: '兖州', 3: '豫州', 4: '雍州',
  5: '冀州', 6: '青州', 7: '徐州', 8: '扬州',
  9: '并州', 10: '凉州', 11: '益州', 12: '幽州', 13: '荆州'
}

function regionName (row) {
  if (row.region_name) return row.region_name
  return REGION_NAMES[row.region] || (row.region ? `州 ${row.region}` : '—')
}

function fmtTime (v) {
  if (!v) return '--'
  const ms = v > 1e12 ? v : v * 1000
  return new Date(ms).toLocaleString('zh-CN')
}

const columns = [
  { title: '排名', key: 'rank', width: 90, align: 'right' },
  { title: '玩家', key: 'name', width: 220 },
  {
    title: '势力',
    key: 'power',
    align: 'right',
    render: (r) => (r.power || 0).toLocaleString()
  },
  {
    title: '州',
    key: 'region',
    width: 120,
    render: (r) => h(NTag, { size: 'small', bordered: false }, () => regionName(r))
  }
]

const regionTop = computed(() => {
  const list = (snap.value.region_stat || []).slice().sort((a, b) => b.count - a.count)
  return list.map((r) => ({ ...r, name: REGION_NAMES[r.region] || `州 ${r.region}` }))
})

async function load () {
  loading.value = true
  try {
    const res = await api.GetLeaderboardData('power')
    if (res.code === 200 && res.data) {
      snap.value = {
        kind: 'power',
        updated_at: res.data.updated_at || 0,
        total: res.data.total || 0,
        self: res.data.self || null,
        rows: res.data.rows || [],
        region_stat: res.data.region_stat || []
      }
    } else {
      message.error(res.msg || '读取排行榜失败')
    }
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div style="display: flex; flex-direction: column; gap: 16px">
    <n-card class="page-card" size="small">
      <n-space align="center">
        <span style="font-size: 16px; font-weight: 600">势力榜</span>
        <n-tag size="small" :bordered="false">总人数 {{ snap.total }}</n-tag>
        <n-tag size="small" :bordered="false" type="info">更新于 {{ fmtTime(snap.updated_at) }}</n-tag>
        <n-button size="small" :loading="loading" @click="load">刷新</n-button>
      </n-space>
    </n-card>

    <div style="display: grid; grid-template-columns: 240px minmax(0,1fr); gap: 16px; align-items: start">
      <n-card class="page-card" size="small" title="州分布">
        <n-empty v-if="!regionTop.length" description="暂无分布数据" size="small" style="padding: 20px 0" />
        <div v-else style="display: flex; flex-direction: column; gap: 8px">
          <div
            v-for="r in regionTop"
            :key="r.region"
            style="display: flex; align-items: center; justify-content: space-between; font-size: 13px"
          >
            <span>{{ r.name }}</span>
            <span>{{ r.count }} 人 · {{ (r.percent || 0).toFixed(1) }}%</span>
          </div>
        </div>
      </n-card>

      <n-card class="page-card">
        <n-data-table
          :columns="columns"
          :data="snap.rows"
          :loading="loading"
          :bordered="false"
          size="small"
          :pagination="{ pageSize: 20 }"
        />
      </n-card>
    </div>
  </div>
</template>

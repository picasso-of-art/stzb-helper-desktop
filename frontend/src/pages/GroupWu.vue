<script setup>
import { computed, h, onMounted, ref } from 'vue'
import {
  NButton, NCard, NDataTable, NModal, NSelect, NSpace, NTag, useMessage
} from 'naive-ui'
import { api } from '../api'

const message = useMessage()

const rows = ref([])
const members = ref([])
const groups = ref([])
const groupFilter = ref(null)
const loading = ref(false)

// 分组详情弹窗
const showDetail = ref(false)
const detailGroup = ref('')

// 按分组索引成员
const membersByGroup = computed(() => {
  const map = new Map()
  for (const m of members.value) {
    const g = m.group || '未分组'
    if (!map.has(g)) map.set(g, [])
    map.get(g).push(m)
  }
  return map
})

const detailMembers = computed(() => membersByGroup.value.get(detailGroup.value) || [])

const filtered = computed(() => {
  if (!groupFilter.value) return rows.value
  return rows.value.filter((r) => r.group === groupFilter.value)
})

const totals = computed(() => {
  const list = filtered.value
  const count = list.reduce((s, r) => s + (r.member_count || 0), 0)
  const wu = list.reduce((s, r) => s + (r.total_wu || 0), 0)
  return { count, wu, avg: count ? wu / count : 0 }
})

const groupColumns = [
  { title: '分组名称', key: 'group', width: 160 },
  { title: '人数', key: 'member_count', width: 90, align: 'right' },
  {
    title: '总武勋', key: 'total_wu', align: 'right',
    render: (r) => (r.total_wu || 0).toLocaleString()
  },
  {
    title: '平均武勋', key: 'average_wu', align: 'right',
    render: (r) => Math.round(r.average_wu || 0).toLocaleString()
  },
  {
    title: '0 武勋人数', key: 'zero_wu_count', width: 110, align: 'right',
    render: (r) => h('span', { style: r.zero_wu_count ? 'color:#ef4444;font-weight:600' : '' }, String(r.zero_wu_count ?? 0))
  },
  {
    title: '成员', key: 'actions', width: 100,
    render: (r) => h(
      NButton,
      {
        size: 'tiny',
        onClick: () => { detailGroup.value = r.group || '未分组'; showDetail.value = true }
      },
      () => '查看成员'
    )
  }
]

const memberColumns = [
  { title: '名称', key: 'name', width: 150 },
  { title: '势力', key: 'power', width: 100, align: 'right', render: (r) => (r.power || 0).toLocaleString() },
  { title: '武勋', key: 'wu', width: 110, align: 'right', render: (r) => (r.wu || 0).toLocaleString() },
  { title: '总贡献', key: 'contribute_total', width: 110, align: 'right', render: (r) => (r.contribute_total || 0).toLocaleString() },
  { title: '周贡献', key: 'contribute_week', width: 110, align: 'right', render: (r) => (r.contribute_week || 0).toLocaleString() }
]

const detailSorted = computed(() =>
  detailMembers.value.slice().sort((a, b) => (b.wu || 0) - (a.wu || 0))
)

async function load () {
  loading.value = true
  try {
    const res = await api.GetGroupWu()
    if (res.code === 200 && Array.isArray(res.data)) rows.value = res.data
    else message.error(res.msg || '获取分组武勋数据失败')

    const g = await api.GetTeamGroup()
    if (g.code === 200 && Array.isArray(g.data)) {
      groups.value = g.data.map((name) => ({ label: name, value: name }))
    }

    const m = await api.GetTeamUser()
    if (m.code === 200 && Array.isArray(m.data)) members.value = m.data
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page-group-wu" style="display: flex; flex-direction: column; gap: 16px">
    <n-space>
      <n-card size="small" :bordered="true" style="min-width: 150px">
        <div class="stat-label">总人数</div>
        <div class="stat-number">{{ totals.count }}</div>
      </n-card>
      <n-card size="small" :bordered="true" style="min-width: 190px">
        <div class="stat-label">总武勋</div>
        <div class="stat-number">{{ totals.wu.toLocaleString() }}</div>
      </n-card>
      <n-card size="small" :bordered="true" style="min-width: 190px">
        <div class="stat-label">平均武勋</div>
        <div class="stat-number">{{ Math.round(totals.avg).toLocaleString() }}</div>
      </n-card>
    </n-space>

    <n-card class="page-card" title="分组武勋">
      <template #header-extra>
        <n-space>
          <n-select
            v-model:value="groupFilter"
            :options="groups"
            placeholder="全部分组"
            clearable
            style="width: 180px"
          />
          <n-button :loading="loading" @click="load">刷新</n-button>
        </n-space>
      </template>
      <n-data-table
        :columns="groupColumns"
        :data="filtered"
        :loading="loading"
        :bordered="false"
        size="small"
        :pagination="{ pageSize: 20 }"
      />
    </n-card>

    <n-modal
      v-model:show="showDetail"
      preset="card"
      :title="`${detailGroup} · 成员明细（${detailMembers.length} 人）`"
      style="width: 760px"
    >
      <n-data-table
        :columns="memberColumns"
        :data="detailSorted"
        :bordered="false"
        size="small"
        :pagination="{ pageSize: 15 }"
        :max-height="440"
      />
    </n-modal>
  </div>
</template>

<style scoped>
.stat-label { font-size: 13px; color: var(--color-text-secondary); margin-bottom: 4px; }
.stat-number { font-size: 22px; font-weight: 600; color: var(--color-text); }
</style>

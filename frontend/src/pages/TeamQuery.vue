<script setup>
import { computed, h, onMounted, ref } from 'vue'
import {
  NButton, NCard, NDataTable, NInput, NInputNumber, NSpace, NTag, useMessage
} from 'naive-ui'
import { api } from '../api'
import { useHeroNames } from '../composables/heroNames'

const message = useMessage()
const { ensure: ensureHeroNames, heroName, hasName } = useHeroNames()

const name = ref('')
const union = ref('')
const idu = ref('')
const page = ref(1)
const pageSize = ref(20)

const rows = ref([])
const total = ref(0)
const loading = ref(false)

function heroCell (id, level, star) {
  if (!id) return '—'
  const label = heroName(id)
  return h('div', { style: 'line-height:1.35', title: hasName(id) ? `ID ${id}` : '' }, [
    h('div', { style: 'font-weight:600' }, label),
    h('div', { style: 'font-size:11px;opacity:.65' }, `Lv.${level ?? 0} · ${star ?? 0}★`)
  ])
}

const columns = [
  { title: '玩家', key: 'player_name', width: 150, fixed: 'left' },
  { title: '大营', key: 'hero1_id', width: 110, render: (r) => heroCell(r.hero1_id, r.hero1_level, r.hero1_star) },
  { title: '中军', key: 'hero2_id', width: 110, render: (r) => heroCell(r.hero2_id, r.hero2_level, r.hero2_star) },
  { title: '前锋', key: 'hero3_id', width: 110, render: (r) => heroCell(r.hero3_id, r.hero3_level, r.hero3_star) },
  { title: '总星级', key: 'total_star', width: 90, align: 'right' },
  { title: '兵力', key: 'hp', width: 100, align: 'right', render: (r) => (r.hp || 0).toLocaleString() },
  {
    title: '定位', key: 'role', width: 90,
    render: (r) => h(NTag, { size: 'small', type: r.role === 'attack' ? 'error' : 'info' }, () => (r.role === 'attack' ? '攻方' : '守方'))
  },
  { title: '战报ID', key: 'battle_id', width: 110 },
  { title: '时间', key: 'time', width: 170, render: (r) => fmtTime(r.time) },
  { title: 'IDU', key: 'idu', ellipsis: { tooltip: true } }
]

function fmtTime (v) {
  if (!v) return '--'
  const ms = v > 1e12 ? v : v * 1000
  return new Date(ms).toLocaleString('zh-CN')
}

const pagination = computed(() => ({
  page: page.value,
  pageSize: pageSize.value,
  itemCount: total.value,
  showSizePicker: true,
  pageSizes: [20, 50, 100],
  onChange: (p) => { page.value = p; load() },
  onUpdatePageSize: (s) => { pageSize.value = s; page.value = 1; load() }
}))

async function load () {
  loading.value = true
  try {
    const res = await api.GetPlayerTeam(name.value, union.value, idu.value, page.value, pageSize.value)
    if (res.code === 200 && res.data) {
      rows.value = res.data.list || []
      total.value = res.data.total || 0
    } else {
      rows.value = []
      total.value = 0
      message.error(res.msg || '查询玩家队伍失败')
    }
  } finally {
    loading.value = false
  }
}

function reset () {
  name.value = ''
  union.value = ''
  idu.value = ''
  page.value = 1
  load()
}

onMounted(async () => {
  await ensureHeroNames()
  load()
})
</script>

<template>
  <div class="page-teamquery" style="display: flex; flex-direction: column; gap: 16px">
    <n-card class="page-card" size="small">
      <n-space align="center">
        <n-input v-model:value="name" placeholder="玩家名称" style="width: 160px" clearable @keyup.enter="load" />
        <n-input v-model:value="union" placeholder="同盟名称" style="width: 160px" clearable @keyup.enter="load" />
        <n-input v-model:value="idu" placeholder="队伍 ID" style="width: 160px" clearable @keyup.enter="load" />
        <n-button type="primary" :loading="loading" @click="page = 1; load()">查询</n-button>
        <n-button @click="reset">重置</n-button>
        <n-tag size="small" :bordered="false">共 {{ total }} 条</n-tag>
      </n-space>
    </n-card>

    <n-card class="page-card">
      <n-data-table
        :columns="columns"
        :data="rows"
        :loading="loading"
        :pagination="pagination"
        :bordered="false"
        size="small"
        :scroll-x="1300"
      />
    </n-card>
  </div>
</template>

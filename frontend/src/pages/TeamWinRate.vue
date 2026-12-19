<script setup>
import { computed, h, onMounted, ref } from 'vue'
import {
  NButton, NCard, NDataTable, NInput, NInputNumber, NRadioButton, NRadioGroup,
  NSpace, NTag, useMessage
} from 'naive-ui'
import { api } from '../api'
import { useHeroNames } from '../composables/heroNames'

const message = useMessage()
const { ensure: ensureHeroNames, heroName } = useHeroNames()

function teamLabel (r) {
  return `${heroName(r.hero1_id)} / ${heroName(r.hero2_id)} / ${heroName(r.hero3_id)}`
}

const mode = ref('team') // 'team' = 按队伍, 'player' = 按玩家
const name = ref('')
const union = ref('')
const idu = ref('')
const minLevel = ref(30)
const minHp = ref(20000)
const page = ref(1)
const pageSize = ref(20)

const rows = ref([])
const total = ref(0)
const loading = ref(false)

function rateTag (v) {
  const rate = Number(v || 0)
  const type = rate >= 55 ? 'success' : rate >= 45 ? 'info' : 'error'
  return h('span', { style: 'font-weight:600' }, [`${rate.toFixed(1)}%`])
}

const teamColumns = [
  {
    title: '队伍', key: 'team', width: 230,
    render: (r) => h('div', { style: 'font-weight:600' }, teamLabel(r))
  },
  {
    title: '等级', key: 'levels', width: 120,
    render: (r) => `${r.hero1_level}/${r.hero2_level}/${r.hero3_level}`
  },
  {
    title: '星级', key: 'stars', width: 90,
    render: (r) => `${r.hero1_star}/${r.hero2_star}/${r.hero3_star}`
  },
  { title: '总星级', key: 'total_star', width: 90, align: 'right' },
  { title: '场次', key: 'total_battles', width: 80, align: 'right' },
  { title: '胜', key: 'win_count', width: 70, align: 'right' },
  { title: '负', key: 'loss_count', width: 70, align: 'right' },
  { title: '平', key: 'draw_count', width: 70, align: 'right' },
  { title: '胜率', key: 'win_rate', width: 90, align: 'right', render: (r) => rateTag(r.win_rate) },
  { title: '玩家', key: 'players', ellipsis: { tooltip: true } }
]

const playerColumns = [
  { title: '玩家', key: 'player_name', width: 150, fixed: 'left' },
  {
    title: '队伍', key: 'team', width: 230,
    render: (r) => h('div', { style: 'font-weight:600' }, teamLabel(r))
  },
  {
    title: '等级', key: 'levels', width: 120,
    render: (r) => `${r.hero1_level}/${r.hero2_level}/${r.hero3_level}`
  },
  { title: '场次', key: 'total_battles', width: 80, align: 'right' },
  { title: '胜', key: 'win_count', width: 70, align: 'right' },
  { title: '负', key: 'loss_count', width: 70, align: 'right' },
  { title: '平', key: 'draw_count', width: 70, align: 'right' },
  { title: '胜率', key: 'win_rate', width: 90, align: 'right', render: (r) => rateTag(r.win_rate) },
  { title: 'IDU', key: 'idu', ellipsis: { tooltip: true } }
]

const columns = computed(() => (mode.value === 'team' ? teamColumns : playerColumns))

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
    const fn = mode.value === 'team' ? api.GetTeamWinRateByTeam : api.GetTeamWinRate
    const res = await fn(name.value, union.value, idu.value, page.value, pageSize.value, minLevel.value, minHp.value)
    if (res.code === 200 && res.data) {
      rows.value = res.data.list || []
      total.value = res.data.total || 0
    } else {
      rows.value = []
      total.value = 0
      message.error(res.msg || '查询队伍胜率失败')
    }
  } finally {
    loading.value = false
  }
}

function switchMode (m) {
  mode.value = m
  page.value = 1
  load()
}

onMounted(async () => {
  await ensureHeroNames()
  load()
})
</script>

<template>
  <div class="page-teamwinrate" style="display: flex; flex-direction: column; gap: 16px">
    <n-card class="page-card" size="small">
      <div style="display: flex; flex-direction: column; gap: 12px">
        <n-space align="center">
          <n-radio-group :value="mode" size="small" @update:value="switchMode">
            <n-radio-button value="team">按队伍</n-radio-button>
            <n-radio-button value="player">按玩家</n-radio-button>
          </n-radio-group>
          <n-tag size="small" :bordered="false">共 {{ total }} 条</n-tag>
        </n-space>

        <n-space align="center">
          <n-input v-model:value="name" placeholder="玩家名称" style="width: 150px" clearable @keyup.enter="page = 1; load()" />
          <n-input v-model:value="union" placeholder="同盟名称" style="width: 150px" clearable @keyup.enter="page = 1; load()" />
          <n-input v-model:value="idu" placeholder="队伍 ID" style="width: 150px" clearable @keyup.enter="page = 1; load()" />
          <span style="font-size: 13px; opacity: 0.75">最低等级</span>
          <n-input-number v-model:value="minLevel" :min="1" :max="50" style="width: 100px" />
          <span style="font-size: 13px; opacity: 0.75">最低兵力</span>
          <n-input-number v-model:value="minHp" :min="0" :max="99999" :step="1000" style="width: 120px" />
          <n-button type="primary" :loading="loading" @click="page = 1; load()">查询</n-button>
        </n-space>
      </div>
    </n-card>

    <n-card class="page-card">
      <n-data-table
        :columns="columns"
        :data="rows"
        :loading="loading"
        :pagination="pagination"
        :bordered="false"
        size="small"
        :scroll-x="1200"
      />
    </n-card>
  </div>
</template>

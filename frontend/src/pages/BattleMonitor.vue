<script setup>
import { computed, h, onMounted, onUnmounted, reactive, ref } from 'vue'
import {
  NButton, NCard, NDataTable, NInput, NSelect, NSpace, NSwitch, NTag, useMessage
} from 'naive-ui'
import { api } from '../api'
import { useHeroNames } from '../composables/heroNames'
import { useRefNames } from '../composables/refNames'

const { ensure: ensureHeroNames, heroName, hasName } = useHeroNames()
const { ensure: ensureRefNames, skillName, heroName: refHeroName } = useRefNames()

const message = useMessage()
const snap = ref({ updated_at: 0, total: 0, active: 0, rows: [] })
const loading = ref(false)
const onlyPending = ref(false)

// 到达时间范围：'all' = 不限制，否则为分钟数
const range = ref('20')
const rangeOptions = [
  { label: '全部', value: 'all' },
  { label: '20 分钟内', value: '20' },
  { label: '10 分钟内', value: '10' }
]

// 排序：按到达时间（最近/最远优先）或按玩家名称
const sortMode = ref('near')
const sortOptions = [
  { label: '到达时间：最近优先', value: 'near' },
  { label: '到达时间：最远优先', value: 'far' },
  { label: '玩家名称', value: 'name' },
  { label: '有该队伍优先', value: 'hasTeam' }
]

// 玩家搜索 / 同盟筛选
const keyword = ref('')
const unionFilter = ref(null)

// 同盟下拉：记录里出现过的同盟自动收集
const unionOptions = computed(() => {
  const set = new Set()
  for (const r of snap.value.rows) {
    const u = (r.attack_union_name || '').trim()
    if (u) set.add(u)
  }
  return Array.from(set)
    .sort((a, b) => a.localeCompare(b, 'zh'))
    .map((u) => ({ label: u, value: u }))
})

// 自动刷新：页面在前台时每 3 秒静默拉一次数据
const autoRefresh = ref(true)
const POLL_MS = 3000

// 用一个定时刷新的 now 让过期的行自动消失
const nowSec = ref(Math.floor(Date.now() / 1000))
let ticker = null
let poller = null

const visibleRows = computed(() => {
  let rows = snap.value.rows

  // 只看未到达：到达时间还没到当前时刻
  if (onlyPending.value) {
    rows = rows.filter((r) => !r.arrive_time || r.arrive_time > nowSec.value)
  }

  if (unionFilter.value) {
    rows = rows.filter((r) => (r.attack_union_name || '').trim() === unionFilter.value)
  }

  const k = keyword.value.trim()
  if (k) {
    rows = rows.filter((r) =>
      (r.attacker_name || '').includes(k) ||
      (r.attack_union_name || '').includes(k) ||
      (r.wid_text || '').includes(k) ||
      (r.target_wid_text || '').includes(k)
    )
  }

  if (range.value !== 'all') {
    const limit = nowSec.value + Number(range.value) * 60
    rows = rows.filter((r) => !r.arrive_time || r.arrive_time <= limit)
  }

  // 排序：到达时间（最近/最远优先）、玩家名称、有队伍优先
  rows = rows.slice().sort((a, b) => {
    if (sortMode.value === 'hasTeam') {
      const ha = hasTeamInDB(a) ? 0 : 1
      const hb = hasTeamInDB(b) ? 0 : 1
      if (ha !== hb) return ha - hb
      return (a.arrive_time || 0) - (b.arrive_time || 0)
    }
    if (sortMode.value === 'name') {
      return String(a.attacker_name || '').localeCompare(String(b.attacker_name || ''), 'zh-Hans-CN')
    }
    const ta = a.arrive_time || 0
    const tb = b.arrive_time || 0
    return sortMode.value === 'near' ? ta - tb : tb - ta
  })

  return rows
})

function fmtTime (v) {
  if (!v) return '--'
  const ms = v > 1e12 ? v : v * 1000
  return new Date(ms).toLocaleString('zh-CN')
}

// ---- 展开行：拿玩家 ID 走「队伍查询」接口查 player_team ----
// 缓存：player_id -> { loading, list }
const teamCache = reactive(new Map())

// 由「结果」列的三角控制：同时只展开一行，点另一行时上一行收起
const expandedKeys = ref([])
const detailRow = ref(null)

// 展开键必须唯一：优先用主记录号，其次内部 id，最后用玩家+目标+到达时间
function rowKey (row) {
  if (!row) return ''
  if (row.main_id) return `m:${row.main_id}`
  if (row.id !== undefined && row.id !== null) return `i:${row.id}`
  return `k:${row.player_id || ''}-${row.target_wid || ''}-${row.arrive_time || ''}`
}

function toggleExpand (row) {
  const key = rowKey(row)
  if (detailRow.value && rowKey(detailRow.value) === key) {
    expandedKeys.value = []
    detailRow.value = null
    return
  }
  expandedKeys.value = [key]
  detailRow.value = row
  ensureTeam(row)
}

// 当前展开行的队伍明细（给表格下方的面板用）
const detailKey = computed(() => (detailRow.value ? teamKey(detailRow.value) : ''))
const detailEntry = computed(() => (detailKey.value ? teamCache.get(detailKey.value) : null))
const detailTeams = computed(() => {
  const e = detailEntry.value
  return e && !e.loading && Array.isArray(e.list) ? e.list : []
})
const detailLoading = computed(() => !detailEntry.value || detailEntry.value.loading)
const detailPlayer = computed(() => (detailRow.value ? (detailRow.value.attacker_name || '—') : ''))

// 结果列文案：查到队伍显示数量，查不到显示「数据库暂无该队伍」
// 结果列文案：
//   未展开时 —— 按后端（按 idu/玩家名匹配 player_team）的判断显示有没有队伍
//   展开后   —— 按队伍查询的实际结果条数显示
function resultText (row) {
  const key = teamKey(row)
  const entry = key ? teamCache.get(key) : null
  if (entry && !entry.loading) {
    return entry.list.length ? `数据库中有该队伍（${entry.list.length} 支）` : '数据库暂无该队伍'
  }
  if (entry && entry.loading) return '查询中...'

  const backend = String(row.result_text || row.result || '')
  const backendHasTeam = backend !== '' && backend !== '数据库暂无该队伍'
  return backendHasTeam ? '数据库中有该队伍' : '数据库暂无该队伍'
}

// 该行军的玩家在数据库里是否有队伍（排序用）
function hasTeamInDB (row) {
  const key = teamKey(row)
  const entry = key ? teamCache.get(key) : null
  if (entry && !entry.loading) return entry.list.length > 0
  const backend = String(row.result_text || row.result || '')
  return backend !== '' && backend !== '数据库暂无该队伍'
}

// 队伍查询用的缓存键：优先玩家名（更可靠），退回玩家 ID
function teamKey (row) {
  const name = String(row.attacker_name || '').trim()
  if (name) return `n:${name}`
  const pid = String(row.player_id || '').trim()
  return pid ? `i:${pid}` : ''
}

// 展开时用玩家名走「队伍查询」，列出他名下的所有队伍
function ensureTeam (row) {
  const key = teamKey(row)
  if (!key || teamCache.get(key)) return
  teamCache.set(key, { loading: true, list: [] })

  const name = String(row.attacker_name || '').trim()
  const union = String(row.attack_union_name || '').trim()
  const pid = String(row.player_id || '').trim()

  // 名字精确；名字为空时退回用 idu
  const args = name ? [name, '', '', 1, 50] : ['', '', pid, 1, 50]
  api.GetPlayerTeam(...args)
    .then((res) => {
      const list = res && res.code === 200 && res.data && Array.isArray(res.data.list) ? res.data.list : []
      teamCache.set(key, { loading: false, list })
    })
    .catch(() => teamCache.set(key, { loading: false, list }))
  void union
}

function expandItem (label, value) {
  return h('div', { style: 'display:flex;flex-direction:column;gap:4px' }, [
    h('div', { style: 'font-size:12px;opacity:.6' }, label),
    h('div', { style: 'font-size:14px' }, String(value ?? '—'))
  ])
}

// 拆出某支队伍三个武将各自的战法（名字 + 等级）
function teamSkillRows (t) {
  const segments = {}
  const info = String(t.all_skill_info || '')
  for (const part of info.split(';')) {
    if (!part.trim()) continue
    const f = part.split(',')
    if (f.length >= 7) segments[Number(f[0])] = f
  }

  // 攻方：索引 1/2/3 = 大营/中军/前锋；守方：6/5/4
  const idxFor = (hi) => (t.role === 'attack' ? hi + 1 : [6, 5, 4][hi])

  const out = []
  for (let hi = 0; hi < 3; hi++) {
    const seg = segments[idxFor(hi)]
    const skills = []
    if (seg) {
      for (const [idPos, lvPos] of [[1, 2], [3, 4], [5, 6]]) {
        const id = Number(seg[idPos] || 0)
        const lv = Number(seg[lvPos] || 0)
        if (!id) continue
        skills.push({ name: skillName(id) || `ID:${id}`, level: lv })
      }
    }
    out.push({
      id: t[`hero${hi + 1}_id`],
      level: t[`hero${hi + 1}_level`],
      star: t[`hero${hi + 1}_star`],
      skills
    })
  }
  return out
}
function heroCell (id, level, star) {
  if (!id) return '—'
  // 注意：useHeroNames 的 heroName 查不到时会返回 id 字符串，必须用 hasName 判断
  const fromDB = hasName(id) ? heroName(id) : ''
  const name = fromDB || refHeroName(id) || String(id)
  const suffix = []
  if (level) suffix.push(`Lv.${level}`)
  if (star) suffix.push(`${star}★`)
  return suffix.length ? `${name}（${suffix.join(' ')}）` : String(name)
}

function teamRow (t) {
  const heroes = [
    heroCell(t.hero1_id, t.hero1_level, t.hero1_star),
    heroCell(t.hero2_id, t.hero2_level, t.hero2_star),
    heroCell(t.hero3_id, t.hero3_level, t.hero3_star)
  ].join('  /  ')
  return h(
    'div',
    {
      style:
        'display:grid;grid-template-columns:120px minmax(0,1fr) 80px 90px 70px 150px;gap:12px;' +
        'align-items:center;padding:10px 12px;border-bottom:1px solid rgba(127,127,127,.12);font-size:13px'
    },
    [
      h('div', { style: 'font-weight:500' }, t.player_name || '—'),
      h('div', {}, heroes),
      h('div', {}, `★${t.total_star ?? 0}`),
      h('div', {}, `兵力 ${t.hp ?? 0}`),
      h('div', {}, t.role === 'attack' ? '攻方' : '守方'),
      h('div', { style: 'opacity:.7' }, fmtTime(t.time))
    ]
  )
}

// 展开内容：用该行军的玩家 ID 调用队伍查询，结果为空显示「无」
function renderExpand (row) {
  const key = teamKey(row)
  if (!key) {
    return h('div', { style: 'padding:10px 16px;font-size:13px;color:#909399' }, '无')
  }

  ensureTeam(row)
  const entry = teamCache.get(key)
  if (!entry) {
    return h('div', { style: 'padding:12px 16px;font-size:13px;color:#909399' }, '查询中...')
  }

  if (entry.loading) {
    return h('div', { style: 'padding:12px 16px;font-size:13px;color:#909399' }, '查询中...')
  }
  if (!entry.list.length) {
    return h('div', { style: 'padding:12px 16px;font-size:13px;color:#909399' }, '无')
  }

  return h(
    'div',
    { style: 'padding:8px 12px;background:rgba(127,127,127,.06);border-radius:6px' },
    [
      h(
        'div',
        {
          style:
            'display:grid;grid-template-columns:1.2fr 2fr .7fr .7fr .6fr 1fr;gap:12px;' +
            'padding:6px 10px;font-size:12px;opacity:.6'
        },
        [
          h('div', {}, '玩家'),
          h('div', {}, '大营 / 中军 / 前锋'),
          h('div', {}, '总星级'),
          h('div', {}, '兵力'),
          h('div', {}, '定位'),
          h('div', {}, '时间')
        ]
      ),
      ...entry.list.map(teamRow)
    ]
  )
}

// 状态码标签：按原始码展示，未知码显示「状态 N」。
function stateTag (state) {
  const map = {
    0: { text: '行军中', type: 'info' },
    1: { text: '已到达', type: 'success' },
    2: { text: '战斗中', type: 'warning' },
    3: { text: '已撤退', type: 'default' }
  }
  const it = map[state] || { text: `状态 ${state}`, type: 'default' }
  return h(NTag, { size: 'small', type: it.type, bordered: false }, () => it.text)
}

const columns = [
  { title: '主记录', key: 'main_id', width: 140 },
  { title: '玩家', key: 'attacker_name', width: 120 },
  { title: '同盟', key: 'attack_union_name', width: 120, render: (r) => r.attack_union_name || '—' },
  { title: '出发地', key: 'wid_text', width: 110, render: (r) => r.wid_text || r.wid || '—' },
  { title: '目标', key: 'target_wid_text', width: 110, render: (r) => r.target_wid_text || r.target_wid || '—' },
  { title: '到达时间', key: 'arrive_time', width: 170, render: (r) => fmtTime(r.arrive_time) },
  { title: '状态', key: 'march_state', width: 90, render: (r) => stateTag(r.march_state) },
  {
    title: '结果',
    key: 'result_text',
    width: 200,
    render: (r) => h(
      'div',
      {
        style: 'display:flex;align-items:center;gap:6px;cursor:pointer;user-select:none',
        onClick: () => toggleExpand(r)
      },
      [
        h('span', {
          style: `display:inline-block;transition:transform .15s;font-size:10px;opacity:.65;transform:rotate(${expandedKeys.value.includes(rowKey(r)) ? 90 : 0}deg)`
        }, '▶'),
        h('span', {}, resultText(r))
      ]
    )
  },
  { title: '解析', key: 'parse_status', width: 120, render: (r) => r.parse_status || (r.parsed ? '已解析' : '待解析') },
  { title: '接收时间', key: 'received_at', width: 170, render: (r) => fmtTime(r.received_at) }
]

async function load () {
  loading.value = true
  try {
    await fetchSnapshot()
  } finally {
    loading.value = false
  }
}

// silentLoad refreshes without touching the loading flag (used by the poller).
async function silentLoad () {
  try {
    await fetchSnapshot()
  } catch (e) {
    // 轮询失败不打扰用户，下一轮会重试
  }
}

async function fetchSnapshot () {
  const res = await api.GetBattleMonitorData()
  if (res.code === 200 && res.data) {
    snap.value = {
      updated_at: res.data.updated_at || 0,
      total: res.data.total || 0,
      active: res.data.active || 0,
      rows: res.data.rows || []
    }
  } else {
    message.error(res.msg || '读取战场监控失败')
  }
}

async function clearAll () {
  const res = await api.ClearBattleMonitorData()
  if (res.code === 200) {
    snap.value = { updated_at: 0, total: 0, active: 0, rows: [] }
    message.success(res.msg || '已清空')
  } else {
    message.error(res.msg || '清空失败')
  }
}

onMounted(() => {
  load()
  ensureHeroNames()
  ensureRefNames()

  // 过滤窗口用的当前时间
  ticker = setInterval(() => {
    nowSec.value = Math.floor(Date.now() / 1000)
  }, 10000)

  // 数据轮询：静默刷新，不闪 loading
  poller = setInterval(() => {
    if (autoRefresh.value) silentLoad()
  }, POLL_MS)

})

onUnmounted(() => {
  if (ticker) clearInterval(ticker)
  if (poller) clearInterval(poller)
})
</script>

<template>
  <div style="display: flex; flex-direction: column; gap: 16px">
    <n-card class="page-card" size="small">
      <n-space align="center">
        <n-tag size="small" :bordered="false">缓存记录 {{ snap.total }}</n-tag>
        <n-tag size="small" :bordered="false" type="info">列表显示 {{ visibleRows.length }}</n-tag>
        <n-tag size="small" :bordered="false">更新于 {{ fmtTime(snap.updated_at) }}</n-tag>
        <n-button size="small" :loading="loading" @click="load">刷新</n-button>
        <n-button size="small" type="error" ghost @click="clearAll">清空</n-button>
        <span style="font-size: 13px; opacity: 0.75">只看未到达</span>
        <n-switch v-model:value="onlyPending" size="small" />

        <span style="font-size: 13px; opacity: 0.75; margin-left: 8px">自动刷新</span>
        <n-switch v-model:value="autoRefresh" size="small" />
        <span v-if="autoRefresh" style="font-size: 12px; opacity: 0.55">每 3 秒</span>

        <span style="font-size: 13px; opacity: 0.75; margin-left: 8px">到达时间范围</span>
        <n-select
          v-model:value="range"
          :options="rangeOptions"
          size="small"
          style="width: 130px"
        />

        <span style="font-size: 13px; opacity: 0.75; margin-left: 8px">排序</span>
        <n-select
          v-model:value="sortMode"
          :options="sortOptions"
          size="small"
          style="width: 175px"
        />

        <n-input
          v-model:value="keyword"
          size="small"
          placeholder="搜索玩家/坐标..."
          clearable
          style="width: 170px; margin-left: 8px"
        />
        <n-select
          v-model:value="unionFilter"
          :options="unionOptions"
          size="small"
          placeholder="全部同盟"
          clearable
          filterable
          style="width: 170px"
        />
      </n-space>
    </n-card>

    <n-card class="page-card">
      <n-data-table
        :columns="columns"
        :data="visibleRows"
        :loading="loading"
        :bordered="false"
        size="small"
        :scroll-x="1400"
        :row-key="rowKey"
        :pagination="{ pageSize: 20 }"
      />
    </n-card>

    <!-- 点开「结果」三角后，在这里列出该玩家的所有队伍 -->
    <n-card v-if="detailRow" class="page-card">
      <template #header>
        <div style="display:flex;align-items:center;gap:10px">
          <span style="font-size:15px;font-weight:500">{{ detailPlayer }} 的队伍</span>
          <n-tag size="small" :bordered="false" type="info">
            {{ detailLoading ? '查询中…' : `${detailTeams.length} 支` }}
          </n-tag>
        </div>
      </template>
      <template #header-extra>
        <n-button size="small" @click="detailRow = null; expandedKeys = []">收起</n-button>
      </template>

      <div v-if="detailLoading" style="padding:14px;font-size:13px;color:#909399">查询中…</div>
      <div v-else-if="!detailTeams.length" style="padding:14px;font-size:13px;color:#909399">
        数据库暂无该队伍
      </div>
      <template v-else>
        <div
          style="display:grid;grid-template-columns:120px minmax(0,1fr) 70px 90px 60px 150px;gap:12px;padding:8px 10px;font-size:12px;opacity:.6"
        >
          <div>玩家</div>
          <div>大营 / 中军 / 前锋</div>
          <div>总星级</div>
          <div>兵力</div>
          <div>定位</div>
          <div>时间</div>
        </div>
        <div
          v-for="(t, i) in detailTeams"
          :key="i"
          style="display:grid;grid-template-columns:120px minmax(0,1fr) 70px 90px 60px 150px;gap:12px;align-items:start;padding:12px 10px;border-top:1px solid rgba(127,127,127,.12);font-size:13px"
        >
          <div style="font-weight:500;padding-top:2px">{{ t.player_name || '—' }}</div>
          <div>
            <div
              v-for="(h, hi) in teamSkillRows(t)"
              :key="hi"
              style="margin-bottom:6px"
            >
              <span style="opacity:.55;margin-right:6px">{{ ['大营', '中军', '前锋'][hi] }}</span>
              <span style="font-weight:500;margin-right:8px">{{ heroCell(h.id, h.level, h.star) }}</span>
              <span
                v-for="(s, si) in h.skills"
                :key="si"
                style="display:inline-block;margin:2px 6px 2px 0;padding:1px 6px;border-radius:4px;background:rgba(74,126,240,.1);color:#4a7ef0;font-size:12px"
              >{{ s.name }} <span style="opacity:.65">Lv.{{ s.level }}</span></span>
            </div>
          </div>
          <div style="padding-top:2px">★{{ t.total_star ?? 0 }}</div>
          <div style="padding-top:2px">{{ t.hp ?? 0 }}</div>
          <div style="padding-top:2px">{{ t.role === 'attack' ? '攻方' : '守方' }}</div>
          <div style="opacity:.7;padding-top:2px">{{ fmtTime(t.time) }}</div>
        </div>
      </template>
    </n-card>
  </div>
</template>

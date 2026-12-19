<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { NButton, NEmpty, NSpin, NSwitch, useMessage } from 'naive-ui'
import { api } from '../api'

const message = useMessage()
const profile = ref({})
const loading = ref(false)
const enabled = ref(true)  // 后端默认开启接收
const busy = ref(false)
let poller = null

// 采集记录
const records = ref([])
const recordTotal = ref(0)
let tick = 0

const hasData = computed(() => !!(profile.value && profile.value.role_name))

// 州 id -> 州名
const zhouNames = {
  1: '司隶', 2: '兖州', 3: '豫州', 4: '雍州', 5: '冀州', 6: '青州', 7: '徐州',
  8: '扬州', 9: '并州', 10: '凉州', 11: '益州', 12: '幽州', 13: '荆州'
}

function zhouName (id) {
  return zhouNames[Number(id)] || '—'
}

// 原版界面：绝大多数是原始数字（无千分位），只有三个大数值用「万」
function raw (v) {
  const n = Number(v || 0)
  return n ? String(n) : '0'
}

function wan (v) {
  const n = Number(v || 0)
  if (!n) return '0'
  return (n / 10000).toFixed(2) + '万'
}

const stats = computed(() => {
  const p = profile.value || {}
  return [
    { k: '登录天数', v: raw(p.login_days) },
    { k: '最高赛季灭敌', v: wan(p.max_kill_season) },
    { k: '历史最高武勋', v: wan(p.max_wu) },
    { k: '历史最高势力', v: raw(p.max_power) },
    { k: '赛季参与数', v: raw(p.season_count) },
    { k: '最高赛季攻城', v: raw(p.max_siege) },
    { k: '最高赛季拆除', v: raw(p.max_demolish) },
    { k: '访客数', v: raw(p.visitors) },
    { k: '点赞数', v: raw(p.likes) }
  ]
})

const killTeam = computed(() => {
  const p = profile.value || {}
  return { hero: p.kill_team_hero || '', count: p.kill_team_count || 0 }
})

async function loadRecords () {
  const res = await api.GetBookRecords()
  if (res.code === 200 && res.data) {
    records.value = res.data.list || []
    recordTotal.value = res.data.total || 0
  }
}

async function exportXlsx () {
  if (!records.value.length) {
    message.warning('还没有采集到数据')
    return
  }
  const res = await api.ExportBookXlsx()
  if (res.code === 200) {
    message.success(res.msg + '：' + res.data, { duration: 6000 })
  } else {
    message.error(res.msg || '导出失败')
  }
}
async function clearRecords () {
  const res = await api.ClearBookRecords()
  if (res.code === 200) {
    message.success('已清空')
    await loadRecords()
  } else {
    message.error(res.msg || '清空失败')
  }
}

function fmtTime (ts) {
  if (!ts) return ''
  return new Date(ts * 1000).toLocaleString('zh-CN', { hour12: false })
}

function wanNum (v) {
  const n = Number(v || 0)
  if (!n) return '0'
  return (n / 10000).toFixed(2) + '万'
}

async function load () {
  loading.value = true
  try {
    const res = await api.GetBookData()
    if (res.code === 200 && res.data) profile.value = res.data
    if (tick++ % 4 === 0) await loadRecords()
  } finally {
    loading.value = false
  }
}

// 轮询：开启接收时 500ms 一次，关闭时不轮询
function reschedule () {
  if (poller) {
    clearInterval(poller)
    poller = null
  }
  if (enabled.value) {
    poller = setInterval(load, 500)
  }
}

async function toggle (on) {
  busy.value = true
  try {
    const res = on ? await api.EnableBookData() : await api.DisableBookData()
    if (res.code === 200) {
      enabled.value = on
      message.success(res.msg || (on ? '已开启接收' : '已关闭接收'))
      reschedule()
      if (on) load()
    } else {
      message.error(res.msg || '切换失败')
    }
  } finally {
    busy.value = false
  }
}

onMounted(() => { load(); loadRecords() })
onUnmounted(() => { if (poller) clearInterval(poller) })
</script>

<template>
  <div class="book-page">
    <!-- 接收开关 -->
    <div class="bk-toolbar">
      <div class="bk-toolbar-left">
        <span class="bk-toolbar-label">接收主公簿数据</span>
        <n-switch :value="enabled" :loading="busy" size="small" @update:value="toggle" />
        <span class="bk-toolbar-hint">{{ enabled ? '实时刷新中' : '已暂停' }}</span>
      </div>
      <n-button size="small" :loading="loading" :disabled="!enabled" @click="load">刷新</n-button>
    </div>

    <n-spin :show="loading && !hasData">
      <n-empty
        v-if="!hasData"
        description="暂无主公簿数据，请在游戏中打开一次主公簿（协议 3686）"
        style="padding: 100px 0"
      />

      <template v-else>
        <!-- 头部 -->
        <div class="bk-header">
          <div class="bk-header-left">
            <div class="bk-name">{{ profile.role_name }}</div>
            <div class="bk-meta">
              <span v-if="profile.server_name">服务器: {{ profile.server_name }}</span>
              <span v-if="profile.alliance_name">同盟: {{ profile.alliance_name }}</span>
              <span v-if="profile.group_name">分组: {{ profile.group_name }}</span>
              <span v-if="profile.ip">IP: {{ profile.ip }}</span>
              <span v-if="profile.region">地区: {{ profile.region }}</span>
            </div>
          </div>
          <div class="bk-header-right">
            <div class="bk-kpi">
              <div class="bk-kpi-label">势力值</div>
              <div class="bk-kpi-value">{{ raw(profile.power) }}</div>
            </div>
            <div class="bk-kpi">
              <div class="bk-kpi-label">主城坐标</div>
              <div class="bk-kpi-value">{{ profile.main_city || '—' }}</div>
            </div>
          </div>
        </div>

        <!-- 战绩网格 -->
        <div class="bk-grid">
          <div v-for="s in stats" :key="s.k" class="bk-cell">
            <div class="bk-cell-label">{{ s.k }}</div>
            <div class="bk-cell-value">{{ s.v }}</div>
          </div>
        </div>

        <!-- 灭敌队伍 -->
        <div class="bk-card">
          <div class="bk-card-title">最高赛季灭敌队伍</div>
          <div v-if="killTeam.hero" class="bk-team">
            <div class="bk-team-left">
              <div class="bk-avatar">{{ killTeam.hero.slice(0, 1) }}</div>
              <div>
                <div class="bk-team-name">{{ killTeam.hero }}</div>
                <div class="bk-team-role">大营</div>
              </div>
            </div>
            <div class="bk-team-right">
              <div class="bk-cell-label">灭敌数量</div>
              <div class="bk-team-count">{{ wan(killTeam.count) }}</div>
            </div>
          </div>
          <n-empty v-else description="暂无灭敌队伍数据" size="small" style="padding: 24px 0" />
        </div>
      </template>
    </n-spin>

    <!-- 采集记录 -->
    <div class="bk-card bk-records">
      <div class="bk-records-head">
        <div class="bk-records-title">
          已采集 <b>{{ recordTotal }}</b> 人
        </div>
        <div class="bk-records-actions">
          <n-button size="small" @click="loadRecords">刷新</n-button>
          <n-button size="small" type="primary" @click="exportXlsx">导出 Excel</n-button>
          <n-button size="small" @click="clearRecords">清空</n-button>
        </div>
      </div>

      <div v-if="records.length === 0" class="bk-records-empty">
        还没有记录。开启上方开关后，在游戏里逐个打开别人的主公簿即可自动累积。
      </div>

      <div v-else class="bk-records-body">
        <table class="bk-table">
          <thead>
            <tr>
              <th>#</th>
              <th>角色名</th>
              <th>同盟</th>
              <th>所在州</th>
              <th>势力</th>
              <th>主城</th>
              <th>最高武勋</th>
              <th>地区</th>
              <th>采集时间</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(r, i) in records" :key="r.role_id || i">
              <td class="bk-td-idx">{{ i + 1 }}</td>
              <td class="bk-td-name">{{ r.role_name }}</td>
              <td>{{ r.alliance_name || '—' }}</td>
              <td>{{ zhouName(r.zhou) }}</td>
              <td>{{ r.power || 0 }}</td>
              <td>{{ r.main_city || '—' }}</td>
              <td>{{ wanNum(r.max_wu) }}</td>
              <td class="bk-td-region">{{ r.region || r.ip || '—' }}</td>
              <td class="bk-td-time">{{ fmtTime(r.updated_at) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<style scoped>
.book-page {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

/* 顶部开关条 */
.bk-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 2px 4px;
}

.bk-toolbar-left {
  display: flex;
  align-items: center;
  gap: 10px;
}

.bk-toolbar-label {
  font-size: 13px;
  color: var(--color-text-secondary);
}

.bk-toolbar-hint {
  font-size: 12px;
  color: var(--color-text-secondary);
  opacity: 0.7;
}

/* 蓝色头部 */
.bk-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 32px;
  padding: 22px 28px;
  border-radius: 8px;
  background: linear-gradient(90deg, #4a7ef0 0%, #5b8df2 100%);
  color: #fff;
}

.bk-name {
  font-size: 20px;
  font-weight: 600;
  margin-bottom: 14px;
  letter-spacing: 0.2px;
}

.bk-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 18px;
  font-size: 13px;
  font-weight: 400;
  opacity: 0.95;
}

.bk-header-right {
  display: flex;
  gap: 44px;
  text-align: right;
  flex-shrink: 0;
}

.bk-kpi-label {
  font-size: 13px;
  font-weight: 400;
  opacity: 0.9;
  margin-bottom: 6px;
}

.bk-kpi-value {
  font-size: 26px;
  font-weight: 500;
}

/* 3 列网格 */
.bk-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
}

.bk-cell {
  padding: 18px 20px;
  border: 1px solid var(--color-border);
  border-radius: 8px;
}

.bk-cell-label {
  font-size: 13px;
  font-weight: 400;
  color: var(--color-text-secondary);
  margin-bottom: 10px;
}

.bk-cell-value {
  font-size: 24px;
  font-weight: 400;
  color: var(--color-text);
}

/* 底部卡片 */
.bk-card {
  border: 1px solid var(--color-border);
  border-radius: 8px;
  padding: 18px 20px 20px;
}

.bk-card-title {
  font-size: 15px;
  font-weight: 500;
  margin-bottom: 18px;
}

.bk-team {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.bk-team-left {
  display: flex;
  align-items: center;
  gap: 14px;
}

.bk-avatar {
  width: 54px;
  height: 54px;
  border-radius: 6px;
  display: grid;
  place-items: center;
  font-size: 20px;
  font-weight: 500;
  color: #fff;
  background: linear-gradient(135deg, #8d7bd8, #6f8fd8);
}

.bk-team-name {
  font-size: 16px;
  font-weight: 500;
  margin-bottom: 6px;
}

.bk-team-role {
  font-size: 12px;
  color: var(--color-text-secondary);
}

.bk-team-right {
  text-align: right;
}

.bk-team-count {
  font-size: 24px;
  font-weight: 400;
  margin-top: 8px;
}

.bk-records {
  margin-top: 16px;
}

.bk-records-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.bk-records-title {
  font-size: 14px;
  opacity: 0.85;
}

.bk-records-title b {
  font-size: 18px;
  color: #4a7ef0;
}

.bk-records-actions {
  display: flex;
  gap: 8px;
}

.bk-records-empty {
  padding: 28px 10px;
  text-align: center;
  font-size: 13px;
  opacity: 0.55;
}

.bk-records-body {
  max-height: 420px;
  overflow: auto;
  border-radius: 8px;
}

.bk-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13px;
}

.bk-table thead th {
  position: sticky;
  top: 0;
  z-index: 1;
  background: rgba(127, 127, 127, 0.08);
  backdrop-filter: blur(4px);
  text-align: left;
  font-weight: 500;
  padding: 8px 10px;
  white-space: nowrap;
  opacity: 0.75;
}

.bk-table tbody td {
  padding: 8px 10px;
  border-top: 1px solid rgba(127, 127, 127, 0.12);
  white-space: nowrap;
}

.bk-table tbody tr:hover td {
  background: rgba(74, 126, 240, 0.06);
}

.bk-td-idx { opacity: 0.45; width: 36px; }
.bk-td-name { font-weight: 500; }
.bk-td-region { max-width: 200px; overflow: hidden; text-overflow: ellipsis; }
.bk-td-time { opacity: 0.6; }

</style>

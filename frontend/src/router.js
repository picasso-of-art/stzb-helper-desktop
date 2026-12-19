import { createRouter, createWebHistory } from 'vue-router'

import Index from './pages/Index.vue'
import TeamUser from './pages/TeamUser.vue'
import GroupWu from './pages/GroupWu.vue'
import TeamQuery from './pages/TeamQuery.vue'
import TeamWinRate from './pages/TeamWinRate.vue'
import Book from './pages/Book.vue'
import Logs from './pages/Logs.vue'
import Leaderboard from './pages/Leaderboard.vue'
import BattleMonitor from './pages/BattleMonitor.vue'
import Debug from './pages/Debug.vue'
import { api } from './api'

// Every page is a real component now; the sidebar order matches the original app.
export const pageTable = [
  { path: '/', name: 'index', title: '控制面板', component: Index },
  { path: '/teamuser', name: 'teamuser', title: '同盟成员', component: TeamUser },
  { path: '/groupWu', name: 'groupWu', title: '分组武勋', component: GroupWu },
  { path: '/teamquery', name: 'teamquery', title: '队伍查询', component: TeamQuery },
  { path: '/teamwinrate', name: 'teamwinrate', title: '队伍胜率', component: TeamWinRate },
  { path: '/battle-monitor', name: 'battleMonitor', title: '战场实时监控', component: BattleMonitor },
  { path: '/book', name: 'book', title: '主公簿', component: Book },
  { path: '/leaderboard', name: 'leaderboard', title: '排行榜', component: Leaderboard },
  { path: '/logs', name: 'logs', title: '运行日志', component: Logs },
  { path: '/debug', name: 'debug', title: 'API 调试', component: Debug },

  // not in the sidebar
  { path: '/select-db', name: 'selectDb', title: '选择数据库', component: () => import('./pages/SelectDb.vue') },
  { path: '/npcap-help', name: 'npcapHelp', title: '安装 Npcap', component: () => import('./pages/NpcapHelp.vue') }
]

const routes = pageTable.map((p) => ({
  path: p.path,
  name: p.name,
  meta: { title: p.title },
  component: p.component
}))

const router = createRouter({
  history: createWebHistory(),
  routes
})

// Guard mirrors the original: Npcap must be present, and a database must be
// selected before entering any page except the two escape hatches.
let npcapChecked = false
let npcapInstalled = false

router.beforeEach(async (to) => {
  if (to.name === 'npcapHelp') return true

  if (!npcapChecked) {
    try {
      const res = await api.CheckNpcap()
      npcapInstalled = res.code === 200 && !!(res.data && res.data.installed)
    } catch {
      npcapInstalled = false
    }
    npcapChecked = true
  }
  if (!npcapInstalled) return { name: 'npcapHelp' }

  const selected = sessionStorage.getItem('selectedDb')
  const exempt = ['selectDb', 'npcapHelp']
  if (!selected && !exempt.includes(to.name)) return { name: 'selectDb' }
  return true
})

export default router

// Thin wrappers over the Go bindings. Wails injects window.go.main.App.*; every
// method returns a JSON string, so each wrapper parses it into
// {code, msg, data} and never throws.

const app = () => (window.go && window.go.main && window.go.main.App) || {}

export function parse (raw) {
  if (raw && typeof raw === 'object') return raw
  if (typeof raw !== 'string') return { code: 500, msg: '后端无返回', data: null }
  try {
    return JSON.parse(raw)
  } catch {
    return { code: 500, msg: '返回数据解析失败', data: null }
  }
}

export function wrap (method) {
  return async (...args) => {
    const fn = app()[method]
    if (typeof fn !== 'function') {
      return { code: 500, msg: `后端缺少方法: ${method}`, data: null }
    }
    try {
      return parse(await fn(...args))
    } catch (e) {
      return { code: 500, msg: String(e && e.message ? e.message : e), data: null }
    }
  }
}

// Every bound method, wrapped. Add new backend methods here (and to pageTable /
// the sidebar if they get their own page).
export const api = {
  // basics
  GetVersion: wrap('GetVersion'),
  CheckNpcap: wrap('CheckNpcap'),
  CheckUpdate: wrap('CheckUpdate'),
  GetLogs: wrap('GetLogs'),
  Greet: wrap('Greet'),

  // database
  GetDbList: wrap('GetDbList'),
  CreateDb: wrap('CreateDb'),
  SelectDb: wrap('SelectDb'),

  // members
  GetTeamUser: wrap('GetTeamUser'),
  GetTeamGroup: wrap('GetTeamGroup'),
  GetGroupWu: wrap('GetGroupWu'),

  // statistics
  GetHeroNames: wrap('GetHeroNames'),
  GetReferenceNames: wrap('GetReferenceNames'),
  GetPlayerTeam: wrap('GetPlayerTeam'),
  GetTeamWinRate: wrap('GetTeamWinRate'),
  GetTeamWinRateByTeam: wrap('GetTeamWinRateByTeam'),

  // captured data
  GetBattleMonitorData: wrap('GetBattleMonitorData'),
  ClearBattleMonitorData: wrap('ClearBattleMonitorData'),
  GetLeaderboardData: wrap('GetLeaderboardData'),

  // capture switches (控制面板)
  EnableGetReport: wrap('EnableGetReport'),
  DisableGetReport: wrap('DisableGetReport'),
  EnableGetBattleReport: wrap('EnableGetBattleReport'),
  DisableGetBattleReport: wrap('DisableGetBattleReport'),

  // reference data removed with the 资料查询 page

  // book
  GetBookData: wrap('GetBookData'),
  GetBookRecords: wrap('GetBookRecords'),
  ClearBookRecords: wrap('ClearBookRecords'),
  ExportBookXlsx: wrap('ExportBookXlsx'),
  EnableBookData: wrap('EnableBookData'),
  DisableBookData: wrap('DisableBookData')
}

export default api

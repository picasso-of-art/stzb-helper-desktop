<script setup>
import { computed, ref } from 'vue'
import { NAlert, NButton, NCard, NCode, NInput, NSelect, NSpace, useMessage } from 'naive-ui'
import { api } from '../api'

const message = useMessage()

// method -> argument count (matches the Go signatures exactly)
const arity = {
  GetVersion: 0, CheckNpcap: 0, CheckUpdate: 0, GetLogs: 0, Greet: 1,
  GetDbList: 0, CreateDb: 1, SelectDb: 1,
  GetTeamUser: 0, GetTeamGroup: 0, GetGroupWu: 0,
  GetHeroNames: 0,
  GetPlayerTeam: 5, GetTeamWinRate: 7, GetTeamWinRateByTeam: 7,
  GetBattleMonitorData: 0, ClearBattleMonitorData: 0,
  GetLeaderboardData: 1,
  EnableGetReport: 1, DisableGetReport: 0,
  EnableGetBattleReport: 0, DisableGetBattleReport: 0,
  EnableBookData: 0, DisableBookData: 0,
  GetBookData: 0
}

const methods = Object.keys(arity).sort()
const method = ref('GetVersion')
const argsText = ref('[]')
const result = ref('')
const busy = ref(false)

const hint = computed(() => {
  const n = arity[method.value] ?? 0
  if (n === 0) return '该方法不需要参数（参数留 [] 即可）'
  return `该方法需要 ${n} 个参数，请按顺序写成 JSON 数组，例如 [""、0、1]`
})

async function invoke () {
  let args
  try {
    args = JSON.parse(argsText.value || '[]')
    if (!Array.isArray(args)) throw new Error('参数必须是 JSON 数组')
  } catch (e) {
    message.error('参数解析失败: ' + e.message)
    return
  }
  const fn = api[method.value]
  if (typeof fn !== 'function') {
    message.error('未知方法: ' + method.value)
    return
  }
  busy.value = true
  result.value = ''
  try {
    const res = await fn(...args)
    result.value = JSON.stringify(res, null, 2)
    if (res && res.code !== undefined && res.code !== 200) message.warning(res.msg || '调用返回非 200')
  } catch (e) {
    result.value = String(e)
    message.error('调用失败')
  } finally {
    busy.value = false
  }
}

function useExample () {
  if (method.value === 'Greet') argsText.value = '["世界"]'
  else if (method.value === 'GetPlayerTeam') argsText.value = '["", "", "", 1, 20]'
  else if (method.value === 'GetTeamWinRate' || method.value === 'GetTeamWinRateByTeam') argsText.value = '["", "", "", 1, 20, 30, 20000]'
  else if (method.value === 'GetLeaderboardData') argsText.value = '["power"]'
  else if (method.value === 'SetReassembleCmds') argsText.value = '[[5028], 2100]'.replace('[[5028], 2100]', '[[5028, 2100]]')
  else if (method.value === 'EnableGetReport') argsText.value = '[0]'
  else argsText.value = '[]'
}
</script>

<template>
  <div style="display: flex; flex-direction: column; gap: 16px">
    <n-card class="page-card" title="API 调试">
      <n-alert type="info" :show-icon="false" style="margin-bottom: 16px">
        直接调用后端方法，用于验证接口返回值。所有方法都返回 <code>{ code, msg, data }</code>。
      </n-alert>

      <div style="display: flex; flex-direction: column; gap: 12px">
        <n-space align="center">
          <n-select v-model:value="method" :options="methods.map(m => ({ label: m, value: m }))" style="width: 260px" filterable />
          <n-button size="small" @click="useExample">填充示例参数</n-button>
          <n-button type="primary" :loading="busy" @click="invoke">调用</n-button>
          <span style="font-size: 12px; opacity: 0.65">{{ hint }}</span>
        </n-space>

        <n-input
          v-model:value="argsText"
          type="textarea"
          :autosize="{ minRows: 2, maxRows: 6 }"
          placeholder="JSON 数组，例如 [&quot;&quot;, &quot;&quot;, &quot;&quot;, 1, 20]"
        />

        <div>
          <div style="font-size: 13px; opacity: 0.75; margin-bottom: 6px">返回</div>
          <n-code :code="result || '// 点击「调用」查看结果'" language="json" word-wrap />
        </div>
      </div>
    </n-card>
  </div>
</template>

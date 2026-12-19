<script setup>
import { computed, h, onMounted, ref } from 'vue'
import { NButton, NCard, NSpace, NSwitch, NTag, useMessage } from 'naive-ui'
import { api } from '../api'

const message = useMessage()
const version = ref('')
const memberCount = ref(0)
const fetchingReport = ref(false)

// 版本号与后缀分开显示：号码正常放，后缀「新征程」小字放右下角
const versionNumber = computed(() => String(version.value || '').replace(/\s*新征程\s*$/, '').trim())
const versionSuffix = computed(() => (String(version.value || '').includes('新征程') ? '新征程' : ''))

async function load () {
  const v = await api.GetVersion()
  if (v && v.data) version.value = v.data

  const members = await api.GetTeamUser()
  if (members && Array.isArray(members.data)) memberCount.value = members.data.length
}

async function loadReport (enabled) {
  fetchingReport.value = enabled
  const res = enabled ? await api.EnableGetReport(0) : await api.DisableGetReport()
  if (res.code === 200) message.success(enabled ? '已开启获取详细战报' : '已关闭')
  else message.error(res.msg || '操作失败')
  if (!enabled) fetchingReport.value = false
}

// 检查更新：不再请求远端，直接提示联系管理员
function checkUpdate () {
  message.info('请联系管理员')
}

onMounted(load)
</script>

<template>
  <div class="page-index">
    <div class="page-hero">
      <div class="page-hero-title">率土之滨助手</div>
      <div class="page-hero-desc">stzbHelper</div>
    </div>

    <div class="stat-grid">
      <n-space :size="16" style="width: 100%">
        <n-card style="flex: 1" :bordered="true">
          <div class="stat-label">同盟成员</div>
          <div class="stat-number">{{ memberCount }}</div>
        </n-card>
        <n-card style="flex: 1" :bordered="true" class="version-card">
          <div class="stat-label">应用版本</div>
          <div class="stat-number">{{ versionNumber }}</div>
          <div v-if="versionSuffix" class="version-suffix">{{ versionSuffix }}</div>
        </n-card>
      </n-space>
    </div>

    <n-card title="控制面板" class="control-card">
      <div class="control-section">
        <div class="control-item">
          <div class="control-item-info">
            <div class="control-item-title">获取详细战报</div>
            <div class="control-item-desc">用于查询队伍功能拉取战报使用，开启时无法获取攻城战报</div>
          </div>
          <n-space>
            <n-button type="primary" :loading="fetchingReport" @click="loadReport(true)">开启</n-button>
            <n-button @click="loadReport(false)">关闭</n-button>
          </n-space>
        </div>

        <div class="control-item">
          <div class="control-item-info">
            <div class="control-item-title">检查更新</div>
            <div class="control-item-desc">检查是否有新版本可用</div>
          </div>
          <n-button @click="checkUpdate">检查更新</n-button>
        </div>
      </div>
    </n-card>

    <!-- 版本号：卡片右下角小字 -->
  </div>
</template>

<style scoped>
.stat-label { font-size: 13px; color: var(--color-text-secondary); margin-bottom: 6px; }
.stat-number { font-size: 26px; font-weight: 400; color: var(--color-text); }

.version-card {
  display: flex;
}

.version-suffix {
  position: absolute;
  right: 14px;
  bottom: 10px;
  font-size: 12px;
  font-weight: 400;
  color: var(--color-text-secondary);
  opacity: 0.65;
  letter-spacing: 0.3px;
  white-space: nowrap;
}

.version-card :deep(.n-card__content) {
  position: relative;
  width: 100%;
  min-height: 74px;
}
</style>

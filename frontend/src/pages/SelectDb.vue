<script setup>
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { NButton, NEmpty, NInput, NSpin, useMessage } from 'naive-ui'
import { api } from '../api'

const router = useRouter()
const message = useMessage()
const dbs = ref([])
const loading = ref(false)
const creating = ref(false)
const newName = ref('')

async function load () {
  loading.value = true
  try {
    const res = await api.GetDbList()
    if (res.code === 200 && Array.isArray(res.data)) dbs.value = res.data
    else message.error(res.msg || '获取数据库列表失败')
  } finally {
    loading.value = false
  }
}

async function pick (name) {
  const res = await api.SelectDb(name)
  if (res.code === 200) {
    sessionStorage.setItem('selectedDb', name)
    router.push('/')
  } else {
    message.error(res.msg || '连接数据库失败')
  }
}

async function create () {
  const name = newName.value.trim()
  if (!name) return message.warning('请输入数据库名称')
  creating.value = true
  try {
    const res = await api.CreateDb(name)
    if (res.code === 200) {
      message.success(res.msg || '创建成功')
      sessionStorage.setItem('selectedDb', name)
      router.push('/')
    } else {
      message.error(res.msg || '创建数据库失败')
    }
  } finally {
    creating.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="db-wrap">
    <div class="db-card">
      <!-- 头部 -->
      <div class="db-head">
        <div class="db-logo">率</div>
        <div class="db-head-text">
          <div class="db-title">新征程率土之滨助手</div>
          <div class="db-sub">欢迎使用，请选择一个数据库开始</div>
        </div>
      </div>

      <!-- 新建数据库 -->
      <div class="db-create">
        <div class="db-label">新建数据库</div>
        <div class="db-create-row">
          <n-input
            v-model:value="newName"
            size="large"
            placeholder="输入名称，例如：我的同盟"
            @keyup.enter="create"
          />
          <n-button type="primary" size="large" :loading="creating" @click="create">
            创建并进入
          </n-button>
        </div>
      </div>

      <!-- 现有数据库 -->
      <div class="db-list-head">
        <span class="db-label">选择已有数据库</span>
        <span class="db-list-actions">
          <span class="db-count">{{ dbs.length }} 个</span>
          <n-button size="small" text :loading="loading" @click="load">重新扫描</n-button>
        </span>
      </div>

      <n-spin :show="loading">
        <div v-if="!dbs.length" class="db-empty">
          未找到数据库文件，请在上方创建一个
        </div>

        <div v-else class="db-list">
          <div v-for="db in dbs" :key="db" class="db-item" @click="pick(db)">
            <div class="db-item-icon">
              <span>DB</span>
            </div>
            <div class="db-item-main">
              <div class="db-item-name">{{ db }}</div>
              <div class="db-item-desc">{{ db }}.db · 点击进入</div>
            </div>
            <div class="db-item-arrow">→</div>
          </div>
        </div>
      </n-spin>

      <div class="db-foot">数据库文件保存在程序所在目录，可直接复制备份</div>
    </div>
  </div>
</template>

<style scoped>
.db-wrap {
  min-height: calc(100vh - 48px);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 32px 24px;
  background:
    radial-gradient(1200px 500px at 50% -10%, rgba(74, 126, 240, 0.10), transparent 60%),
    transparent;
}

.db-card {
  width: 780px;
  max-width: 100%;
  border: 1px solid var(--color-border);
  border-radius: 18px;
  padding: 42px 46px 32px;
  background: var(--color-card, #fff);
  box-shadow: 0 18px 50px rgba(0, 0, 0, 0.08);
}

/* 头部 */
.db-head {
  display: flex;
  align-items: center;
  gap: 18px;
  padding-bottom: 30px;
  border-bottom: 1px solid var(--color-border);
  margin-bottom: 28px;
}

.db-logo {
  width: 58px;
  height: 58px;
  border-radius: 16px;
  display: grid;
  place-items: center;
  font-size: 26px;
  font-weight: 400;
  color: #fff;
  background: linear-gradient(135deg, #4a7ef0, #7aa2f7);
  box-shadow: 0 8px 20px rgba(74, 126, 240, 0.32);
  flex-shrink: 0;
}

.db-title {
  font-size: 25px;
  font-weight: 500;
  letter-spacing: 1px;
  color: var(--color-text);
  margin-bottom: 8px;
}

.db-sub {
  font-size: 14px;
  color: var(--color-text-secondary);
}

/* 表单 */
.db-label {
  font-size: 13px;
  color: var(--color-text-secondary);
  margin-bottom: 12px;
}

.db-create {
  margin-bottom: 28px;
}

.db-create-row {
  display: flex;
  gap: 12px;
}

/* 列表 */
.db-list-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 6px;
}

.db-list-head .db-label {
  margin-bottom: 0;
}

.db-list-actions {
  display: flex;
  align-items: center;
  gap: 12px;
}

.db-count {
  font-size: 13px;
  color: var(--color-text-secondary);
}

.db-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-top: 10px;
}

.db-item {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 16px 18px;
  border: 1px solid var(--color-border);
  border-radius: 12px;
  cursor: pointer;
  transition: all 0.16s ease;
}

.db-item:hover {
  border-color: #4a7ef0;
  background: rgba(74, 126, 240, 0.06);
  transform: translateY(-1px);
  box-shadow: 0 6px 18px rgba(74, 126, 240, 0.16);
}

.db-item-icon {
  width: 44px;
  height: 44px;
  border-radius: 11px;
  display: grid;
  place-items: center;
  font-size: 12px;
  letter-spacing: 0.5px;
  color: #4a7ef0;
  background: rgba(74, 126, 240, 0.12);
  flex-shrink: 0;
}

.db-item-main {
  flex: 1;
  min-width: 0;
}

.db-item-name {
  font-size: 17px;
  font-weight: 500;
  color: var(--color-text);
  margin-bottom: 4px;
}

.db-item-desc {
  font-size: 12px;
  color: var(--color-text-secondary);
}

.db-item-arrow {
  font-size: 18px;
  color: var(--color-text-secondary);
  opacity: 0.5;
}

.db-empty {
  padding: 44px 0;
  text-align: center;
  font-size: 14px;
  color: var(--color-text-secondary);
}

.db-foot {
  margin-top: 26px;
  padding-top: 18px;
  border-top: 1px solid var(--color-border);
  text-align: center;
  font-size: 12px;
  color: var(--color-text-secondary);
  opacity: 0.75;
}
</style>

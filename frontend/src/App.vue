<script setup>
import { computed, h, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NConfigProvider, NMessageProvider, NDialogProvider, NLayout, NLayoutSider,
  NLayoutContent, NMenu, NButton, darkTheme, zhCN, dateZhCN
} from 'naive-ui'
import { pageTable } from './router'

const route = useRoute()
const router = useRouter()

const isDark = ref(localStorage.getItem('theme') === 'dark')
const applyTheme = () => {
  document.documentElement.setAttribute('data-theme', isDark.value ? 'dark' : 'light')
  localStorage.setItem('theme', isDark.value ? 'dark' : 'light')
}
applyTheme()
const toggleTheme = () => { isDark.value = !isDark.value }
watch(isDark, applyTheme)

const theme = computed(() => (isDark.value ? darkTheme : null))
const overrides = computed(() => ({
  common: {
    primaryColor: isDark.value ? '#e5e5e5' : '#3b82f6',
    primaryColorHover: isDark.value ? '#d4d4d4' : '#2563eb',
    primaryColorPressed: isDark.value ? '#a3a3a3' : '#1d4ed8',
    borderRadius: '8px',
    borderRadiusSmall: '6px',
    fontFamily: 'geist-sans, ui-sans-serif, system-ui, sans-serif'
  },
  Card: { borderRadius: '12px', paddingMedium: '20px' }
}))

// sidebar entries in the original order (selection db / npcap help are not in it)
const sidebar = pageTable.filter((p) => p.path !== '/select-db' && p.path !== '/npcap-help')
const menuOptions = sidebar.map((p) => ({ label: p.title, key: p.name }))

const activeKey = ref(route.name)
watch(() => route.name, (n) => { activeKey.value = n })

function onMenu (key) {
  const page = sidebar.find((p) => p.name === key)
  if (page) router.push(page.path)
}

// frameless window controls — the Wails runtime object is injected by the
// webview host and may be absent when the page is opened in a browser
const rt = () => (typeof window !== 'undefined' && window.runtime) || null
const minimise = () => { const w = rt(); if (w && w.WindowMinimise) w.WindowMinimise() }
const toggleMax = () => { const w = rt(); if (w && w.WindowToggleMaximise) w.WindowToggleMaximise() }
const closeWindow = () => {
  // through the normal path (which is what persists the window position)
  const w = rt()
  if (w && w.Quit) w.Quit()
  else if (w && w.WindowClose) w.WindowClose()
}

const appTitle = ref('率土之滨助手')

// 窗口置顶：让主窗口始终显示在其他应用之上
const alwaysOnTop = ref(false)
const toggleTop = () => {
  const w = rt()
  if (!w || !w.WindowSetAlwaysOnTop) return
  alwaysOnTop.value = !alwaysOnTop.value
  w.WindowSetAlwaysOnTop(alwaysOnTop.value)
}

onMounted(() => { document.title = 'StzbHelper - ' + appTitle.value })
</script>

<template>
  <n-config-provider :theme="theme" :theme-overrides="overrides" :locale="zhCN" :date-locale="dateZhCN">
    <n-message-provider>
      <n-dialog-provider>
        <div class="app-shell">
          <div class="titlebar">
            <div class="titlebar-left">
              <div class="titlebar-icon" :class="{ 'titlebar-icon--dark': isDark }">
                <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor">
                  <path d="M4 4h6v6H4zM14 4h6v6h-6zM4 14h6v6H4zM14 14h6v6h-6z" />
                </svg>
              </div>
              <span class="titlebar-text">{{ appTitle }}</span>
            </div>
            <div class="titlebar-controls">
              <button
                class="titlebar-btn"
                :class="{ 'titlebar-btn--on': alwaysOnTop }"
                :title="alwaysOnTop ? '取消置顶' : '窗口置顶'"
                @click="toggleTop"
              >置</button>
              <button class="titlebar-btn" title="最小化" @click="minimise">—</button>
              <button class="titlebar-btn" title="最大化" @click="toggleMax">□</button>
              <button class="titlebar-btn titlebar-btn--close" title="关闭" @click="closeWindow">✕</button>
            </div>
          </div>

          <div class="app-layout">
            <n-layout has-sider style="height: 100%">
              <n-layout-sider :width="200" bordered :native-scrollbar="false">
                <n-menu :options="menuOptions" :value="activeKey" @update:value="onMenu" />
                <div class="sidebar-bottom">
                  <n-button quaternary circle size="small" @click="toggleTheme">
                    {{ isDark ? '☀' : '☾' }}
                  </n-button>
                </div>
              </n-layout-sider>
              <n-layout-content class="main-content">
                <router-view />
              </n-layout-content>
            </n-layout>
          </div>
        </div>
      </n-dialog-provider>
    </n-message-provider>
  </n-config-provider>
</template>

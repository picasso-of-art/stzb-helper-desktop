<script setup>
import { NAlert, NButton, NCard, NSteps, NStep } from 'naive-ui'

function openDownload () {
  // the Wails runtime exposes BrowserOpenURL; fall back to window.open
  const rt = window.runtime
  if (rt && rt.BrowserOpenURL) rt.BrowserOpenURL('https://npcap.com/#download')
  else window.open('https://npcap.com/#download', '_blank')
}
</script>

<template>
  <div style="max-width: 760px; margin: 40px auto">
    <n-card>
      <div style="text-align: center; margin-bottom: 18px">
        <div style="font-size: 22px; font-weight: 700; margin-bottom: 6px">需要安装 Npcap</div>
        <div style="font-size: 13px; opacity: 0.75">
          本软件依赖 Npcap 进行网络数据包捕获，请先安装后再使用
        </div>
      </div>

      <n-alert type="warning" :show-icon="true" style="margin-bottom: 18px">
        Npcap 是 Windows 平台的网络数据包捕获库，本软件通过它监听游戏网络流量以实现自动化功能。
        未安装将无法正常使用。
      </n-alert>

      <div style="font-weight: 600; margin-bottom: 10px">安装步骤</div>
      <n-steps vertical :current="1" size="small">
        <n-step title="访问 Npcap 官网下载安装包" />
        <n-step title="运行安装程序，按默认选项安装即可" />
        <n-step title="安装完成后重新启动本软件" />
      </n-steps>

      <div style="display: flex; gap: 10px; justify-content: center; margin-top: 20px">
        <n-button type="primary" @click="openDownload">下载 Npcap</n-button>
      </div>
    </n-card>
  </div>
</template>

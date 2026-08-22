<template>
  <div class="flex flex-col gap-4 w-72 shrink-0">
    <!-- Monitor Widget: CPU & RAM (Reference: user sketch Image 2) -->
    <div class="glass-panel rounded-xl p-4 border border-border shadow-lg">
      <div class="flex items-center justify-between mb-3">
        <div class="flex items-center space-x-2">
          <svg class="w-4 h-4 text-blue-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 3v2m6-2v2M9 19v2m6-2v2M5 9H3m2 6H3m18-6h-2m2 6h-2M7 19h10a2 2 0 002-2V7a2 2 0 00-2-2H7a2 2 0 00-2 2v10a2 2 0 002 2zM9 9h6v6H9V9z"/>
          </svg>
          <span class="text-xs font-semibold uppercase tracking-wider text-gray-300">System Monitor</span>
        </div>
        <span class="text-[10px] text-gray-400 font-mono">{{ stats.num_cpu || 4 }} Cores</span>
      </div>

      <div class="grid grid-cols-2 gap-3">
        <!-- CPU Circular Gauge -->
        <div class="bg-[#0d1117]/80 rounded-lg p-3 border border-border/60 flex flex-col items-center justify-center">
          <div class="relative w-16 h-16 flex items-center justify-center">
            <svg class="w-full h-full transform -rotate-90" viewBox="0 0 36 36">
              <path
                class="text-gray-800"
                stroke-width="3.5"
                stroke="currentColor"
                fill="none"
                d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831"
              />
              <path
                class="text-cyan-400 transition-all duration-500 ease-out"
                :stroke-dasharray="`${stats.cpu_percent || 0}, 100`"
                stroke-width="3.5"
                stroke-linecap="round"
                stroke="currentColor"
                fill="none"
                d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831"
              />
            </svg>
            <div class="absolute inset-0 flex flex-col items-center justify-center">
              <span class="text-xs font-bold text-white font-mono">{{ stats.cpu_percent || '0' }}%</span>
            </div>
          </div>
          <span class="text-[11px] font-medium text-gray-400 mt-1">CPU Load</span>
        </div>

        <!-- RAM Circular Gauge -->
        <div class="bg-[#0d1117]/80 rounded-lg p-3 border border-border/60 flex flex-col items-center justify-center">
          <div class="relative w-16 h-16 flex items-center justify-center">
            <svg class="w-full h-full transform -rotate-90" viewBox="0 0 36 36">
              <path
                class="text-gray-800"
                stroke-width="3.5"
                stroke="currentColor"
                fill="none"
                d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831"
              />
              <path
                class="text-purple-400 transition-all duration-500 ease-out"
                :stroke-dasharray="`${stats.mem?.percent || 0}, 100`"
                stroke-width="3.5"
                stroke-linecap="round"
                stroke="currentColor"
                fill="none"
                d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831"
              />
            </svg>
            <div class="absolute inset-0 flex flex-col items-center justify-center">
              <span class="text-xs font-bold text-white font-mono">{{ stats.mem?.percent || '0' }}%</span>
            </div>
          </div>
          <span class="text-[11px] font-medium text-gray-400 mt-1">RAM ({{ stats.mem?.total_gb || '0' }} GB Total)</span>
          <span class="text-[10px] text-gray-500 font-mono">{{ stats.mem?.used_gb || '0' }} GB used</span>
        </div>
      </div>
    </div>

    <!-- Storage Widget (Reference: user sketch Image 2) -->
    <div class="glass-panel rounded-xl p-4 border border-border shadow-lg">
      <div class="flex items-center justify-between mb-2">
        <div class="flex items-center space-x-2">
          <svg class="w-4 h-4 text-emerald-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 7v10c0 2 1.5 3 3.5 3h9c2 0 3.5-1 3.5-3V7c0-2-1.5-3-3.5-3h-9C5.5 4 4 5 4 7zm0 5h16M7 8h.01M7 16h.01"/>
          </svg>
          <span class="text-xs font-semibold uppercase tracking-wider text-gray-300">Storage</span>
        </div>
        <span class="text-xs font-mono font-medium text-gray-300">
          {{ stats.disk?.used_gb || '0' }} / {{ stats.disk?.total_gb || '0' }} GB
        </span>
      </div>

      <div class="w-full bg-[#0d1117] rounded-full h-2.5 overflow-hidden border border-border/40 mt-2">
        <div 
          class="bg-gradient-to-r from-emerald-500 to-teal-400 h-2.5 rounded-full transition-all duration-500"
          :style="{ width: `${stats.disk?.percent || 0}%` }">
        </div>
      </div>
      <div class="flex justify-between items-center text-[10px] text-gray-400 font-mono mt-1.5">
        <span>Root FS (/)</span>
        <span>{{ stats.disk?.percent || 0 }}% used</span>
      </div>
    </div>

    <!-- Network Widget (Reference: user sketch Image 2) -->
    <div class="glass-panel rounded-xl p-4 border border-border shadow-lg">
      <div class="flex items-center justify-between mb-2">
        <div class="flex items-center space-x-2">
          <svg class="w-4 h-4 text-amber-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 7h8m0 0v8m0-8l-8 8-4-4-6 6"/>
          </svg>
          <span class="text-xs font-semibold uppercase tracking-wider text-gray-300">Network Traffic</span>
        </div>
        <span class="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-ping"></span>
      </div>

      <div class="grid grid-cols-2 gap-2 mt-2 bg-[#0d1117]/80 rounded-lg p-2.5 border border-border/60 font-mono text-xs">
        <div class="flex flex-col">
          <div class="flex items-center space-x-1 text-gray-400 text-[11px]">
            <span class="text-cyan-400 font-bold">↓ RX</span>
            <span>Download</span>
          </div>
          <span class="text-sm font-semibold text-gray-200 mt-0.5">{{ stats.network?.rx_kb_sec || '0.0' }} KB/s</span>
        </div>

        <div class="flex flex-col">
          <div class="flex items-center space-x-1 text-gray-400 text-[11px]">
            <span class="text-emerald-400 font-bold">↑ TX</span>
            <span>Upload</span>
          </div>
          <span class="text-sm font-semibold text-gray-200 mt-0.5">{{ stats.network?.tx_kb_sec || '0.0' }} KB/s</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { api } from '../api'

const stats = ref({
  num_cpu: 4,
  cpu_percent: '0.0',
  mem: { percent: '0.0', used_gb: '0.0', total_gb: '0.0' },
  disk: { percent: '0.0', used_gb: '0.0', total_gb: '0.0' },
  network: { rx_kb_sec: '0.0', tx_kb_sec: '0.0' }
})

let poller

const fetchStats = async () => {
  try {
    const data = await api.getSystemStats()
    if (data) stats.value = data
  } catch (err) {
    // console.warn('Failed to fetch system stats', err)
  }
}

onMounted(() => {
  fetchStats()
  poller = setInterval(fetchStats, 2000)
})

onUnmounted(() => {
  if (poller) clearInterval(poller)
})
</script>

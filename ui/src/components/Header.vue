<template>
  <header class="h-16 px-6 border-b border-border bg-[#161b22]/90 backdrop-blur-md flex items-center justify-between z-30 sticky top-0">
    <div class="flex items-center space-x-4">
      <div class="flex items-center space-x-3 cursor-pointer" @click="$emit('go-home')">
        <div class="w-9 h-9 rounded-lg bg-gradient-to-tr from-blue-600 to-cyan-400 flex items-center justify-center shadow-lg shadow-blue-500/20">
          <svg class="w-5 h-5 text-white" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
            <polygon points="12 2 2 7 12 12 22 7 12 2"/>
            <polyline points="2 17 12 22 22 17"/>
            <polyline points="2 12 12 17 22 12"/>
          </svg>
        </div>
        <div>
          <div class="text-base font-bold tracking-tight text-white flex items-center gap-2">
            DevOpsOS
            <span class="text-[10px] px-1.5 py-0.5 rounded bg-blue-500/10 text-blue-400 border border-blue-500/20 font-mono font-normal">v1.0</span>
          </div>
          <div class="text-[11px] text-gray-400 font-mono -mt-0.5">Self-Hosted DevOps Operating System</div>
        </div>
      </div>
    </div>

    <!-- Center Clock (Reference to user wireframe) -->
    <div class="hidden md:flex items-center space-x-2 bg-[#0d1117]/80 px-4 py-1.5 rounded-full border border-border/80">
      <span class="w-2 h-2 rounded-full bg-emerald-400 animate-pulse"></span>
      <span class="text-sm font-semibold font-mono text-gray-200">{{ currentTime }}</span>
      <span class="text-xs text-gray-400 font-mono">| Local Host</span>
    </div>

    <!-- Right Actions -->
    <div class="flex items-center space-x-3">
      <button 
        @click="$emit('open-vault')"
        class="flex items-center space-x-2 px-3 py-1.5 rounded-md bg-[#21262d] hover:bg-[#30363d] text-xs font-medium text-gray-200 border border-border transition-all">
        <svg class="w-3.5 h-3.5 text-amber-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z"/>
        </svg>
        <span>Environments & Vault</span>
      </button>

      <button 
        @click="$emit('open-templates')"
        class="flex items-center space-x-2 px-3 py-1.5 rounded-md bg-[#21262d] hover:bg-[#30363d] text-xs font-medium text-gray-200 border border-border transition-all">
        <svg class="w-3.5 h-3.5 text-purple-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 5a1 1 0 011-1h14a1 1 0 011 1v2a1 1 0 01-1 1H5a1 1 0 01-1-1V5zM4 13a1 1 0 011-1h6a1 1 0 011 1v6a1 1 0 01-1 1H5a1 1 0 01-1-1v-6zM16 13a1 1 0 011-1h2a1 1 0 011 1v6a1 1 0 01-1 1h-2a1 1 0 01-1-1v-6z"/>
        </svg>
        <span>Templates</span>
      </button>

      <button 
        @click="$emit('open-appstore')"
        class="flex items-center space-x-2 px-3.5 py-1.5 rounded-md bg-blue-600 hover:bg-blue-500 text-xs font-semibold text-white shadow-md shadow-blue-600/20 transition-all">
        <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4"/>
        </svg>
        <span>App Store</span>
      </button>
    </div>
  </header>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'

defineEmits(['go-home', 'open-vault', 'open-templates', 'open-appstore'])

const currentTime = ref('')

const updateTime = () => {
  const now = new Date()
  currentTime.value = now.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' })
}

let timer
onMounted(() => {
  updateTime()
  timer = setInterval(updateTime, 1000)
})

onUnmounted(() => {
  if (timer) clearInterval(timer)
})
</script>

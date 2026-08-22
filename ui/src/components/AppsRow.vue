<template>
  <section class="flex-1 mt-6 pt-6 border-t border-border">
    <div class="flex items-center justify-between mb-4">
      <div class="flex items-center space-x-2">
        <svg class="w-5 h-5 text-indigo-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2V6zM14 6a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2V6zM4 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2v-2zM14 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2v-2z"/>
        </svg>
        <h2 class="text-lg font-bold text-white tracking-tight">Apps</h2>
      </div>

      <!-- "+" button next to Apps (Reference: user sketch Image 2) -->
      <button 
        @click="$emit('open-appstore')"
        title="Open App Store"
        class="w-7 h-7 rounded-lg bg-[#21262d] hover:bg-blue-600 hover:text-white text-gray-300 border border-border flex items-center justify-center transition-all shadow-sm">
        <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M12 4v16m8-8H4"/>
        </svg>
      </button>
    </div>

    <!-- Installed Tool Tiles -->
    <div class="grid grid-cols-2 sm:grid-cols-4 md:grid-cols-6 lg:grid-cols-8 gap-3.5">
      <!-- System App: App Store -->
      <div 
        @click="$emit('open-appstore')"
        class="glass-card rounded-xl p-3.5 flex flex-col items-center justify-center text-center cursor-pointer group">
        <div class="w-12 h-12 rounded-xl bg-gradient-to-tr from-blue-600 to-indigo-600 flex items-center justify-center text-white mb-2 shadow-md shadow-blue-500/20 group-hover:scale-105 transition-transform">
          <svg class="w-6 h-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 11V7a4 4 0 00-8 0v4M5 9h14l1 12H4L5 9z"/>
          </svg>
        </div>
        <span class="text-xs font-semibold text-gray-200 group-hover:text-white">App Store</span>
        <span class="text-[10px] text-blue-400 font-mono">System</span>
      </div>

      <!-- System App: Credential Vault -->
      <div 
        @click="$emit('open-vault')"
        class="glass-card rounded-xl p-3.5 flex flex-col items-center justify-center text-center cursor-pointer group">
        <div class="w-12 h-12 rounded-xl bg-gradient-to-tr from-amber-600 to-orange-500 flex items-center justify-center text-white mb-2 shadow-md shadow-amber-500/20 group-hover:scale-105 transition-transform">
          <svg class="w-6 h-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z"/>
          </svg>
        </div>
        <span class="text-xs font-semibold text-gray-200 group-hover:text-white">Vault</span>
        <span class="text-[10px] text-amber-400 font-mono">Security</span>
      </div>

      <!-- Installed Apps Dynamic List -->
      <div 
        v-for="app in installedApps" 
        :key="app.id"
        @click="openApp(app)"
        class="glass-card rounded-xl p-3.5 flex flex-col items-center justify-center text-center cursor-pointer group relative">
        
        <div class="w-12 h-12 rounded-xl flex items-center justify-center text-white mb-2 shadow-md group-hover:scale-105 transition-transform"
          :class="{
            'bg-[#d33833]': app.id === 'jenkins',
            'bg-[#2496ed]': app.id === 'docker',
            'bg-[#7b42bc]': app.id === 'terraform',
            'bg-[#24292e] border border-gray-700': app.id === 'github-cli',
            'bg-[#4f46e5]': app.id === 'tailscale',
          }">
          <!-- Tool Icon -->
          <span class="text-lg font-bold font-mono">{{ app.name.slice(0, 2).toUpperCase() }}</span>
        </div>

        <span class="text-xs font-semibold text-gray-200 group-hover:text-white line-clamp-1">{{ app.name }}</span>
        <div class="flex items-center space-x-1 mt-0.5">
          <span class="w-1.5 h-1.5 rounded-full bg-emerald-400"></span>
          <span class="text-[10px] text-gray-400 font-mono">{{ app.category || 'Tool' }}</span>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup>
import { api } from '../api'

const props = defineProps({
  installedApps: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['open-appstore', 'open-vault'])

const openApp = async (app) => {
  if (app.dashboard && app.dashboard.url_pattern) {
    try {
      const res = await api.getAppDashboard(app.id)
      if (res && res.url) {
        window.open(res.url, '_blank')
        return
      }
    } catch (e) {
      // fallback
    }
  }
  // If no dashboard, open App store modal for info
  emit('open-appstore')
}
</script>

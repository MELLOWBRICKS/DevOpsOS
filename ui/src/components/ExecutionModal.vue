<template>
  <div class="fixed inset-0 bg-black/75 backdrop-blur-sm z-50 flex items-center justify-center p-4">
    <div class="glass-panel w-full max-w-3xl h-[80vh] rounded-2xl border border-border flex flex-col overflow-hidden shadow-2xl">
      <!-- Header -->
      <div class="px-6 py-4 border-b border-border flex items-center justify-between bg-[#161b22]">
        <div class="flex items-center space-x-3">
          <div class="w-8 h-8 rounded-lg bg-emerald-600/20 text-emerald-400 flex items-center justify-center border border-emerald-500/30">
            <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M14.752 11.168l-3.197-2.132A1 1 0 0010 9.87v4.263a1 1 0 001.555.832l3.197-2.132a1 1 0 000-1.664z"/>
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 12a9 9 0 11-18 0 9 9 0 0118 0z"/>
            </svg>
          </div>
          <div>
            <div class="flex items-center space-x-2">
              <h3 class="text-base font-bold text-white">Publish & Local Execution Run</h3>
              <span class="px-2 py-0.5 rounded text-[10px] font-mono border font-semibold"
                :class="{
                  'bg-emerald-500/10 text-emerald-400 border-emerald-500/20': job?.status === 'success',
                  'bg-yellow-500/10 text-yellow-400 border-yellow-500/20': job?.status === 'running',
                  'bg-red-500/10 text-red-400 border-red-500/20': job?.status === 'failed'
                }">
                {{ job?.status || 'initializing' }}
              </span>
            </div>
            <p class="text-xs text-gray-400 font-mono">Job ID: {{ job?.id }} | Executing local commands (PRD §12)</p>
          </div>
        </div>

        <button 
          @click="$emit('close')"
          class="w-8 h-8 rounded-lg bg-[#21262d] hover:bg-[#30363d] text-gray-400 hover:text-white flex items-center justify-center transition-colors">
          ✕
        </button>
      </div>

      <!-- Execution Stages List -->
      <div class="p-5 border-b border-border bg-[#0d1117]/80 flex flex-col gap-2">
        <h4 class="text-xs font-bold text-gray-400 uppercase tracking-wider mb-1">Execution Stages</h4>
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
          <div 
            v-for="stage in job?.stages || []" 
            :key="stage.node_id"
            class="p-2.5 rounded-lg bg-[#161b22] border border-border/80 flex items-center justify-between text-xs font-mono">
            <span class="text-gray-300 font-bold truncate max-w-[150px]">{{ stage.name }}</span>
            <span class="capitalize px-1.5 py-0.5 rounded text-[10px]"
              :class="{
                'bg-emerald-500/20 text-emerald-400': stage.status === 'success',
                'bg-yellow-500/20 text-yellow-400 animate-pulse': stage.status === 'running',
                'bg-gray-700 text-gray-400': stage.status === 'pending'
              }">
              {{ stage.status }}
            </span>
          </div>
        </div>
      </div>

      <!-- Terminal Output Log -->
      <div class="flex-1 bg-[#090d13] p-4 font-mono text-xs overflow-y-auto text-emerald-400 leading-relaxed whitespace-pre-wrap selection:bg-emerald-500/30">
        {{ job?.logs || 'Waiting for runner logs...' }}
      </div>

      <!-- Footer -->
      <div class="px-6 py-3 border-t border-border bg-[#161b22] flex justify-end">
        <button 
          @click="$emit('close')"
          class="px-5 py-1.5 rounded-lg bg-blue-600 hover:bg-blue-500 text-white font-semibold text-xs transition-all shadow-md shadow-blue-600/20">
          Done
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
defineProps({
  job: {
    type: Object,
    default: null
  }
})

defineEmits(['close'])
</script>

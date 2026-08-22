<template>
  <div 
    @click="$emit('select-node', data)"
    class="glass-panel rounded-xl p-3.5 border-2 min-w-[200px] shadow-xl cursor-pointer transition-all hover:scale-[1.02]"
    :class="selected ? 'border-blue-400 bg-[#21262d]' : 'border-border/80 bg-[#161b22]/90'">
    
    <!-- Top Row: Icon, Title, Status -->
    <div class="flex items-center justify-between gap-3">
      <div class="flex items-center space-x-2.5">
        <div class="w-8 h-8 rounded-lg flex items-center justify-center text-white font-bold font-mono text-xs shadow-md"
          :class="{
            'bg-[#24292e] border border-gray-700': data.type === 'github',
            'bg-[#d33833]': data.type === 'jenkins',
            'bg-[#2496ed]': data.type === 'docker',
            'bg-[#7b42bc]': data.type === 'terraform',
          }">
          {{ data.type.slice(0, 2).toUpperCase() }}
        </div>
        <div>
          <h4 class="text-xs font-bold text-white tracking-tight">{{ data.label }}</h4>
          <span class="text-[10px] text-gray-400 font-mono">{{ data.type }}</span>
        </div>
      </div>

      <!-- Live Status Dot -->
      <div class="flex items-center space-x-1">
        <span class="w-2 h-2 rounded-full"
          :class="{
            'bg-emerald-400 animate-pulse': data.status === 'running',
            'bg-blue-400': data.status === 'ready',
            'bg-yellow-400': data.status === 'unconfigured',
            'bg-red-400': data.status === 'error',
          }"></span>
      </div>
    </div>

    <!-- Subtitle / Config snippet -->
    <div class="mt-2.5 pt-2 border-t border-border/50 flex items-center justify-between text-[10px] text-gray-400 font-mono">
      <span class="truncate max-w-[130px]">
        {{ getSubtitle(data) }}
      </span>
      <span class="text-gray-500">
        {{ Object.keys(data.variables || {}).length }} vars
      </span>
    </div>

    <!-- Vue Flow Handles -->
    <Handle type="target" :position="Position.Left" class="!bg-blue-500 !w-3 !h-3" />
    <Handle type="source" :position="Position.Right" class="!bg-blue-500 !w-3 !h-3" />
  </div>
</template>

<script setup>
import { Handle, Position } from '@vue-flow/core'

defineProps({
  data: {
    type: Object,
    required: true
  },
  selected: {
    type: Boolean,
    default: false
  }
})

defineEmits(['select-node'])

const getSubtitle = (node) => {
  if (node.type === 'github') {
    return node.config?.branch ? `branch: ${node.config.branch}` : 'git repo'
  }
  if (node.type === 'jenkins') {
    return node.config?.job_name || 'pipeline'
  }
  if (node.type === 'docker') {
    return node.config?.image_name ? `${node.config.image_name}:${node.config.tag || 'latest'}` : 'container'
  }
  if (node.type === 'terraform') {
    return node.config?.provider ? `provider: ${node.config.provider}` : 'hcl stack'
  }
  return 'configured'
}
</script>

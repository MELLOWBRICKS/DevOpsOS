<template>
  <div class="fixed inset-0 bg-black/70 backdrop-blur-sm z-50 flex items-center justify-center p-4">
    <div class="glass-panel w-full max-w-lg rounded-2xl border border-border flex flex-col overflow-hidden shadow-2xl">
      <!-- Header -->
      <div class="px-6 py-4 border-b border-border flex items-center justify-between bg-[#161b22]">
        <div>
          <h3 class="text-base font-bold text-white">Connection Type Picker</h3>
          <p class="text-xs text-gray-400">Select directed pipeline interaction (PRD §7.4)</p>
        </div>

        <button 
          @click="$emit('cancel')"
          class="w-8 h-8 rounded-lg bg-[#21262d] hover:bg-[#30363d] text-gray-400 hover:text-white flex items-center justify-center transition-colors">
          ✕
        </button>
      </div>

      <!-- Source & Target Summary -->
      <div class="px-6 py-3 bg-[#0d1117]/80 border-b border-border flex items-center justify-center space-x-3 text-xs font-mono">
        <span class="px-2 py-1 rounded bg-[#21262d] text-white font-bold">{{ sourceNode?.label }} ({{ sourceNode?.type }})</span>
        <span class="text-blue-400 font-bold">───►</span>
        <span class="px-2 py-1 rounded bg-[#21262d] text-white font-bold">{{ targetNode?.label }} ({{ targetNode?.type }})</span>
      </div>

      <!-- Connection Options List -->
      <div class="p-6 space-y-3 max-h-[60vh] overflow-y-auto">
        <div 
          v-for="opt in availableOptions" 
          :key="opt.value"
          @click="selectedType = opt.value"
          :class="selectedType === opt.value ? 'border-blue-500 bg-blue-500/10' : 'border-border bg-[#0d1117] hover:border-gray-600'"
          class="p-3.5 rounded-xl border cursor-pointer transition-all flex flex-col justify-between">
          <div class="flex items-center justify-between">
            <span class="text-sm font-bold text-white">{{ opt.label }}</span>
            <span v-if="selectedType === opt.value" class="text-blue-400 font-bold text-xs">✓ Selected</span>
          </div>
          <p class="text-xs text-gray-400 mt-1">{{ opt.description }}</p>
        </div>

        <div v-if="availableOptions.length === 0" class="text-center py-6 text-gray-400 text-xs">
          No automated direct connection defined between {{ sourceNode?.type }} and {{ targetNode?.type }}. In v1, Jenkins coordinates cross-tool workflows.
        </div>
      </div>

      <!-- Footer Actions -->
      <div class="px-6 py-3 border-t border-border bg-[#161b22] flex justify-end space-x-3">
        <button 
          @click="$emit('cancel')"
          class="px-4 py-2 rounded-lg bg-[#21262d] hover:bg-[#30363d] text-xs font-medium text-gray-300 transition-colors">
          Cancel
        </button>
        <button 
          @click="confirmConnection"
          :disabled="!selectedType"
          class="px-5 py-2 rounded-lg bg-blue-600 hover:bg-blue-500 disabled:opacity-50 text-xs font-bold text-white shadow-md shadow-blue-600/20 transition-all">
          Connect Nodes
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'

const props = defineProps({
  sourceNode: { type: Object, required: true },
  targetNode: { type: Object, required: true }
})

const emit = defineEmits(['cancel', 'confirm'])

const selectedType = ref('')

const availableOptions = computed(() => {
  const s = props.sourceNode.type
  const t = props.targetNode.type

  // GitHub -> Jenkins
  if (s === 'github' && t === 'jenkins') {
    return [
      { value: 'github_to_jenkins_push', label: 'Trigger on push', description: 'Triggers Jenkins build automatically when commits are pushed to the target branch.' },
      { value: 'github_to_jenkins_pr', label: 'Trigger on pull request', description: 'Triggers Jenkins build validation on incoming Pull Request events.' },
      { value: 'github_to_jenkins_tag', label: 'Trigger on tag', description: 'Triggers Jenkins release pipeline when a new git tag is created.' },
      { value: 'github_to_jenkins_manual', label: 'Manual trigger only', description: 'Only triggers pipeline on manual operator execution.' },
    ]
  }

  // Jenkins -> Docker
  if (s === 'jenkins' && t === 'docker') {
    return [
      { value: 'jenkins_to_docker_build_push', label: 'Build & push image', description: 'Adds pipeline stage to build Docker image and push to configured container registry.' },
      { value: 'jenkins_to_docker_build', label: 'Build image', description: 'Adds pipeline stage to build local Docker container image.' },
      { value: 'jenkins_to_docker_run', label: 'Run container', description: 'Adds pipeline stage to run container with exposed port mappings.' },
      { value: 'jenkins_to_docker_stop', label: 'Stop container', description: 'Adds stage to gracefully stop and clean previous containers.' },
    ]
  }

  // Jenkins -> Terraform
  if (s === 'jenkins' && t === 'terraform') {
    return [
      { value: 'jenkins_to_terraform_apply', label: 'Apply', description: 'Adds pipeline stage to initialize and auto-apply Terraform infrastructure.' },
      { value: 'jenkins_to_terraform_plan', label: 'Plan', description: 'Adds pipeline stage to run terraform init and plan.' },
      { value: 'jenkins_to_terraform_apply_approve', label: 'Apply with manual approval', description: 'Adds plan stage followed by manual interactive operator approval step before apply.' },
      { value: 'jenkins_to_terraform_destroy', label: 'Destroy', description: 'Adds pipeline stage to destroy provisioned Terraform resources.' },
    ]
  }

  return []
})

if (availableOptions.value.length > 0) {
  selectedType.value = availableOptions.value[0].value
}

const confirmConnection = () => {
  const opt = availableOptions.value.find(o => o.value === selectedType.value)
  emit('confirm', {
    connectionType: selectedType.value,
    label: opt ? opt.label : selectedType.value
  })
}
</script>

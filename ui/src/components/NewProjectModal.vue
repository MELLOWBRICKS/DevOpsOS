<template>
  <div class="fixed inset-0 bg-black/70 backdrop-blur-sm z-50 flex items-center justify-center p-4">
    <div class="glass-panel w-full max-w-lg rounded-2xl border border-border flex flex-col overflow-hidden shadow-2xl">
      <!-- Header -->
      <div class="px-6 py-4 border-b border-border flex items-center justify-between bg-[#161b22]">
        <div class="flex items-center space-x-3">
          <div class="w-8 h-8 rounded-lg bg-blue-600/20 text-blue-400 flex items-center justify-center border border-blue-500/30">
            <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4"/>
            </svg>
          </div>
          <div>
            <h3 class="text-base font-bold text-white">Create New Project</h3>
            <p class="text-xs text-gray-400">Initialize a visual DevOps orchestration canvas</p>
          </div>
        </div>

        <button 
          @click="$emit('close')"
          class="w-8 h-8 rounded-lg bg-[#21262d] hover:bg-[#30363d] text-gray-400 hover:text-white flex items-center justify-center transition-colors">
          ✕
        </button>
      </div>

      <div class="p-6 space-y-4">
        <div>
          <label class="block text-xs font-semibold text-gray-300 mb-1">Project Name</label>
          <input 
            v-model="form.name"
            placeholder="e.g. Core Banking Microservices"
            class="w-full px-3.5 py-2 rounded-lg bg-[#0d1117] border border-border text-sm text-white focus:outline-none focus:border-blue-500" />
        </div>

        <div>
          <label class="block text-xs font-semibold text-gray-300 mb-1">Description (Optional)</label>
          <input 
            v-model="form.description"
            placeholder="CI/CD delivery pipeline and Terraform infrastructure"
            class="w-full px-3.5 py-2 rounded-lg bg-[#0d1117] border border-border text-sm text-white focus:outline-none focus:border-blue-500" />
        </div>

        <!-- Mode Selection: Scratch vs Template -->
        <div>
          <label class="block text-xs font-semibold text-gray-300 mb-2">Starting Mode</label>
          <div class="grid grid-cols-2 gap-3">
            <div 
              @click="form.templateId = ''"
              :class="form.templateId === '' ? 'border-blue-500 bg-blue-500/10' : 'border-border bg-[#0d1117]'"
              class="p-3.5 rounded-xl border cursor-pointer flex flex-col justify-between">
              <div class="text-xs font-bold text-white mb-1">Blank Canvas</div>
              <div class="text-[11px] text-gray-400">Pre-loaded with GitHub, Jenkins, Docker, Terraform</div>
            </div>

            <div 
              v-for="tmpl in templates" 
              :key="tmpl.id"
              @click="form.templateId = tmpl.id"
              :class="form.templateId === tmpl.id ? 'border-blue-500 bg-blue-500/10' : 'border-border bg-[#0d1117]'"
              class="p-3.5 rounded-xl border cursor-pointer flex flex-col justify-between">
              <div class="text-xs font-bold text-white mb-1 line-clamp-1">{{ tmpl.name }}</div>
              <div class="text-[11px] text-gray-400 line-clamp-2">{{ tmpl.description }}</div>
            </div>
          </div>
        </div>

        <div class="pt-4 flex justify-end space-x-3 border-t border-border">
          <button 
            @click="$emit('close')"
            class="px-4 py-2 rounded-lg bg-[#21262d] hover:bg-[#30363d] text-xs font-semibold text-gray-300 transition-colors">
            Cancel
          </button>
          <button 
            @click="handleCreate"
            :disabled="!form.name"
            class="px-5 py-2 rounded-lg bg-blue-600 hover:bg-blue-500 disabled:opacity-50 text-xs font-semibold text-white shadow-lg shadow-blue-600/20 transition-all">
            Create & Open Canvas
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { api } from '../api'

const emit = defineEmits(['close', 'created'])

const templates = ref([])
const form = ref({
  name: 'New DevOps Pipeline',
  description: 'Automated CI/CD with Docker and Terraform',
  templateId: ''
})

onMounted(async () => {
  try {
    const list = await api.getTemplates()
    if (list) templates.value = list
  } catch (e) {
    console.error(e)
  }
})

const handleCreate = async () => {
  try {
    const project = await api.createProject({
      name: form.value.name,
      description: form.value.description,
      template_id: form.value.templateId
    })
    emit('created', project)
  } catch (e) {
    alert('Failed to create project: ' + e.message)
  }
}
</script>

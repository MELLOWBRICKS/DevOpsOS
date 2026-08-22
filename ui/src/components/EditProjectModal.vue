<template>
  <div class="fixed inset-0 bg-black/70 backdrop-blur-sm z-50 flex items-center justify-center p-4">
    <div class="glass-panel w-full max-w-lg rounded-2xl border border-border flex flex-col overflow-hidden shadow-2xl">
      <!-- Header -->
      <div class="px-6 py-4 border-b border-border flex items-center justify-between bg-[#161b22]">
        <div class="flex items-center space-x-3">
          <div class="w-8 h-8 rounded-lg bg-blue-600/20 text-blue-400 flex items-center justify-center border border-blue-500/30">
            <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z"/>
            </svg>
          </div>
          <div>
            <h3 class="text-base font-bold text-white">Edit Project Settings</h3>
            <p class="text-xs text-gray-400 font-mono">{{ project.id }}</p>
          </div>
        </div>

        <button 
          @click="$emit('close')"
          class="w-8 h-8 rounded-lg bg-[#21262d] hover:bg-[#30363d] text-gray-400 hover:text-white flex items-center justify-center transition-colors">
          ✕
        </button>
      </div>

      <!-- Form -->
      <div class="p-6 space-y-4">
        <div>
          <label class="block text-xs font-semibold text-gray-300 mb-1">Project Name</label>
          <input 
            v-model="form.name"
            class="w-full px-3.5 py-2 rounded-lg bg-[#0d1117] border border-border text-sm text-white focus:outline-none focus:border-blue-500" />
        </div>

        <div>
          <label class="block text-xs font-semibold text-gray-300 mb-1">Description</label>
          <textarea 
            v-model="form.description"
            rows="3"
            class="w-full px-3.5 py-2 rounded-lg bg-[#0d1117] border border-border text-sm text-white focus:outline-none focus:border-blue-500"></textarea>
        </div>

        <div class="pt-4 flex justify-between items-center border-t border-border">
          <button 
            @click="confirmDelete"
            class="px-3 py-2 rounded-lg bg-red-600/20 hover:bg-red-600/30 text-red-400 text-xs font-semibold border border-red-500/30 transition-colors">
            Delete Project
          </button>

          <div class="flex space-x-2">
            <button 
              @click="$emit('close')"
              class="px-4 py-2 rounded-lg bg-[#21262d] hover:bg-[#30363d] text-xs font-semibold text-gray-300 transition-colors">
              Cancel
            </button>
            <button 
              @click="saveChanges"
              class="px-5 py-2 rounded-lg bg-blue-600 hover:bg-blue-500 text-xs font-semibold text-white shadow-lg shadow-blue-600/20 transition-all">
              Save Changes
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'

const props = defineProps({
  project: {
    type: Object,
    required: true
  }
})

const emit = defineEmits(['close', 'save', 'delete'])

const form = ref({
  name: props.project.name,
  description: props.project.description || ''
})

const saveChanges = () => {
  emit('save', {
    ...props.project,
    name: form.value.name,
    description: form.value.description
  })
}

const confirmDelete = () => {
  if (confirm(`Are you sure you want to permanently delete project "${props.project.name}"?`)) {
    emit('delete', props.project.id)
  }
}
</script>

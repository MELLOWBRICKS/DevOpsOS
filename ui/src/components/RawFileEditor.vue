<template>
  <div class="fixed inset-0 bg-black/75 backdrop-blur-sm z-50 flex items-center justify-center p-4">
    <div class="glass-panel w-full max-w-4xl h-[85vh] rounded-2xl border border-border flex flex-col overflow-hidden shadow-2xl">
      <!-- Header -->
      <div class="px-6 py-4 border-b border-border flex items-center justify-between bg-[#161b22]">
        <div class="flex items-center space-x-3">
          <div class="w-8 h-8 rounded-lg bg-blue-600/20 text-blue-400 flex items-center justify-center border border-blue-500/30">
            <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 20l4-16m4 4l4 4-4 4M6 16l-4-4 4-4"/>
            </svg>
          </div>
          <div>
            <div class="flex items-center space-x-2">
              <h3 class="text-base font-bold text-white font-mono">{{ activeFilename }}</h3>
              
              <!-- Ownership Status Badge (PRD §7.5) -->
              <span 
                :class="isUserOwned ? 'bg-amber-500/10 text-amber-400 border-amber-500/30' : 'bg-blue-500/10 text-blue-400 border-blue-500/30'"
                class="px-2 py-0.5 rounded text-[10px] font-mono border font-semibold">
                {{ isUserOwned ? 'User-Owned (Manual Edits)' : 'Managed by DevOpsOS' }}
              </span>
            </div>
            <p class="text-xs text-gray-400">One-way raw config editor (PRD §7.5)</p>
          </div>
        </div>

        <div class="flex items-center space-x-3">
          <!-- File Selector Tabs -->
          <div class="flex items-center bg-[#0d1117] p-1 rounded-lg border border-border/80">
            <button 
              v-for="fn in availableFiles" 
              :key="fn"
              @click="switchFile(fn)"
              :class="activeFilename === fn ? 'bg-[#21262d] text-white font-bold' : 'text-gray-400 hover:text-gray-200'"
              class="px-2.5 py-1 rounded text-xs font-mono transition-all">
              {{ fn }}
            </button>
          </div>

          <button 
            @click="$emit('close')"
            class="w-8 h-8 rounded-lg bg-[#21262d] hover:bg-[#30363d] text-gray-400 hover:text-white flex items-center justify-center transition-colors">
            ✕
          </button>
        </div>
      </div>

      <!-- Warning Note on One-Way Raw Editing (PRD §7.5) -->
      <div v-if="!isUserOwned" class="px-6 py-2 bg-blue-950/40 border-b border-blue-900/40 text-[11px] text-blue-300 flex items-center justify-between">
        <span>ℹ️ This file is managed by DevOpsOS generators. Saving manual changes here will mark it as <strong>user-owned</strong>.</span>
      </div>
      <div v-else class="px-6 py-2 bg-amber-950/40 border-b border-amber-900/40 text-[11px] text-amber-300 flex items-center justify-between">
        <span>⚠️ This file is <strong>user-owned</strong>. Visual form updates will not overwrite it until you reset to managed.</span>
        <button 
          @click="resetToManaged"
          class="px-2.5 py-1 rounded bg-amber-600/30 hover:bg-amber-600/50 text-amber-200 text-xs font-bold border border-amber-500/40 transition-colors">
          Reset to Managed
        </button>
      </div>

      <!-- Code Editor Area -->
      <div class="flex-1 bg-[#090d13] p-4 font-mono text-xs overflow-hidden flex flex-col">
        <textarea 
          v-model="editorContent"
          spellcheck="false"
          placeholder="# Empty file"
          class="w-full flex-1 bg-transparent text-gray-200 resize-none focus:outline-none leading-relaxed font-mono selection:bg-blue-600/40"></textarea>
      </div>

      <!-- Footer Actions -->
      <div class="px-6 py-3 border-t border-border bg-[#161b22] flex items-center justify-between">
        <div class="text-[11px] text-gray-400 font-mono">
          Lines: {{ lineCount }} | Characters: {{ editorContent.length }}
        </div>

        <div class="flex items-center space-x-3">
          <button 
            @click="$emit('close')"
            class="px-4 py-1.5 rounded-lg bg-[#21262d] hover:bg-[#30363d] text-xs font-medium text-gray-300 transition-colors">
            Close
          </button>

          <button 
            @click="saveContent"
            :disabled="saving"
            class="px-5 py-1.5 rounded-lg bg-blue-600 hover:bg-blue-500 disabled:opacity-50 text-xs font-bold text-white shadow-md shadow-blue-600/20 transition-all flex items-center space-x-1.5">
            <span v-if="saving" class="w-3 h-3 border-2 border-white/30 border-t-white rounded-full animate-spin"></span>
            <span>{{ saving ? 'Saving...' : 'Save File (Mark User-Owned)' }}</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { api } from '../api'

const props = defineProps({
  project: {
    type: Object,
    required: true
  },
  initialFile: {
    type: String,
    default: 'Jenkinsfile'
  }
})

const emit = defineEmits(['close', 'updated'])

const activeFilename = ref(props.initialFile)
const editorContent = ref('')
const saving = ref(false)

const availableFiles = computed(() => {
  const files = Object.keys(props.project.raw_files || {})
  if (files.length === 0) return ['Jenkinsfile', 'docker-compose.yml', 'main.tf']
  return files
})

const isUserOwned = computed(() => {
  const f = props.project.raw_files?.[activeFilename.value]
  return f ? f.user_owned : false
})

const lineCount = computed(() => {
  return editorContent.value.split('\n').length
})

const switchFile = (filename) => {
  activeFilename.value = filename
  const f = props.project.raw_files?.[filename]
  editorContent.value = f ? f.content : ''
}

onMounted(() => {
  switchFile(props.initialFile)
})

watch(() => props.project, () => {
  switchFile(activeFilename.value)
}, { deep: true })

const saveContent = async () => {
  saving.value = true
  try {
    const updated = await api.updateRawFile(props.project.id, activeFilename.value, editorContent.value)
    if (!props.project.raw_files) props.project.raw_files = {}
    props.project.raw_files[activeFilename.value] = updated
    emit('updated', props.project)
    alert(`File ${activeFilename.value} saved and marked as user-owned.`)
  } catch (e) {
    alert('Failed to save file: ' + e.message)
  } finally {
    saving.value = false
  }
}

const resetToManaged = async () => {
  if (!confirm(`Are you sure you want to reset ${activeFilename.value} to managed? This is destructive and will discard manual edits.`)) return
  try {
    const regenerated = await api.resetRawFile(props.project.id, activeFilename.value)
    if (!props.project.raw_files) props.project.raw_files = {}
    props.project.raw_files[activeFilename.value] = regenerated
    editorContent.value = regenerated.content
    emit('updated', props.project)
    alert(`File ${activeFilename.value} reset to managed fresh from canonical model.`)
  } catch (e) {
    alert('Failed to reset: ' + e.message)
  }
}
</script>

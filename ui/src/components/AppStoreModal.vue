<template>
  <div class="fixed inset-0 bg-black/70 backdrop-blur-sm z-50 flex items-center justify-center p-4">
    <div class="glass-panel w-full max-w-4xl max-h-[85vh] rounded-2xl border border-border flex flex-col overflow-hidden shadow-2xl">
      <!-- Header -->
      <div class="px-6 py-4 border-b border-border flex items-center justify-between bg-[#161b22]">
        <div class="flex items-center space-x-3">
          <div class="w-8 h-8 rounded-lg bg-blue-600/20 text-blue-400 flex items-center justify-center border border-blue-500/30">
            <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 11V7a4 4 0 00-8 0v4M5 9h14l1 12H4L5 9z"/>
            </svg>
          </div>
          <div>
            <h3 class="text-base font-bold text-white">DevOps App Store</h3>
            <p class="text-xs text-gray-400">Install single tools via Docker Compose or native idempotent scripts</p>
          </div>
        </div>

        <button 
          @click="$emit('close')"
          class="w-8 h-8 rounded-lg bg-[#21262d] hover:bg-[#30363d] text-gray-400 hover:text-white flex items-center justify-center transition-colors">
          ✕
        </button>
      </div>

      <!-- Categories & Queue Bar -->
      <div class="px-6 py-3 border-b border-border bg-[#0d1117]/80 flex items-center justify-between flex-wrap gap-2">
        <div class="flex items-center space-x-2 overflow-x-auto">
          <button 
            v-for="cat in categories" 
            :key="cat"
            @click="selectedCategory = cat"
            :class="selectedCategory === cat ? 'bg-blue-600 text-white' : 'bg-[#21262d] text-gray-400 hover:text-gray-200'"
            class="px-3 py-1 rounded-md text-xs font-medium transition-all">
            {{ cat }}
          </button>
        </div>

        <!-- Queue Trigger Button -->
        <button 
          v-if="queuedAppIds.length > 0"
          @click="showQueueDrawer = true"
          class="flex items-center space-x-2 px-3 py-1 rounded-md bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-semibold shadow-md animate-bounce">
          <span>Batch Queue ({{ queuedAppIds.length }})</span>
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7"/>
          </svg>
        </button>
      </div>

      <!-- App Grid Content -->
      <div class="flex-1 overflow-y-auto p-6 grid grid-cols-1 md:grid-cols-2 gap-4">
        <div 
          v-for="app in filteredApps" 
          :key="app.id"
          class="glass-card rounded-xl p-4 border border-border flex flex-col justify-between">
          
          <div>
            <div class="flex items-start justify-between">
              <div class="flex items-center space-x-3">
                <div class="w-10 h-10 rounded-lg flex items-center justify-center text-white font-bold font-mono"
                  :class="{
                    'bg-[#d33833]': app.id === 'jenkins',
                    'bg-[#2496ed]': app.id === 'docker',
                    'bg-[#7b42bc]': app.id === 'terraform',
                    'bg-[#24292e] border border-gray-700': app.id === 'github-cli',
                    'bg-[#4f46e5]': app.id === 'tailscale',
                  }">
                  {{ app.name.slice(0, 2).toUpperCase() }}
                </div>
                <div>
                  <h4 class="text-sm font-bold text-white">{{ app.name }}</h4>
                  <span class="text-[11px] text-gray-400 font-mono">{{ app.category }}</span>
                </div>
              </div>

              <!-- Install Path Badges -->
              <div class="flex flex-col items-end gap-1">
                <span v-if="app.install.docker" class="px-1.5 py-0.5 rounded text-[9px] bg-blue-500/10 text-blue-400 border border-blue-500/20 font-mono">
                  Docker
                </span>
                <span v-if="app.install.native" class="px-1.5 py-0.5 rounded text-[9px] bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 font-mono">
                  Native ({{ app.install.native.type }})
                </span>
              </div>
            </div>

            <p class="text-xs text-gray-300 mt-3 leading-relaxed">
              {{ app.description }}
            </p>
          </div>

          <!-- Actions -->
          <div class="mt-4 pt-3 border-t border-border/50 flex items-center justify-between">
            <div class="flex items-center space-x-2">
              <button 
                v-if="app.dashboard?.url_pattern"
                @click="openDashboard(app.id)"
                class="px-2.5 py-1 rounded bg-[#21262d] hover:bg-[#30363d] text-gray-200 text-xs font-medium border border-border flex items-center space-x-1">
                <span>Dashboard</span>
                <svg class="w-3 h-3 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 6H6a2 2 0 00-2 2v10a2 2 0 002 2h10a2 2 0 002-2v-4M14 4h6m0 0v6m0-6L10 14"/>
                </svg>
              </button>
            </div>

            <button 
              @click="toggleQueue(app.id)"
              :class="isQueued(app.id) ? 'bg-emerald-600 text-white' : 'bg-blue-600 hover:bg-blue-500 text-white'"
              class="px-3 py-1 rounded-md text-xs font-semibold shadow-sm transition-all flex items-center space-x-1.5">
              <span v-if="isQueued(app.id)">✓ Queued</span>
              <span v-else>+ Add to Queue</span>
            </button>
          </div>
        </div>
      </div>

      <!-- Batch Queue Execution Drawer / Modal -->
      <div v-if="showQueueDrawer" class="p-6 border-t border-border bg-[#161b22] flex flex-col gap-3">
        <div class="flex items-center justify-between">
          <h4 class="text-sm font-bold text-white flex items-center gap-2">
            <span>Batch Installation Queue (PRD §6.3)</span>
            <span class="text-xs text-gray-400 font-normal">({{ queuedAppIds.length }} tools selected)</span>
          </h4>
          <button @click="showQueueDrawer = false" class="text-xs text-gray-400 hover:text-white">Close Queue</button>
        </div>

        <!-- Selected Items Status List -->
        <div class="flex flex-col gap-2 max-h-40 overflow-y-auto pr-1">
          <div 
            v-for="appId in queuedAppIds" 
            :key="appId"
            class="flex items-center justify-between p-2 rounded-lg bg-[#0d1117] border border-border/80 text-xs">
            <span class="font-bold text-gray-200">{{ getAppName(appId) }}</span>
            <span class="text-[11px] font-mono"
              :class="{
                'text-yellow-400': getItemStatus(appId) === 'running',
                'text-emerald-400': getItemStatus(appId) === 'success',
                'text-red-400': getItemStatus(appId) === 'failed',
                'text-gray-400': getItemStatus(appId) === 'pending'
              }">
              {{ getItemStatus(appId) }}
            </span>
          </div>
        </div>

        <div class="flex items-center justify-between pt-2">
          <button 
            @click="queuedAppIds = []" 
            :disabled="installing"
            class="text-xs text-gray-400 hover:text-red-400 transition-colors">
            Clear Queue
          </button>

          <button 
            @click="startBatchInstall"
            :disabled="installing || queuedAppIds.length === 0"
            class="px-4 py-2 rounded-md bg-emerald-600 hover:bg-emerald-500 disabled:opacity-50 text-white font-semibold text-xs flex items-center space-x-2 shadow-lg shadow-emerald-600/20">
            <span v-if="installing" class="w-3.5 h-3.5 border-2 border-white/30 border-t-white rounded-full animate-spin"></span>
            <span>{{ installing ? 'Installing Batch...' : 'Start Batch Install' }}</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { api } from '../api'

defineEmits(['close'])

const apps = ref([])
const categories = ['All', 'CI/CD', 'Containerization', 'Infrastructure as Code', 'Version Control', 'Networking']
const selectedCategory = ref('All')
const queuedAppIds = ref([])
const showQueueDrawer = ref(false)
const installing = ref(false)
const jobStatus = ref(null)

const fetchApps = async () => {
  try {
    const data = await api.getApps()
    if (data) apps.value = data
  } catch (err) {
    console.error(err)
  }
}

onMounted(fetchApps)

const filteredApps = computed(() => {
  if (selectedCategory.value === 'All') return apps.value
  return apps.value.filter(a => a.category === selectedCategory.value)
})

const isQueued = (id) => queuedAppIds.value.includes(id)

const toggleQueue = (id) => {
  if (isQueued(id)) {
    queuedAppIds.value = queuedAppIds.value.filter(x => x !== id)
  } else {
    queuedAppIds.value.push(id)
    showQueueDrawer.value = true
  }
}

const getAppName = (id) => {
  const a = apps.value.find(x => x.id === id)
  return a ? a.name : id
}

const getItemStatus = (id) => {
  if (!jobStatus.value) return 'pending'
  const item = jobStatus.value.items?.find(x => x.id === id)
  return item ? item.status : 'pending'
}

const openDashboard = async (id) => {
  try {
    const res = await api.getAppDashboard(id)
    if (res?.url) window.open(res.url, '_blank')
  } catch (e) {
    alert('Dashboard could not be resolved')
  }
}

const startBatchInstall = async () => {
  if (queuedAppIds.value.length === 0) return
  installing.value = true
  try {
    const job = await api.startBatchInstall(queuedAppIds.value, 'native')
    jobStatus.value = job
    
    // Poll job status
    const poller = setInterval(async () => {
      const updated = await api.getBatchInstallStatus(job.job_id)
      jobStatus.value = updated
      if (updated.status === 'completed' || updated.status === 'partially_failed') {
        clearInterval(poller)
        installing.value = false
        await fetchApps()
      }
    }, 800)
  } catch (e) {
    alert('Batch install failed to start: ' + e.message)
    installing.value = false
  }
}
</script>

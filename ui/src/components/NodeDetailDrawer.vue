<template>
  <div class="fixed inset-y-0 right-0 w-96 glass-panel border-l border-border z-40 flex flex-col shadow-2xl animate-in slide-in-from-right duration-200">
    <!-- Top Header (Exact user sketch Image 1 layout) -->
    <div class="p-5 border-b border-border bg-[#161b22]/90 flex items-start justify-between">
      <div class="flex items-start space-x-3.5">
        <!-- Logo -->
        <div class="w-12 h-12 rounded-xl flex items-center justify-center text-white font-bold font-mono text-base shadow-lg"
          :class="{
            'bg-[#24292e] border border-gray-700': node.type === 'github',
            'bg-[#d33833]': node.type === 'jenkins',
            'bg-[#2496ed]': node.type === 'docker',
            'bg-[#7b42bc]': node.type === 'terraform',
          }">
          {{ node.type.slice(0, 2).toUpperCase() }}
        </div>

        <div>
          <!-- Bold Name of App -->
          <h3 class="text-base font-bold text-white tracking-tight">{{ node.label }}</h3>
          <div class="text-[11px] text-gray-400 font-mono">type: {{ node.type }}</div>
          
          <!-- Status: running or error or stopped or paused (Reference Image 1) -->
          <div class="flex items-center space-x-2 mt-1">
            <select 
              v-model="node.status"
              class="bg-[#0d1117] text-xs font-mono font-medium text-gray-200 rounded px-2 py-0.5 border border-border focus:outline-none focus:border-blue-500">
              <option value="ready">Ready</option>
              <option value="running">Running</option>
              <option value="paused">Paused</option>
              <option value="stopped">Stopped</option>
              <option value="error">Error</option>
            </select>
          </div>
        </div>
      </div>

      <!-- Window Controls (Reference Image 1) -->
      <button 
        @click="$emit('close')"
        class="w-7 h-7 rounded-lg bg-[#21262d] hover:bg-[#30363d] text-gray-400 hover:text-white flex items-center justify-center text-xs transition-colors">
        ✕
      </button>
    </div>

    <!-- Action Buttons Row (Reference Image 1: [dashboard] [Jenkinsfile]) -->
    <div class="p-4 border-b border-border bg-[#0d1117]/80 flex items-center gap-2 flex-wrap">
      <!-- Dashboard Button -->
      <button 
        @click="openDashboard"
        class="flex-1 px-3 py-2 rounded-lg bg-[#21262d] hover:bg-[#30363d] text-white text-xs font-semibold border border-border flex items-center justify-center space-x-1.5 shadow-sm transition-all">
        <svg class="w-3.5 h-3.5 text-blue-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 6H6a2 2 0 00-2 2v10a2 2 0 002 2h10a2 2 0 002-2v-4M14 4h6m0 0v6m0-6L10 14"/>
        </svg>
        <span>Dashboard</span>
      </button>

      <!-- Raw Config File Button (Jenkinsfile / main.tf / docker-compose.yml) -->
      <button 
        @click="$emit('open-raw-editor', node)"
        class="flex-1 px-3 py-2 rounded-lg bg-blue-600/20 hover:bg-blue-600/30 text-blue-400 text-xs font-semibold border border-blue-500/30 flex items-center justify-center space-x-1.5 shadow-sm transition-all">
        <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 20l4-16m4 4l4 4-4 4M6 16l-4-4 4-4"/>
        </svg>
        <span>{{ getRawButtonLabel() }}</span>
      </button>
    </div>

    <!-- Scrollable Body: Configuration & Variables -->
    <div class="flex-1 overflow-y-auto p-5 space-y-5">
      <!-- Node Form Settings -->
      <div class="space-y-3">
        <div class="flex items-center justify-between">
          <h4 class="text-xs font-bold text-gray-300 uppercase tracking-wider">Node Configuration</h4>
          <span class="text-[10px] text-blue-400 font-mono">Customizable</span>
        </div>

        <!-- Label -->
        <div>
          <label class="block text-[11px] text-gray-400 mb-1">Display Label</label>
          <input 
            v-model="node.label"
            class="w-full px-3 py-1.5 rounded-lg bg-[#0d1117] border border-border text-xs text-white focus:outline-none focus:border-blue-500" />
        </div>

        <!-- Custom Dashboard URL / Port (User Configurable) -->
        <div>
          <label class="block text-[11px] text-gray-400 mb-1">Dashboard URL / Port</label>
          <input 
            v-model="node.config.dashboard_url"
            placeholder="e.g. http://localhost:8081 or http://192.168.1.50:9000"
            class="w-full px-3 py-1.5 rounded-lg bg-[#0d1117] border border-border text-xs text-white font-mono focus:outline-none focus:border-blue-500" />
          <span class="text-[10px] text-gray-500 font-mono">Set where this tool dashboard is reachable</span>
        </div>

        <!-- GitHub fields -->
        <template v-if="node.type === 'github'">
          <div>
            <label class="block text-[11px] text-gray-400 mb-1">Repository URL</label>
            <input 
              v-model="node.config.repo_url"
              placeholder="https://github.com/org/repo.git"
              class="w-full px-3 py-1.5 rounded-lg bg-[#0d1117] border border-border text-xs text-white font-mono focus:outline-none focus:border-blue-500" />
          </div>
          <div>
            <label class="block text-[11px] text-gray-400 mb-1">Branch</label>
            <input 
              v-model="node.config.branch"
              placeholder="main"
              class="w-full px-3 py-1.5 rounded-lg bg-[#0d1117] border border-border text-xs text-white font-mono focus:outline-none focus:border-blue-500" />
          </div>
        </template>

        <!-- Jenkins fields -->
        <template v-if="node.type === 'jenkins'">
          <div>
            <label class="block text-[11px] text-gray-400 mb-1">Jenkins Master URL</label>
            <input 
              v-model="node.config.jenkins_url"
              placeholder="e.g. http://localhost:8081"
              class="w-full px-3 py-1.5 rounded-lg bg-[#0d1117] border border-border text-xs text-white font-mono focus:outline-none focus:border-blue-500" />
          </div>
          <div>
            <label class="block text-[11px] text-gray-400 mb-1">Job / Pipeline Name</label>
            <input 
              v-model="node.config.job_name"
              placeholder="my-pipeline"
              class="w-full px-3 py-1.5 rounded-lg bg-[#0d1117] border border-border text-xs text-white font-mono focus:outline-none focus:border-blue-500" />
          </div>
        </template>

        <!-- Docker fields -->
        <template v-if="node.type === 'docker'">
          <div>
            <label class="block text-[11px] text-gray-400 mb-1">Image Name</label>
            <input 
              v-model="node.config.image_name"
              placeholder="app-service"
              class="w-full px-3 py-1.5 rounded-lg bg-[#0d1117] border border-border text-xs text-white font-mono focus:outline-none focus:border-blue-500" />
          </div>
          <div class="grid grid-cols-2 gap-2">
            <div>
              <label class="block text-[11px] text-gray-400 mb-1">Tag</label>
              <input 
                v-model="node.config.tag"
                placeholder="latest"
                class="w-full px-3 py-1.5 rounded-lg bg-[#0d1117] border border-border text-xs text-white font-mono focus:outline-none focus:border-blue-500" />
            </div>
            <div>
              <label class="block text-[11px] text-gray-400 mb-1">Port Mappings</label>
              <input 
                v-model="node.config.ports"
                placeholder="3000:3000"
                class="w-full px-3 py-1.5 rounded-lg bg-[#0d1117] border border-border text-xs text-white font-mono focus:outline-none focus:border-blue-500" />
            </div>
          </div>
        </template>

        <!-- Terraform fields -->
        <template v-if="node.type === 'terraform'">
          <div>
            <label class="block text-[11px] text-gray-400 mb-1">Cloud Provider</label>
            <select 
              v-model="node.config.provider"
              class="w-full px-3 py-1.5 rounded-lg bg-[#0d1117] border border-border text-xs text-white focus:outline-none focus:border-blue-500">
              <option value="aws">AWS (Amazon Web Services)</option>
              <option value="google">Google Cloud (GCP)</option>
              <option value="azurerm">Azure</option>
              <option value="docker">Docker Provider</option>
              <option value="local">Local Provider</option>
            </select>
          </div>
          <div>
            <label class="block text-[11px] text-gray-400 mb-1">Target Region</label>
            <input 
              v-model="node.config.region"
              placeholder="us-east-1"
              class="w-full px-3 py-1.5 rounded-lg bg-[#0d1117] border border-border text-xs text-white font-mono focus:outline-none focus:border-blue-500" />
          </div>
          <div>
            <label class="block text-[11px] text-gray-400 mb-1">Credential ID (from Vault)</label>
            <input 
              v-model="node.config.credential_id"
              placeholder="e.g. cred-12345678"
              class="w-full px-3 py-1.5 rounded-lg bg-[#0d1117] border border-border text-xs text-white font-mono focus:outline-none focus:border-blue-500" />
          </div>
        </template>
      </div>

      <!-- Variables Section (Exact user sketch Image 1: similar to CasaOS & ZimaOS) -->
      <div class="space-y-3 pt-3 border-t border-border">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-1.5">
            <h4 class="text-xs font-bold text-gray-300 uppercase tracking-wider">Variables</h4>
            <span class="text-[10px] text-gray-500 font-mono">(CasaOS / ZimaOS style)</span>
          </div>
          <button 
            @click="addVariable"
            class="text-xs text-blue-400 hover:text-blue-300 font-semibold">
            + Add Var
          </button>
        </div>

        <div class="space-y-2">
          <div 
            v-for="(val, key) in node.variables" 
            :key="key"
            class="flex items-center gap-1.5">
            <input 
              :value="key" 
              @change="updateVarKey(key, $event.target.value)"
              placeholder="KEY"
              class="w-2/5 px-2.5 py-1 rounded bg-[#0d1117] border border-border text-xs text-white font-mono uppercase focus:outline-none focus:border-blue-500" />
            <span class="text-gray-500 font-bold">:</span>
            <input 
              v-model="node.variables[key]" 
              placeholder="VALUE"
              class="flex-1 px-2.5 py-1 rounded bg-[#0d1117] border border-border text-xs text-white font-mono focus:outline-none focus:border-blue-500" />
            <button 
              @click="deleteVar(key)"
              class="text-gray-500 hover:text-red-400 p-1 text-xs">
              ✕
            </button>
          </div>

          <div v-if="!node.variables || Object.keys(node.variables).length === 0" class="text-[11px] text-gray-500 italic">
            No environment variables configured.
          </div>
        </div>
      </div>
    </div>

    <!-- Bottom Actions: Save & Delete Node -->
    <div class="p-4 border-t border-border bg-[#161b22]/90 flex items-center space-x-2">
      <button 
        @click="confirmDeleteNode"
        title="Delete this node from canvas"
        class="px-3 py-2 rounded-lg bg-red-600/20 hover:bg-red-600/30 text-red-400 border border-red-500/30 font-semibold text-xs transition-all flex items-center justify-center">
        <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"/>
        </svg>
      </button>

      <button 
        @click="$emit('save-node', node)"
        class="flex-1 py-2 rounded-lg bg-blue-600 hover:bg-blue-500 text-white font-semibold text-xs shadow-md shadow-blue-600/20 transition-all">
        Save & Sync Model
      </button>
    </div>
  </div>
</template>

<script setup>
const props = defineProps({
  node: {
    type: Object,
    required: true
  }
})

const emit = defineEmits(['close', 'save-node', 'open-raw-editor', 'delete-node'])

const openDashboard = () => {
  // Read custom dashboard URL or specific tool URL
  const customUrl = props.node.config?.dashboard_url || props.node.config?.jenkins_url
  if (customUrl) {
    window.open(customUrl, '_blank')
    return
  }

  // If none set, prompt user
  const input = prompt(`Enter Dashboard URL for ${props.node.label}:`, 'http://localhost:8081')
  if (input) {
    props.node.config.dashboard_url = input
    window.open(input, '_blank')
  }
}

const getRawButtonLabel = () => {
  switch (props.node.type) {
    case 'jenkins': return 'Jenkinsfile'
    case 'terraform': return 'main.tf'
    case 'docker': return 'Compose YAML'
    default: return 'Raw Config'
  }
}

const addVariable = () => {
  if (!props.node.variables) props.node.variables = {}
  const key = `VAR_${Object.keys(props.node.variables).length + 1}`
  props.node.variables[key] = 'value'
}

const updateVarKey = (oldKey, newKey) => {
  if (!newKey || oldKey === newKey) return
  const val = props.node.variables[oldKey]
  delete props.node.variables[oldKey]
  props.node.variables[newKey] = val
}

const deleteVar = (key) => {
  delete props.node.variables[key]
}

const confirmDeleteNode = () => {
  if (confirm(`Are you sure you want to delete node "${props.node.label}" and its connections from this project?`)) {
    emit('delete-node', props.node.id)
  }
}
</script>

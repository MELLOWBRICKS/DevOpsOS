<template>
  <div class="fixed inset-0 bg-black/70 backdrop-blur-sm z-50 flex items-center justify-center p-4">
    <div class="glass-panel w-full max-w-2xl max-h-[85vh] rounded-2xl border border-border flex flex-col overflow-hidden shadow-2xl">
      <!-- Header -->
      <div class="px-6 py-4 border-b border-border flex items-center justify-between bg-[#161b22]">
        <div class="flex items-center space-x-3">
          <div class="w-8 h-8 rounded-lg bg-amber-600/20 text-amber-400 flex items-center justify-center border border-amber-500/30">
            <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z"/>
            </svg>
          </div>
          <div>
            <h3 class="text-base font-bold text-white">Environments & Vault</h3>
            <p class="text-xs text-gray-400">Local AES-256-GCM encrypted credential store (PRD §8)</p>
          </div>
        </div>

        <button 
          @click="$emit('close')"
          class="w-8 h-8 rounded-lg bg-[#21262d] hover:bg-[#30363d] text-gray-400 hover:text-white flex items-center justify-center transition-colors">
          ✕
        </button>
      </div>

      <!-- Credential List -->
      <div class="flex-1 overflow-y-auto p-6 space-y-4">
        <!-- Add New Button -->
        <div class="flex justify-between items-center">
          <span class="text-xs text-gray-400 font-mono">{{ credentials.length }} Secret{{ credentials.length === 1 ? '' : 's' }} stored</span>
          <button 
            @click="showAddForm = !showAddForm"
            class="px-3 py-1.5 rounded-md bg-amber-600 hover:bg-amber-500 text-white text-xs font-semibold shadow-sm transition-all flex items-center space-x-1">
            <span>{{ showAddForm ? 'Cancel' : '+ New Credential' }}</span>
          </button>
        </div>

        <!-- Add Form -->
        <div v-if="showAddForm" class="p-4 rounded-xl bg-[#0d1117] border border-amber-500/30 space-y-3">
          <h4 class="text-xs font-bold text-amber-400 uppercase tracking-wider">Store New Secret</h4>
          
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-[11px] text-gray-400 mb-1">Credential Name</label>
              <input 
                v-model="newCred.name"
                placeholder="e.g. AWS Production Key"
                class="w-full px-3 py-1.5 rounded bg-[#161b22] border border-border text-xs text-white focus:outline-none focus:border-amber-500" />
            </div>

            <div>
              <label class="block text-[11px] text-gray-400 mb-1">Type</label>
              <select 
                v-model="newCred.type"
                class="w-full px-3 py-1.5 rounded bg-[#161b22] border border-border text-xs text-white focus:outline-none focus:border-amber-500">
                <option value="token">Token / API Key / Secret</option>
                <option value="ssh_key">SSH Private Key</option>
                <option value="password">Username / Password</option>
              </select>
            </div>
          </div>

          <div>
            <label class="block text-[11px] text-gray-400 mb-1">Secret Value (Encrypted at Rest)</label>
            <textarea 
              v-model="newCred.value"
              rows="2"
              placeholder="Paste raw private key, secret token, or password..."
              class="w-full px-3 py-1.5 rounded bg-[#161b22] border border-border text-xs font-mono text-white focus:outline-none focus:border-amber-500"></textarea>
          </div>

          <div class="flex justify-end">
            <button 
              @click="saveCredential"
              class="px-4 py-1.5 rounded bg-amber-600 hover:bg-amber-500 text-white text-xs font-bold shadow transition-all">
              Save Encrypted
            </button>
          </div>
        </div>

        <!-- Credentials List Table -->
        <div class="space-y-2">
          <div 
            v-for="c in credentials" 
            :key="c.id"
            class="p-3.5 rounded-xl bg-[#161b22] border border-border/80 flex items-center justify-between">
            <div>
              <div class="flex items-center space-x-2">
                <span class="text-xs font-bold text-white">{{ c.name }}</span>
                <span class="px-1.5 py-0.2 rounded text-[10px] bg-amber-500/10 text-amber-400 border border-amber-500/20 font-mono">
                  {{ c.type }}
                </span>
              </div>
              <div class="flex items-center space-x-2 mt-1">
                <span class="text-[11px] font-mono text-gray-400">ID: {{ c.id }}</span>
                <button 
                  @click="copyId(c.id)"
                  class="text-[10px] text-blue-400 hover:underline">
                  Copy ID
                </button>
              </div>
            </div>

            <button 
              @click="deleteCred(c.id)"
              class="text-gray-400 hover:text-red-400 text-xs p-1 transition-colors">
              Delete
            </button>
          </div>

          <div v-if="credentials.length === 0" class="text-center py-8 text-gray-500 text-xs">
            No credentials stored. Add your first SSH key or API token above.
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { api } from '../api'

defineEmits(['close'])

const credentials = ref([])
const showAddForm = ref(false)
const newCred = ref({
  name: '',
  type: 'token',
  description: '',
  value: ''
})

const fetchCreds = async () => {
  try {
    const list = await api.getCredentials()
    if (list) credentials.value = list
  } catch (e) {
    console.error(e)
  }
}

onMounted(fetchCreds)

const saveCredential = async () => {
  if (!newCred.value.name || !newCred.value.value) {
    alert('Please provide name and secret value')
    return
  }
  try {
    await api.createCredential(newCred.value)
    newCred.value = { name: '', type: 'token', description: '', value: '' }
    showAddForm.value = false
    await fetchCreds()
  } catch (e) {
    alert('Failed to save credential: ' + e.message)
  }
}

const deleteCred = async (id) => {
  if (!confirm('Are you sure you want to delete this credential?')) return
  try {
    await api.deleteCredential(id)
    await fetchCreds()
  } catch (e) {
    alert('Failed to delete: ' + e.message)
  }
}

const copyId = (id) => {
  navigator.clipboard.writeText(id)
  alert('Copied credential ID to clipboard: ' + id)
}
</script>

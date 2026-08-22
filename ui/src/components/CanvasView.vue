<template>
  <div class="h-screen w-screen flex flex-col bg-[#0b0f17] overflow-hidden select-none">
    <!-- Top Canvas Toolbar -->
    <header class="h-14 px-5 border-b border-border bg-[#161b22]/95 backdrop-blur-md flex items-center justify-between z-30 shrink-0">
      <!-- Left: Back & Project Info -->
      <div class="flex items-center space-x-3">
        <button 
          @click="$emit('back')"
          class="px-2.5 py-1.5 rounded-lg bg-[#21262d] hover:bg-[#30363d] text-gray-300 text-xs font-semibold border border-border flex items-center space-x-1.5 transition-all">
          <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 19l-7-7m0 0l7-7m-7 7h18"/>
          </svg>
          <span>Home</span>
        </button>

        <div class="h-5 w-[1px] bg-border/80"></div>

        <div class="flex items-center space-x-2">
          <div class="cursor-pointer group flex items-center space-x-1.5" @click="showEditProjectModal = true">
            <h2 class="text-sm font-bold text-white tracking-tight group-hover:text-blue-400 transition-colors">{{ project.name }}</h2>
            <svg class="w-3.5 h-3.5 text-gray-400 group-hover:text-blue-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z"/>
            </svg>
          </div>
          <span class="px-1.5 py-0.2 rounded text-[10px] bg-blue-500/10 text-blue-400 border border-blue-500/20 font-mono">
            {{ project.status || 'ready' }}
          </span>
        </div>
      </div>

      <!-- Center: Add Tool Node Buttons (PRD §7.2: Exactly 4 tools in v1) -->
      <div class="flex items-center space-x-1.5 bg-[#0d1117]/80 p-1 rounded-lg border border-border/80">
        <span class="text-[11px] text-gray-400 font-semibold px-2 font-mono">Add Node:</span>
        <button 
          @click="addNode('github')"
          class="px-2 py-1 rounded bg-[#21262d] hover:bg-[#30363d] text-white text-xs font-medium border border-gray-700/60 flex items-center space-x-1 transition-all">
          <span class="w-2 h-2 rounded-full bg-gray-400"></span>
          <span>GitHub</span>
        </button>
        <button 
          @click="addNode('jenkins')"
          class="px-2 py-1 rounded bg-[#21262d] hover:bg-[#30363d] text-white text-xs font-medium border border-gray-700/60 flex items-center space-x-1 transition-all">
          <span class="w-2 h-2 rounded-full bg-red-400"></span>
          <span>Jenkins</span>
        </button>
        <button 
          @click="addNode('docker')"
          class="px-2 py-1 rounded bg-[#21262d] hover:bg-[#30363d] text-white text-xs font-medium border border-gray-700/60 flex items-center space-x-1 transition-all">
          <span class="w-2 h-2 rounded-full bg-blue-400"></span>
          <span>Docker</span>
        </button>
        <button 
          @click="addNode('terraform')"
          class="px-2 py-1 rounded bg-[#21262d] hover:bg-[#30363d] text-white text-xs font-medium border border-gray-700/60 flex items-center space-x-1 transition-all">
          <span class="w-2 h-2 rounded-full bg-purple-400"></span>
          <span>Terraform</span>
        </button>
      </div>

      <!-- Right: Action Buttons -->
      <div class="flex items-center space-x-2">
        <button 
          @click="triggerGenerate"
          class="px-3 py-1.5 rounded-lg bg-[#21262d] hover:bg-[#30363d] text-gray-200 text-xs font-semibold border border-border flex items-center space-x-1.5 transition-all">
          <svg class="w-3.5 h-3.5 text-blue-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"/>
          </svg>
          <span>Generate Code</span>
        </button>

        <button 
          @click="showRawEditor = true"
          class="px-3 py-1.5 rounded-lg bg-blue-600/20 hover:bg-blue-600/30 text-blue-400 text-xs font-semibold border border-blue-500/30 flex items-center space-x-1.5 transition-all">
          <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 20l4-16m4 4l4 4-4 4M6 16l-4-4 4-4"/>
          </svg>
          <span>Raw Files</span>
        </button>

        <button 
          @click="saveTemplate"
          class="px-3 py-1.5 rounded-lg bg-[#21262d] hover:bg-[#30363d] text-gray-200 text-xs font-semibold border border-border flex items-center space-x-1.5 transition-all">
          <span>Save Template</span>
        </button>

        <button 
          @click="publishProject"
          class="px-4 py-1.5 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-bold shadow-md shadow-emerald-600/20 flex items-center space-x-1.5 transition-all">
          <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M14.752 11.168l-3.197-2.132A1 1 0 0010 9.87v4.263a1 1 0 001.555.832l3.197-2.132a1 1 0 000-1.664z"/>
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 12a9 9 0 11-18 0 9 9 0 0118 0z"/>
          </svg>
          <span>Publish & Run</span>
        </button>
      </div>
    </header>

    <!-- Main Canvas Flow Area -->
    <div class="flex-1 relative">
      <VueFlow 
        v-model="elements"
        :default-viewport="{ zoom: 1 }"
        :min-zoom="0.2"
        :max-zoom="4"
        class="bg-[#0b0f17]"
        @connect="onConnect"
        @node-drag-stop="onNodeDragStop"
        @edge-click="onEdgeClick">
        
        <Background :gap="18" :size="1.5" color="#1e2633" />
        <Controls position="bottom-left" />
        <MiniMap position="bottom-right" node-color="#2f81f7" mask-color="rgba(13, 17, 23, 0.7)" />

        <!-- Custom Node Template Slot -->
        <template #node-custom="nodeProps">
          <CustomNode 
            :data="nodeProps.data" 
            :selected="selectedNode?.id === nodeProps.id"
            @select-node="openNodeDetail" />
        </template>
      </VueFlow>

      <!-- Node Detail Slide-out Drawer (Exact Image 1 layout) -->
      <NodeDetailDrawer 
        v-if="selectedNode"
        :node="selectedNode"
        @close="selectedNode = null"
        @save-node="saveNodeChanges"
        @delete-node="deleteNode"
        @open-raw-editor="openRawEditorForNode" />

      <!-- Directed Connection Type Picker Modal (PRD §7.4) -->
      <ConnectionModal 
        v-if="pendingConnection"
        :source-node="pendingConnection.sourceNode"
        :target-node="pendingConnection.targetNode"
        @cancel="pendingConnection = null"
        @confirm="confirmConnection" />

      <!-- Raw File Code Editor (PRD §7.5) -->
      <RawFileEditor 
        v-if="showRawEditor"
        :project="project"
        :initial-file="activeRawFile"
        @close="showRawEditor = false"
        @updated="onProjectUpdated" />

      <!-- Execution / Publish Run Modal (PRD §12) -->
      <ExecutionModal 
        v-if="activeExecutionJob"
        :job="activeExecutionJob"
        @close="activeExecutionJob = null" />

      <!-- Edit Project Modal -->
      <EditProjectModal 
        v-if="showEditProjectModal"
        :project="project"
        @close="showEditProjectModal = false"
        @save="handleProjectSave"
        @delete="handleProjectDelete" />
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { VueFlow, useVueFlow } from '@vue-flow/core'
import { Background } from '@vue-flow/background'
import { Controls } from '@vue-flow/controls'
import { MiniMap } from '@vue-flow/minimap'
import CustomNode from './CustomNode.vue'
import NodeDetailDrawer from './NodeDetailDrawer.vue'
import ConnectionModal from './ConnectionModal.vue'
import RawFileEditor from './RawFileEditor.vue'
import ExecutionModal from './ExecutionModal.vue'
import EditProjectModal from './EditProjectModal.vue'
import { api } from '../api'

const props = defineProps({
  project: {
    type: Object,
    required: true
  }
})

const emit = defineEmits(['back', 'update-project', 'delete-project'])

const elements = ref([])
const selectedNode = ref(null)
const pendingConnection = ref(null)
const showRawEditor = ref(false)
const showEditProjectModal = ref(false)
const activeRawFile = ref('Jenkinsfile')
const activeExecutionJob = ref(null)

// Synchronize VueFlow elements with project canonical model
const syncElementsFromProject = () => {
  const nodes = (props.project.nodes || []).map(n => ({
    id: n.id,
    type: 'custom',
    position: { x: n.position_x || 100, y: n.position_y || 100 },
    data: { ...n }
  }))

  const edges = (props.project.connections || []).map(c => ({
    id: c.id,
    source: c.source,
    target: c.target,
    label: c.label || c.connection_type,
    animated: true,
    data: { ...c }
  }))

  elements.value = [...nodes, ...edges]
}

onMounted(syncElementsFromProject)
watch(() => props.project, syncElementsFromProject, { deep: true })

const openNodeDetail = (nodeData) => {
  selectedNode.value = { ...nodeData }
}

const saveNodeChanges = async (updatedNode) => {
  const nodes = [...props.project.nodes]
  const idx = nodes.findIndex(n => n.id === updatedNode.id)
  if (idx !== -1) {
    nodes[idx] = updatedNode
  }
  try {
    const updated = await api.updateProject(props.project.id, {
      ...props.project,
      nodes
    })
    emit('update-project', updated)
    selectedNode.value = null
  } catch (e) {
    alert('Failed to save node: ' + e.message)
  }
}

const deleteNode = async (nodeId) => {
  const nodes = (props.project.nodes || []).filter(n => n.id !== nodeId)
  const connections = (props.project.connections || []).filter(c => c.source !== nodeId && c.target !== nodeId)
  try {
    const updated = await api.updateProject(props.project.id, {
      ...props.project,
      nodes,
      connections
    })
    emit('update-project', updated)
    selectedNode.value = null
  } catch (e) {
    alert('Failed to delete node: ' + e.message)
  }
}

const addNode = async (toolType) => {
  const count = (props.project.nodes || []).filter(n => n.type === toolType).length + 1
  const id = `node-${toolType}-${Date.now().toString().slice(-4)}`
  
  const labels = {
    github: `GitHub Repo ${count}`,
    jenkins: `Jenkins Pipeline ${count}`,
    docker: `Docker Service ${count}`,
    terraform: `Terraform AWS ${count}`
  }

  const defaultConfigs = {
    github: { repo_url: 'https://github.com/org/repo.git', branch: 'main' },
    jenkins: { jenkins_url: 'http://localhost:8081', job_name: 'pipeline-build' },
    docker: { image_name: 'app-service', tag: 'latest', ports: '3000:3000' },
    terraform: { provider: 'aws', region: 'us-east-1' }
  }

  const newNode = {
    id,
    type: toolType,
    label: labels[toolType] || toolType,
    position_x: 200 + (Math.random() * 200),
    position_y: 150 + (Math.random() * 150),
    status: 'ready',
    config: defaultConfigs[toolType] || {},
    variables: {}
  }

  const nodes = [...(props.project.nodes || []), newNode]
  try {
    const updated = await api.updateProject(props.project.id, { ...props.project, nodes })
    emit('update-project', updated)
  } catch (e) {
    alert('Failed to add node: ' + e.message)
  }
}

const onNodeDragStop = async (event) => {
  const node = event.node
  const nodes = props.project.nodes.map(n => {
    if (n.id === node.id) {
      return { ...n, position_x: node.position.x, position_y: node.position.y }
    }
    return n
  })
  try {
    const updated = await api.updateProject(props.project.id, { ...props.project, nodes })
    emit('update-project', updated)
  } catch (e) {
    console.error(e)
  }
}

// Handling connections wire drawing (PRD §7.4)
const onConnect = (params) => {
  const sourceNode = props.project.nodes.find(n => n.id === params.source)
  const targetNode = props.project.nodes.find(n => n.id === params.target)
  if (!sourceNode || !targetNode) return

  pendingConnection.value = {
    params,
    sourceNode,
    targetNode
  }
}

const confirmConnection = async ({ connectionType, label }) => {
  if (!pendingConnection.value) return
  const { source, target } = pendingConnection.value.params
  const connId = `conn-${source}-${target}`

  const newConn = {
    id: connId,
    source,
    target,
    connection_type: connectionType,
    label,
    user_owned: false
  }

  const conns = [...(props.project.connections || []).filter(c => c.id !== connId), newConn]
  try {
    const updated = await api.updateProject(props.project.id, { ...props.project, connections: conns })
    emit('update-project', updated)
    pendingConnection.value = null
  } catch (e) {
    alert('Failed to connect: ' + e.message)
  }
}

const onEdgeClick = (edge) => {
  if (confirm(`Remove connection "${edge.edge.label}"?`)) {
    const conns = props.project.connections.filter(c => c.id !== edge.edge.id)
    api.updateProject(props.project.id, { ...props.project, connections: conns })
      .then(updated => emit('update-project', updated))
  }
}

const triggerGenerate = async () => {
  try {
    const files = await api.generateCode(props.project.id)
    props.project.raw_files = files
    alert('Code generated successfully for Jenkinsfile, Docker Compose, and Terraform!')
    showRawEditor.value = true
  } catch (e) {
    alert('Generation error: ' + e.message)
  }
}

const openRawEditorForNode = (node) => {
  switch (node.type) {
    case 'jenkins': activeRawFile.value = 'Jenkinsfile'; break;
    case 'terraform': activeRawFile.value = 'main.tf'; break;
    case 'docker': activeRawFile.value = 'docker-compose.yml'; break;
    default: activeRawFile.value = 'Jenkinsfile'; break;
  }
  showRawEditor.value = true
}

const saveTemplate = async () => {
  const name = prompt('Enter Template Name:', `Template from ${props.project.name}`)
  if (!name) return
  try {
    await api.saveAsTemplate(props.project.id, name, 'Saved from active project canvas.')
    alert('Project saved as Template successfully!')
  } catch (e) {
    alert('Failed to save template: ' + e.message)
  }
}

const publishProject = async () => {
  try {
    const job = await api.publishProject(props.project.id)
    activeExecutionJob.value = job
    
    // Poll job status
    const poller = setInterval(async () => {
      const updated = await api.getJobStatus(job.id)
      activeExecutionJob.value = updated
      if (updated.status === 'success' || updated.status === 'failed') {
        clearInterval(poller)
      }
    }, 600)
  } catch (e) {
    alert('Failed to start publish run: ' + e.message)
  }
}

const handleProjectSave = async (updatedProject) => {
  try {
    const updated = await api.updateProject(updatedProject.id, updatedProject)
    emit('update-project', updated)
    showEditProjectModal.value = false
  } catch (e) {
    alert('Failed to update project: ' + e.message)
  }
}

const handleProjectDelete = (projectId) => {
  showEditProjectModal.value = false
  emit('delete-project', projectId)
}

const onProjectUpdated = (updatedProj) => {
  emit('update-project', updatedProj)
}
</script>

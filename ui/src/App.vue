<template>
  <div class="h-screen w-screen flex flex-col bg-[#0b0f17] text-[#e6edf3] overflow-hidden select-none font-sans">
    <!-- Master Header (Shown on Home View) -->
    <Header 
      v-if="currentView === 'home'"
      @go-home="currentView = 'home'"
      @open-vault="showVaultModal = true"
      @open-templates="showTemplatesModal = true"
      @open-appstore="showAppStoreModal = true" />

    <!-- View: Home Screen (Exact Image 2 layout) -->
    <main v-if="currentView === 'home'" class="flex-1 p-6 overflow-y-auto flex gap-6 max-w-[1600px] w-full mx-auto">
      <!-- Left Column: System Monitoring Widgets (CPU/RAM, Storage, Network) -->
      <SystemWidgets />

      <!-- Main Column: Projects Row (Top) + Apps Row (Bottom) -->
      <div class="flex-1 flex flex-col glass-panel rounded-2xl p-6 border border-border overflow-y-auto">
        <ProjectsRow 
          :projects="projects"
          @select-project="selectProject"
          @new-project="showNewProjectModal = true"
          @edit-project="openEditProject"
          @delete-project="deleteProject" />

        <AppsRow 
          :installed-apps="installedApps"
          @open-appstore="showAppStoreModal = true"
          @open-vault="showVaultModal = true" />
      </div>
    </main>

    <!-- View: Project Canvas Studio (Vue Flow) -->
    <CanvasView 
      v-else-if="currentView === 'canvas' && activeProject"
      :project="activeProject"
      @back="returnToHome"
      @update-project="handleProjectUpdate"
      @delete-project="deleteProjectFromCanvas" />

    <!-- Modals -->
    <AppStoreModal 
      v-if="showAppStoreModal"
      @close="showAppStoreModal = false" />

    <EnvironmentsModal 
      v-if="showVaultModal"
      @close="showVaultModal = false" />

    <NewProjectModal 
      v-if="showNewProjectModal"
      @close="showNewProjectModal = false"
      @created="onProjectCreated" />

    <EditProjectModal 
      v-if="editingProject"
      :project="editingProject"
      @close="editingProject = null"
      @save="saveEditedProject"
      @delete="deleteProject" />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import Header from './components/Header.vue'
import SystemWidgets from './components/SystemWidgets.vue'
import ProjectsRow from './components/ProjectsRow.vue'
import AppsRow from './components/AppsRow.vue'
import CanvasView from './components/CanvasView.vue'
import AppStoreModal from './components/AppStoreModal.vue'
import EnvironmentsModal from './components/EnvironmentsModal.vue'
import NewProjectModal from './components/NewProjectModal.vue'
import EditProjectModal from './components/EditProjectModal.vue'
import { api } from './api'

const currentView = ref('home') // 'home' or 'canvas'
const projects = ref([])
const installedApps = ref([])
const activeProject = ref(null)
const editingProject = ref(null)

const showAppStoreModal = ref(false)
const showVaultModal = ref(false)
const showTemplatesModal = ref(false)
const showNewProjectModal = ref(false)

const loadData = async () => {
  try {
    const projList = await api.getProjects()
    if (projList) projects.value = projList

    const appList = await api.getApps()
    if (appList) installedApps.value = appList.filter(a => a.installed)
  } catch (e) {
    console.error('Failed to load initial data', e)
  }
}

onMounted(loadData)

const selectProject = async (id) => {
  try {
    const p = await api.getProject(id)
    activeProject.value = p
    currentView.value = 'canvas'
  } catch (e) {
    alert('Failed to load project: ' + e.message)
  }
}

const openEditProject = (project) => {
  editingProject.value = { ...project }
}

const saveEditedProject = async (updatedProject) => {
  try {
    const updated = await api.updateProject(updatedProject.id, updatedProject)
    const idx = projects.value.findIndex(p => p.id === updated.id)
    if (idx !== -1) projects.value[idx] = updated
    editingProject.value = null
    alert('Project updated successfully.')
  } catch (e) {
    alert('Failed to update project: ' + e.message)
  }
}

const deleteProject = async (id) => {
  try {
    await api.deleteProject(id)
    projects.value = projects.value.filter(p => p.id !== id)
    if (editingProject.value && editingProject.value.id === id) {
      editingProject.value = null
    }
    alert('Project deleted successfully.')
  } catch (e) {
    alert('Failed to delete project: ' + e.message)
  }
}

const deleteProjectFromCanvas = async (id) => {
  try {
    await api.deleteProject(id)
    activeProject.value = null
    currentView.value = 'home'
    await loadData()
    alert('Project deleted successfully.')
  } catch (e) {
    alert('Failed to delete project: ' + e.message)
  }
}

const returnToHome = async () => {
  activeProject.value = null
  currentView.value = 'home'
  await loadData()
}

const onProjectCreated = (newProj) => {
  showNewProjectModal.value = false
  projects.value.unshift(newProj)
  selectProject(newProj.id)
}

const handleProjectUpdate = (updatedProj) => {
  activeProject.value = updatedProj
  const idx = projects.value.findIndex(p => p.id === updatedProj.id)
  if (idx !== -1) projects.value[idx] = updatedProj
}
</script>

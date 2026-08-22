<template>
  <section class="flex-1">
    <div class="flex items-center justify-between mb-4">
      <div class="flex items-center space-x-2">
        <svg class="w-5 h-5 text-blue-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10"/>
        </svg>
        <h2 class="text-lg font-bold text-white tracking-tight">Projects</h2>
      </div>
      <span class="text-xs text-gray-400 font-mono">{{ projects.length }} Active Project{{ projects.length === 1 ? '' : 's' }}</span>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
      <!-- Existing Project Cards -->
      <div 
        v-for="project in projects" 
        :key="project.id"
        class="glass-card rounded-xl p-4 cursor-pointer relative group border border-border flex flex-col justify-between min-h-[150px]">
        
        <!-- Card Body Click to open Canvas -->
        <div @click="$emit('select-project', project.id)">
          <div class="flex items-start justify-between mb-2">
            <div class="text-sm font-bold text-white group-hover:text-blue-400 transition-colors line-clamp-1 pr-2">
              {{ project.name }}
            </div>
            <span class="inline-flex items-center px-2 py-0.5 rounded text-[10px] font-medium font-mono shrink-0"
              :class="project.status === 'running' ? 'bg-emerald-500/10 text-emerald-400 border border-emerald-500/20' : 'bg-blue-500/10 text-blue-400 border border-blue-500/20'">
              {{ project.status || 'ready' }}
            </span>
          </div>

          <p class="text-xs text-gray-400 line-clamp-2 mb-3">
            {{ project.description || 'DevOps orchestration pipeline and infrastructure definition.' }}
          </p>
        </div>

        <div>
          <!-- Node Tool Badges & Card Hover Actions -->
          <div class="flex items-center justify-between pt-2 border-t border-border/40">
            <div class="flex items-center gap-1.5 flex-wrap">
              <span v-for="node in (project.nodes || []).slice(0, 3)" :key="node.id" 
                class="px-1.5 py-0.5 rounded text-[10px] bg-[#0d1117] border border-border/80 text-gray-300 font-mono flex items-center gap-1">
                <span class="w-1.5 h-1.5 rounded-full" 
                  :class="{
                    'bg-gray-400': node.type === 'github',
                    'bg-red-400': node.type === 'jenkins',
                    'bg-blue-400': node.type === 'docker',
                    'bg-purple-400': node.type === 'terraform'
                  }"></span>
                {{ node.type }}
              </span>
            </div>

            <!-- Edit & Delete Project Actions -->
            <div class="flex items-center space-x-1 opacity-80 group-hover:opacity-100 transition-opacity">
              <button 
                @click.stop="$emit('edit-project', project)"
                title="Edit Project Details"
                class="p-1 rounded hover:bg-[#30363d] text-gray-400 hover:text-blue-400 transition-colors">
                <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z"/>
                </svg>
              </button>

              <button 
                @click.stop="confirmDelete(project)"
                title="Delete Project"
                class="p-1 rounded hover:bg-[#30363d] text-gray-400 hover:text-red-400 transition-colors">
                <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"/>
                </svg>
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- "+ New Proj" Card (Reference: user sketch Image 2) -->
      <div 
        @click="$emit('new-project')"
        class="glass-card rounded-xl p-4 cursor-pointer border-2 border-dashed border-border/80 hover:border-blue-500/60 flex flex-col items-center justify-center text-center min-h-[150px] group transition-all">
        <div class="w-10 h-10 rounded-full bg-blue-500/10 group-hover:bg-blue-500/20 text-blue-400 flex items-center justify-center mb-2 transition-colors">
          <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M12 4v16m8-8H4"/>
          </svg>
        </div>
        <span class="text-sm font-bold text-gray-200 group-hover:text-white">New Project</span>
        <span class="text-[11px] text-gray-400 mt-0.5">From scratch or template</span>
      </div>
    </div>
  </section>
</template>

<script setup>
defineProps({
  projects: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['select-project', 'new-project', 'edit-project', 'delete-project'])

const confirmDelete = (project) => {
  if (confirm(`Are you sure you want to delete project "${project.name}" and all its generated files?`)) {
    emit('delete-project', project.id)
  }
}
</script>

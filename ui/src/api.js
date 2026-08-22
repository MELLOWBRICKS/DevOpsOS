import axios from 'axios'

const API_BASE = '/v1/devopsos'

const client = axios.create({
  baseURL: API_BASE,
  timeout: 15000,
  headers: {
    'Content-Type': 'application/json',
  },
})

export const api = {
  // System Monitoring
  getSystemStats() {
    return client.get('/sys/stats').then(res => res.data.data)
  },

  // Projects
  getProjects() {
    return client.get('/projects').then(res => res.data.data)
  },
  getProject(id) {
    return client.get(`/projects/${id}`).then(res => res.data.data)
  },
  createProject(data) {
    return client.post('/projects', data).then(res => res.data.data)
  },
  updateProject(id, data) {
    return client.put(`/projects/${id}`, data).then(res => res.data.data)
  },
  deleteProject(id) {
    return client.delete(`/projects/${id}`).then(res => res.data)
  },
  generateCode(id) {
    return client.post(`/projects/${id}/generate`).then(res => res.data.data)
  },
  updateRawFile(projectId, filename, content) {
    return client.put(`/projects/${projectId}/files/${encodeURIComponent(filename)}`, { content }).then(res => res.data.data)
  },
  resetRawFile(projectId, filename) {
    return client.post(`/projects/${projectId}/files/${encodeURIComponent(filename)}/reset`).then(res => res.data.data)
  },
  saveAsTemplate(projectId, name, description) {
    return client.post(`/projects/${projectId}/save-template`, { name, description }).then(res => res.data.data)
  },
  publishProject(id) {
    return client.post(`/projects/${id}/publish`).then(res => res.data.data)
  },
  getJobStatus(jobId) {
    return client.get(`/jobs/${jobId}`).then(res => res.data.data)
  },

  // Templates
  getTemplates() {
    return client.get('/templates').then(res => res.data.data)
  },
  getTemplate(id) {
    return client.get(`/templates/${id}`).then(res => res.data.data)
  },
  deleteTemplate(id) {
    return client.delete(`/templates/${id}`).then(res => res.data)
  },

  // Environments / Credentials
  getCredentials() {
    return client.get('/credentials').then(res => res.data.data)
  },
  createCredential(data) {
    return client.post('/credentials', data).then(res => res.data.data)
  },
  updateCredential(id, data) {
    return client.put(`/credentials/${id}`, data).then(res => res.data.data)
  },
  deleteCredential(id) {
    return client.delete(`/credentials/${id}`).then(res => res.data)
  },

  // App Store
  getApps() {
    return client.get('/apps').then(res => res.data.data)
  },
  getApp(id) {
    return client.get(`/apps/${id}`).then(res => res.data.data)
  },
  getAppDashboard(id) {
    return client.get(`/apps/${id}/dashboard`).then(res => res.data.data)
  },
  startBatchInstall(appIds, installType = 'native') {
    return client.post('/apps/batch-install', { app_ids: appIds, install_type: installType }).then(res => res.data.data)
  },
  getBatchInstallStatus(jobId) {
    return client.get(`/apps/batch-install/${jobId}`).then(res => res.data.data)
  },
  uninstallApp(id) {
    return client.post(`/apps/${id}/uninstall`).then(res => res.data)
  },
}

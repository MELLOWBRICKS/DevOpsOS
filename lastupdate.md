# DevOpsOS — Project Updates & Changelog (`lastupdate.md`)

This file tracks all modifications, implementations, additions, and updates made across the DevOpsOS codebase and workspace.

---

## 📌 Project Overview & PRD Understanding

**Project Name:** DevOpsOS  
**Source Document:** [`DevOpsOS_PRD_v1.md`](file:///home/mells/DEVOPSOS/DevOpsOS_PRD_v1.md)  
**Core Concept:** A self-hosted, Linux-first visual DevOps operating environment for configuring, connecting, generating, and running real DevOps tooling (GitHub, Docker, Jenkins, Terraform in v1) deterministically without AI/LLM dependencies in core generation.

### Key Architectural & Functional Pillars (PRD v1 Summary)
1. **Foundation:** Forked/derived from `IceWhaleTech/CasaOS` (Apache-2.0). Reuses authentication, dashboard shell/layout, system monitoring widgets (CPU/RAM/Storage/Network), Docker Compose app store conventions, and Go microservice + SQLite (GORM) architecture.
2. **App Store:** Supports both Docker Compose installs and native apt/script installs with idempotent scripts (`install.sh`/`uninstall.sh`), manifest tracking, version pinning, and batch install queues.
3. **Projects & Canvas (Vue Flow):** Visual node canvas for 4 v1 tools: **GitHub, Docker, Jenkins, Terraform**.
4. **Connections & Generation:** Directed connection types (GitHub → Jenkins, Jenkins → Docker, Jenkins → Terraform) generating concrete Jenkinsfiles, `docker-compose.yml`, and `.tf` files.
5. **Raw Editing:** One-way user ownership model (manual edits mark files/stages as user-owned, preventing overwrite until explicit "Reset to managed").
6. **Environments / Vault:** Local encrypted credential store (SSH keys, username/password, tokens) resolved only at execution time.
7. **Templates:** Minimal save/clone project templates.
8. **Local Execution:** Direct local execution (`docker compose up`, `terraform apply`, Jenkins trigger) under `/var/lib/devopsos/`.

---

## 🕒 Activity Log & History of Changes

### [2026-08-22] — Project Inception & Foundation Setup
- **Action:** Analyzed and ingested `DevOpsOS_PRD_v1.md` requirements, user sketches, scope boundaries, architectural constraints, and v1 acceptance criteria.
- **Action:** Initialized `lastupdate.md` to track all ongoing changes, file creations, refactorings, and feature implementations.
- **Action:** Cloned `IceWhaleTech/CasaOS` repository as base foundation, stripped all `.git` history, and preserved Apache-2.0 `LICENSE`.
- **Action:** Configured Go 1.23.6 and Node.js runtime environments for local development and build execution.

### [2026-08-22] — Core Backend Architecture & Microservices Implementation
- **Action:** Implemented `service/devopsos/model.go` with Canonical Project Model, node structures (GitHub, Docker, Jenkins, Terraform), directed connection types, raw file ownership metadata, credentials, and app store manifests.
- **Action:** Implemented `service/devopsos/storage.go` realizing PRD §13 storage architecture (`/var/lib/devopsos/` structure with `database/platform.db`, `projects/`, `templates/`, `environments/`, `apps/`, `installed/`).
- **Action:** Implemented `service/devopsos/vault.go` providing AES-256-GCM local encrypted credential storage with isolated `0600` key file permissions (PRD §8).
- **Action:** Implemented `service/devopsos/generators.go` with deterministic generators for `Jenkinsfile`, Terraform (`main.tf`, `variables.tf`), and Docker Compose (`docker-compose.yml`) (PRD §7).
- **Action:** Implemented `service/devopsos/projects.go` managing project lifecycles, canvas synchronization, one-way user-owned raw file tracking, and "Reset to managed" mechanics (PRD §7.5).
- **Action:** Implemented `service/devopsos/templates.go` for saving and instantiating project templates (PRD §10).
- **Action:** Implemented `service/devopsos/appstore.go` with dual install paths (Docker Compose & native scripts), idempotent `.manifest` file tracking, batch install queue engine, and dynamic dashboard URL resolution (PRD §6).
- **Action:** Implemented `service/devopsos/runner.go` executing local publish operations (`docker compose up`, `terraform apply`, Jenkins webhook triggers) with live streaming logs (PRD §12).
- **Action:** Implemented `route/v1/devopsos/routes.go` registering all REST endpoints and live system monitoring telemetry (CPU, RAM, Disk, Network).
- **Action:** Built `cmd/devopsos/main.go` and verified successful compilation and live execution.

### [2026-08-22] — Frontend Implementation (Vue 3 + Vue Flow) & User Wireframe Realization
- **Action:** Implemented `ui/src/components/Header.vue` with system clock (referencing sketch Image 2), navigation, and modal triggers.
- **Action:** Implemented `ui/src/components/SystemWidgets.vue` featuring live circular CPU & RAM gauges, storage bar, and network RX/TX chart matching CasaOS widgets and sketch Image 2.
- **Action:** Implemented `ui/src/components/ProjectsRow.vue` with active project cards and "+ New Proj" action card.
- **Action:** Implemented `ui/src/components/AppsRow.vue` with installed tools grid and "+" trigger button.
- **Action:** Implemented `ui/src/components/AppStoreModal.vue` with category filters, Docker/Native options, and live batch install queue execution drawer (PRD §6.3).
- **Action:** Implemented `ui/src/components/EnvironmentsModal.vue` with AES-256-GCM credential vault management (PRD §8).
- **Action:** Implemented `ui/src/components/CanvasView.vue` and `ui/src/components/CustomNode.vue` with interactive Vue Flow graph editor for the 4 core tools: GitHub, Jenkins, Docker, Terraform (PRD §7.1, §7.2, sketch Image 0).
- **Action:** Implemented `ui/src/components/NodeDetailDrawer.vue` realizing sketch Image 1: Logo, bold app name, version, status (`running`, `stopped`, `error`, `unconfigured`), dashboard button, raw config button, and inline variables editor (CasaOS/ZimaOS style).
- **Action:** Implemented `ui/src/components/ConnectionModal.vue` with scoped directed connection picker for GitHub→Jenkins, Jenkins→Docker, and Jenkins→Terraform (PRD §7.4).
- **Action:** Implemented `ui/src/components/RawFileEditor.vue` supporting one-way raw file editing with "User-Owned" tracking and destructive "Reset to Managed" capability (PRD §7.5).
- **Action:** Implemented `ui/src/components/ExecutionModal.vue` with per-stage progress indicators and real-time execution terminal logs (PRD §12).
- **Action:** Built frontend bundle to `ui/dist` and verified end-to-end local hosting on `http://localhost:8080`.
- **Action:** Started persistent background daemon `devopsos-server` serving both API and frontend SPA on `http://localhost:8080`.

### [2026-08-22] — UX Enhancements, Dynamic Dashboard Ports & Full Project/Node CRUD
- **Action:** Updated `ui/src/components/SystemWidgets.vue` to display the device's total RAM capacity (`RAM (X GB Total)` and `used / total GB`) alongside the load percentage.
- **Action:** Removed hardcoded dashboard ports across `appstore.go`, `NodeDetailDrawer.vue`, and `AppsRow.vue`. Added editable "Dashboard URL / Port" inputs allowing users to point each tool to its exact running address and port.
- **Action:** Implemented `ui/src/components/EditProjectModal.vue` and updated `ProjectsRow.vue` with project edit (rename/description) and project deletion actions.
- **Action:** Implemented node deletion capability in `NodeDetailDrawer.vue` and `CanvasView.vue` (removing the selected node and its connected wires from the canvas model).
- **Action:** Upgraded `service/devopsos/runner.go` to execute authentic local shell, Docker (`docker compose up`), Terraform (`terraform init/apply/plan/destroy`), and Jenkins trigger commands on the host, capturing real system stdout/stderr and exit codes (PRD §12).
- **Action:** Deployed DevOpsOS server as persistent systemd user service (`devopsos.service`) on `http://localhost:8080`.
- **Action:** Prepared and sanitized `.gitignore` for clean repository deployment.
- **Action:** Initialized Git repository, committed clean v1.0.0 release, and pushed to remote `git@github.com:MELLOWBRICKS/DevOpsOS.git` (main branch).
- **Action:** Replaced original CasaOS README with comprehensive DevOpsOS project documentation in `README.md`.
- **Status:** All updates verified, running on `http://localhost:8080`, and pushed to GitHub.

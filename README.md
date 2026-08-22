# DevOpsOS — Visual Linux-First DevOps Operating System

<p align="center">
  <strong>Structured DevOps configuration, deterministic generation, and local execution environment.</strong>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Status-Ready%20for%20Use-success?style=flat-square" alt="Status" />
  <img src="https://img.shields.io/badge/Architecture-Go%20%2B%20Vue%203%20%2B%20Vue%20Flow-blue?style=flat-square" alt="Stack" />
  <img src="https://img.shields.io/badge/License-Apache%202.0-blue.svg?style=flat-square" alt="License" />
</p>

---

## 📌 Product Vision

**DevOpsOS** is a self-hosted, Linux-first DevOps operating environment. It provides DevOps engineers and software engineering teams with a structured, visual way to configure, wire together, generate, and run authentic DevOps tooling — without hiding the underlying technologies or trapping engineers behind rigid wizards.

- **Positioning:** Visual DevOps operating system and structured configuration layer.
- **Deterministic:** Pure schema, parser, validator, dependency graph, and code generation pipelines (no LLM/AI dependencies in core generation).
- **Tooling Integrity:** Docker remains Docker, Terraform remains Terraform, Jenkins remains Jenkins, and GitHub remains GitHub. DevOpsOS is the visual operating layer that makes them easier to compose, wire, and execute.

---

## 🚀 Key Features in v1

### 1. Visual Projects Canvas (Vue Flow)
- Interactive node canvas for 4 core tools: **GitHub**, **Jenkins**, **Docker**, and **Terraform**.
- **Directed Connection Semantics (PRD §7.4):**
  - **GitHub → Jenkins:** *Trigger on push*, *Trigger on pull request*, *Trigger on tag*, *Manual trigger only*.
  - **Jenkins → Docker:** *Build image*, *Build & push image*, *Run container*, *Stop container*.
  - **Jenkins → Terraform:** *Plan*, *Apply*, *Apply with manual approval*, *Destroy*.
- **Node Detail Drawer:** App logo, status, user-configurable Dashboard URL/Port, raw config editor, and CasaOS/ZimaOS-style inline variables manager.
- Full node and project editing, renaming, and deletion capabilities.

### 2. Deterministic Code Generators & One-Way Raw Editing
- Generates real, production-ready code on disk:
  - Declarative `Jenkinsfile` with custom triggers and stage overrides.
  - Multi-service `docker-compose.yml` / `Dockerfile`.
  - Concrete Terraform modules (`main.tf`, `variables.tf`) with cloud provider configuration.
- **One-Way Raw Editing (PRD §7.5):** Hand-editing a generated file marks it **User-Owned**, preventing automatic overwrite from visual form changes, with a destructive **"Reset to Managed"** option.

### 3. Real Local Execution Runner (PRD §12)
- One-click **"Publish & Run"** executes real system commands directly on the host machine:
  - `docker compose -f ... up -d`
  - `terraform init && terraform apply -auto-approve`
  - Jenkins HTTP webhook triggers
- Streams live terminal output, exit codes, and stage statuses in real-time.

### 4. Dual-Path App Store & Batch Queue (PRD §6)
- **Docker Compose Path:** Single-container and multi-container app installations.
- **Native Script Path:** Idempotent `install.sh` / `uninstall.sh` with manifest logging (`~/.devopsos/installed/<tool>.manifest`) and clean rollback.
- **Batch Install Queue (PRD §6.3):** Combines `apt-simple` tools into single package transactions, executes `script` tools sequentially, and displays per-item status in real time.

### 5. Environments & Credential Vault (PRD §8)
- Local **AES-256-GCM encrypted credential vault** with isolated master key permissions (`0600`).
- Supports SSH Private Keys, API Tokens/Secrets, and Username/Password pairs.
- Credentials are referenced safely by ID across nodes and resolved only at execution time.

### 6. System Monitoring Widgets
- Real-time telemetry widgets in the left column:
  - **CPU Load %** circular gauge
  - **RAM Total & Used GB** circular gauge
  - **Storage (Root FS)** visual usage bar
  - **Network Traffic** (Live RX/TX speeds)

---

## 🛠️ Storage Architecture (PRD §13)

```
/var/lib/devopsos/ (or ~/.devopsos/)
├── database/
│   └── platform.db          # SQLite metadata (Projects, Templates, Credentials)
├── projects/
│   └── <project-id>/
│       ├── project.yaml     # Canonical project model
│       ├── generated/       # Generator output (Jenkinsfile, main.tf, compose)
│       └── custom/          # User-owned hand-edited files
├── templates/               # Project templates
├── environments/            # Encrypted credentials & vault.key (0600)
├── apps/                    # App Store manifests and scripts
├── installed/               # Native install manifests (<tool>.manifest)
└── logs/                    # System and runner execution logs
```

---

## ⚡ Quick Start

### Prerequisites
- Linux OS (Ubuntu, Debian, CachyOS/Arch, RHEL, Fedora)
- Go `>= 1.21`
- Node.js `>= 18` and `npm`

### Installation & Launch

1. **Clone the repository:**
   ```bash
   git clone git@github.com:MELLOWBRICKS/DevOpsOS.git
   cd DevOpsOS
   ```

2. **Build and start DevOpsOS:**
   ```bash
   chmod +x start.sh
   ./start.sh
   ```

3. **Open the web dashboard:**
   Navigate to [http://localhost:8080](http://localhost:8080) in your browser.

---

## 🏗️ Development

### Frontend (Vue 3 + Vite + Vue Flow)
```bash
cd ui
npm install
npm run dev      # Start Vite dev server on http://localhost:3000
npm run build    # Build production bundle to ui/dist
```

### Backend (Go + Echo + SQLite GORM)
```bash
go build -o devopsos-server ./cmd/devopsos
./devopsos-server -port 8080 -ui-dir ./ui/dist
```

---

## 📄 License & Acknowledgements

- **License:** Apache License 2.0 (see [LICENSE](LICENSE)).
- **Derivative Foundation:** Derived from [`IceWhaleTech/CasaOS`](https://github.com/IceWhaleTech/CasaOS) under Apache-2.0, reusing authentication, monitoring widget architecture, and backend microservice patterns.

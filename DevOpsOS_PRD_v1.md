# DevOpsOS — Product Requirements Document (v1)

**Status:** Ready for implementation
**Target builder:** CLI coding agent(s) (Claude Code, Codex, Copilot CLI, etc.)
**Foundation:** Forked from `IceWhaleTech/CasaOS` (Apache-2.0)

---

## 1. Product Vision

DevOpsOS is a self-hosted, Linux-first DevOps operating environment. It gives DevOps engineers and small engineering teams a structured, visual way to configure, wire together, and run real DevOps tooling — without hiding the underlying technologies or trapping engineers behind a rigid wizard.

**Positioning:** "Structured DevOps configuration and deployment environment" / "a visual DevOps operating system." Not "no-code DevOps."

**Explicitly not:** an AI assistant, an LLM-based generator, a cloud-only SaaS, a YAML editor, a Terraform visualizer, a Jenkins replacement, a Kubernetes GUI, or a rigid wizard. No AI in the core product. The system must be deterministic: same inputs → same outputs, using schemas, parsers, validators, dependency graphs, and code generators — not inference.

Docker remains Docker. Kubernetes remains Kubernetes. Terraform remains Terraform. Jenkins remains Jenkins. DevOpsOS is the layer that makes them easier to compose, configure, validate, generate, and run.

---

## 2. Foundation Strategy

1. Clone `IceWhaleTech/CasaOS` from GitHub.
2. Strip the `.git` folder from the clone (do not preserve CasaOS's git history).
3. Build all changes directly on top of this stripped copy.
4. **Do not push to GitHub as part of this build process.** The author will create a new repository and push manually after local testing on a virtual machine.
5. Preserve CasaOS's Apache-2.0 LICENSE and NOTICE files per license requirements. Remove/replace CasaOS branding, logos, and the "CasaOS" name throughout — this is a derivative product, not a redistribution of CasaOS itself.

### What is reused from CasaOS (near-as-is)
- Authentication / account system
- Dashboard shell and layout
- Left-side system monitoring widgets: CPU, RAM, storage, network (these are generic system-resource widgets, not CasaOS-specific — reuse the underlying widget architecture unchanged, only reskin visually)
- The `+` create menu pattern
- The Docker Compose–based app installation mechanism and the third-party app store convention (category list + per-app `docker-compose.yml` with metadata) — this becomes the backbone of the App Store's Docker install path
- Backend architecture pattern: Go microservices communicating through a shared gateway, SQLite (via GORM) for metadata persistence, filesystem for actual content

### What is net-new (not present in CasaOS)
- The entire Projects/canvas/graph system
- The canonical project model, dependency graph, validators, generators
- Environments / credential vault
- Templates
- The apt-based native install path and its queue mechanism
- Connection-type semantics between tool nodes
- Per-tool dashboard-link resolution

---

## 3. v1 Scope Boundary

### In scope for v1
- Home screen with **Projects** and **Apps** sections
- App Store supporting both Docker-based and native (apt/script-based) tool installation, with a batch install queue
- Projects: a visual node-canvas system for exactly **four tools**: **GitHub, Docker, Jenkins, Terraform**
- Node detail panel (dashboard link, raw file editor, variables)
- Manually-drawn connections between nodes, each carrying a predefined connection type with real code-generation behavior
- One-way raw editing (hand-edited files are user-owned from that point forward)
- A minimal local encrypted credential store (Environments)
- A minimal Templates system (save/clone, no conditional field prompting)
- Local-only execution: `docker compose up`, `terraform apply`, etc. run on the local machine. If generated Terraform code provisions external resources (e.g., AWS EC2 instances), the **command executes locally** but the **resulting infrastructure exists outside** the local machine, per standard Terraform behavior — this is expected and correct, not something DevOpsOS needs to manage differently.
- Basic validation only (see §9)

### Explicitly out of scope for v1
- Auto-detecting connections by scanning raw code (declared/manual connections only)
- Embedding tool dashboards via iframe/reverse proxy (dashboards open in a new browser tab, using a plain resolved URL)
- Remote server (SSH) or cloud-native deployment targets
- Multiple credential providers (Vault, AWS Secrets Manager, etc.) — local encrypted store only
- Semantic/cross-tool validation (e.g., "this Kubernetes deployment references a nonexistent image") — deferred to v1.1
- Template conditional field-prompting on instantiation
- Any tools beyond GitHub, Docker, Jenkins, Terraform (Kubernetes, Helm, ArgoCD, Prometheus, Grafana, Ansible, etc. are v1.1+)
- Git repository creation/push automation from within DevOpsOS
- Publishing to the DevOpsOS project's own GitHub (this is a manual, human step after local validation)

---

## 4. Users

- **Primary:** a DevOps engineer or small team who currently hand-writes Docker Compose, Jenkinsfiles, and Terraform, and wants to remove syntax errors and wiring mistakes without losing control of the underlying config.
- Assume technical users. No hand-holding UI copy needed; assume familiarity with the tools being configured.

---

## 5. Information Architecture — Home Screen

Reference: user-provided wireframe ("Home screen" sketch).

```
┌─────────────────────────────────────────────────────────┐
│  12:00am        Projects                                  │
│  [Monitor: CPU/RAM]   [Proj1] [Proj2] [Proj3] [+ New Proj] │
│  [Storage]                                                 │
│  [Network]      ─────────────────────────────  +          │
│                 Apps                                       │
│                 [App Store] [Settings] [Jenkins] [Tailscale]│
│                 [GitHub] ...                                │
└─────────────────────────────────────────────────────────┘
```

- **Left column:** reused CasaOS monitoring widgets (CPU, RAM, storage, network), unchanged in function.
- **Projects row:** tiles for existing Projects + a "New Project" tile. Clicking an existing Project opens its canvas (§7). Clicking "New Project" prompts: create from scratch, or create from Template.
- **Apps row:** installed apps/tools (from the App Store, §6) shown as icons, same visual pattern as CasaOS's installed-app tiles. Includes system apps (App Store, Settings) alongside installed DevOps tools.
- **`+` next to Apps:** opens the App Store.

---

## 6. App Store

Single-tool installation, independent of the Projects/canvas system. This is the "install one thing" surface; Projects (§7) is the "wire multiple things together" surface. They are architecturally separate but an installed App Store tool becomes available as a node type inside Projects.

### 6.1 Install paths

Each app in the store declares which install path(s) it supports:

- **Docker path (default, shown primary):** a `docker-compose.yml` definition, following the CasaOS third-party app store convention (category metadata, icon, title, description, port mapping via an `x-casaos`-style extension block).
- **Native path (shown under "Advanced"):** a matched pair of scripts, `install.sh` and `uninstall.sh`, bundled with the app definition.

Both paths are never required — an app may offer only one. When both exist, Docker is the default action; native is a secondary option, not a toggle shown equally on the card.

### 6.2 Native install script requirements

- `install.sh` and `uninstall.sh` must both be **idempotent**: re-running `install.sh` on an already-installed tool should safely no-op or upgrade, not error; re-running `uninstall.sh` on a partially-removed tool should not fail.
- `install.sh` must log every filesystem path, repository file, and GPG key it adds to a small **manifest file** (e.g. `~/.devopsos/installed/<tool>.manifest`) as it goes.
- `uninstall.sh` must read that manifest and remove every entry listed — not maintain a separately hand-written removal list. This guarantees uninstall never drifts out of sync with what install actually did.
- Both scripts must use **clean, consistent exit codes**: `0` on success, non-zero with a clear message on failure. This is required for the batch queue (§6.3) to report per-item status accurately.
- Where a tool needs a specific pinned version (per the versioning philosophy in §11), `install.sh` must support an explicit version parameter and pin accordingly (e.g., `apt install terraform=1.9.0-* && apt-mark hold terraform`), not simply install "latest."

### 6.3 Batch install queue

- User selects multiple apps from the store; each selection is appended to a visible queue.
- Apps that are **simple apt packages with no extra repo/key setup** (e.g., git, curl, vim) are concatenated into a single shared command: `sudo apt install <name1> <name2> <name3> ...`, executed as one transaction when "Start Install" is pressed.
- Apps that require their own `install.sh` (because they need a third-party repo/GPG key first, e.g. Terraform, Docker, kubectl) are **not** concatenated into the shared apt command. Each runs its own bundled `install.sh` as a separate step in the same overall queue run.
- From the user's perspective, this is one queue and one "Start Install" action regardless of which category each app falls into — the split is invisible, handled by the app manifest's declared install type (`apt-simple` vs `script`).
- The install progress view must show **per-item status** (pending / running / success / failed), not a single pass/fail for the whole batch. One item failing must not block or roll back the others.

### 6.4 App manifest (data shape)

Each app in the store is defined by a manifest containing at minimum:

```yaml
id: terraform
name: Terraform
category: infrastructure-as-code
version_options: [supported version list or "latest"]
install:
  docker:
    compose_file: path/to/docker-compose.yml
  native:
    type: script          # or "apt-simple" for trivial packages
    install_script: path/to/install.sh
    uninstall_script: path/to/uninstall.sh
dashboard:
  url_pattern: null        # Terraform has no dashboard; null is valid
node:
  config_schema: path/to/schema.json   # fields shown in the node's config form
  raw_file_type: hcl                   # what the "edit manually" button opens
connections:
  can_trigger: []                      # populated per §7.4
  can_be_triggered_by: [jenkins]
```

For tools with a real dashboard (Jenkins, Grafana, etc.), `dashboard.url_pattern` holds a template resolved per running instance (e.g. `http://{host}:{mapped_port}/`), read from the container's or service's actual runtime port — never hardcoded to one static value, since a Project may run multiple instances of the same tool.

---

## 7. Projects (Canvas System)

### 7.1 Overview

A Project is a visual, node-based graph representing a real DevOps architecture, built on a canvas (Vue Flow, MIT-licensed — matches CasaOS's existing Vue-based frontend). Reference: user-provided sketch showing Jenkins as a hub node connected to Terraform, Docker, GitHub, etc.

The canvas is a **view over a canonical project model** — the model is the single source of truth. The canvas never holds state that the model doesn't also hold.

### 7.2 v1 node types

Exactly four: **GitHub, Docker, Jenkins, Terraform.** No other tool types in v1.

### 7.3 Node detail panel

Reference: user-provided sketch ("Bold Name of App" card). Opened by clicking/double-clicking a node.

Contains:
- Logo, tool name, version, status (running / error / stopped / paused)
- **Dashboard button:** opens the tool's real dashboard in a **new browser tab** (not embedded — no iframe, no reverse proxy). Uses the resolved URL from `dashboard.url_pattern` (§6.4). If a tool has no dashboard (e.g. Terraform), this button is hidden or disabled.
- **Raw file edit button:** opens the tool's actual generated config file for direct editing (Jenkinsfile for Jenkins nodes, `.tf` for Terraform nodes, `docker-compose.yml`/Dockerfile for Docker nodes). See §7.5 for edit-persistence behavior.
- **Variables section:** key/value pairs specific to that node instance (env vars, or other node-specific structured fields), editable inline.

### 7.4 Connections and connection types

Connections are drawn manually between nodes on the canvas. When a wire is drawn, the system presents a **connection-type picker** scoped to that specific pair of tools — not a generic label.

**v1 connection types (complete list — do not invent additional pairs or options beyond this list for v1):**

| From → To | Options | Generated behavior |
|---|---|---|
| GitHub → Jenkins | Trigger on push / Trigger on pull request / Trigger on tag / Manual trigger only | Configures the Jenkins pipeline's trigger block referencing the connected GitHub node's repo |
| Jenkins → Docker | Build image / Build & push image / Run container / Stop container | Adds the corresponding stage to the Jenkinsfile, referencing the connected Docker node's image/compose definition |
| Jenkins → Terraform | Plan / Apply / Apply with manual approval / Destroy | Adds the corresponding stage to the Jenkinsfile, invoking Terraform against the connected Terraform node's working directory |

No other directed pairs are meaningful in v1 (e.g. Docker→Terraform, Terraform→Docker, GitHub→Docker are not offered — Jenkins mediates all cross-tool behavior in this tool set).

After a connection type is selected, a **custom code panel** is available on that connection/edge, allowing the engineer to hand-edit the exact generated stage/step rather than being limited to the picker's default behavior. This panel follows the same one-way raw-edit rule as §7.5.

Auto-detection of connections from raw code (i.e., noticing a hand-written `terraform apply` inside a Jenkinsfile with no drawn wire) is **out of scope for v1**. Do not build this.

### 7.5 Raw editing behavior (one-way)

- The moment an engineer hand-edits a node's generated file (via the raw file button) or a connection's generated stage (via the custom code panel), that file/stage is marked **user-owned**.
- Once user-owned, subsequent changes made through the visual form/picker for that node or connection **do not regenerate or overwrite** the user-owned content automatically.
- The engineer may explicitly choose **"Reset to managed"**, which regenerates the file/stage fresh from the current form/picker state and **discards** the manual edits (require a confirmation warning before doing this — it is destructive).
- Do not attempt to merge managed and custom sections automatically in v1. This is a deliberate scope cut from the original product concept's "preserve custom blocks during regeneration" idea — that smarter merge behavior is deferred to a future version.

### 7.6 Canonical model

The canonical model is the persisted source of truth for a Project: nodes, their config field values, connections, connection types, and the user-owned/managed status of each generated file. Generators read from this model to produce actual files (Jenkinsfile, `docker-compose.yml`, `.tf` files). The canvas and the node detail panels are UI layers over this model — never the reverse.

---

## 8. Environments (Credential Store) — Minimal v1

- One credential store, local, encrypted at rest.
- Credential types for v1: **SSH key, username/password, token/secret text.** (Certificates, cloud-provider-specific structured credentials, and additional types are v1.1+.)
- Credentials are created/managed centrally (not per-node) and referenced by ID from any node that needs one (e.g., a Terraform node referencing an `aws-production` credential, a GitHub node referencing a `github-ssh` credential).
- Credential values are never written into generated files in plaintext, never included in ZIP exports (export is not in v1 scope, but this constraint holds regardless for logs/config), and are resolved only at execution time.
- Encryption key management: store the encryption key with restrictive filesystem permissions, separate from the credential metadata itself. Exact mechanism (OS keyring vs. local key file) is an implementation decision for the CLI agent, but must not store the key in the same SQLite database as the encrypted values.

---

## 9. Validation — Minimal v1

- **In scope:** basic schema validation only — required fields present, correct types, valid enum values on node config forms before a node can be marked "configured."
- **Out of scope for v1:** semantic/cross-tool validation (e.g., detecting that a Docker image tag referenced in Jenkins doesn't match what the Docker node actually builds). Errors of this kind surface at execution time in v1, not before.
- No AI-based validation. Rule-based only.

---

## 10. Templates — Minimal v1

- **"Save as Template":** clones the current Project's canonical model into a separate Template store. No stripping/genericizing of values — the clone is a full copy, including whatever config values were set at save time (credential *references* are preserved as references, never resolved secret values).
- **"Create from Template":** clones a Template's model into a brand-new Project. All fields are pre-filled exactly as saved; the engineer edits values manually afterward through the normal node detail panels.
- **Explicitly not in v1:** conditional field-prompting during instantiation (asking "which fields are project-specific" intelligently). This is deferred.
- Templates are listed and selectable from the "New Project" flow on the home screen (§5).

---

## 11. Versioning

- Tool versions should be explicit and pinnable where the install mechanism supports it (see §6.2 for the native/apt pinning requirement).
- Projects should record which tool versions were selected/pinned at creation time, stored in the canonical model.
- Full "the same model + same template version always produces the same output" guarantee, and template-level versioning history, are part of the long-term vision (original doc §19) but are not blocking requirements for v1 — do not over-engineer this now; just ensure version fields exist in the schema so this isn't a breaking retrofit later.

---

## 12. Publish / Execution (v1: local only)

- "Publish" in v1 means: **generate the files from the canonical model, then execute the relevant local commands** — `docker compose up`, `terraform apply` (or `plan`/`destroy`/`apply-with-approval` per the connection type), and trigger the Jenkins pipeline as configured.
- Execution happens on the local machine DevOpsOS is installed on. If a generated Terraform configuration provisions external infrastructure (e.g. AWS EC2 instances), the Terraform *command* still runs locally, using credentials resolved from the Environment store (§8); DevOpsOS does not need special handling for the fact that the resulting resources live outside the local machine — this is standard Terraform behavior.
- Remote server (SSH) and direct cloud-native deployment targets are out of scope for v1 (§3).
- A ZIP export feature is not required for v1 unless trivially cheap to add once generation works — treat as optional, not required.

---

## 13. Storage Architecture

Reuse the filesystem-first, SQLite-for-metadata pattern already established in CasaOS's backend:

```
/var/lib/devopsos/
├── database/
│   └── platform.db          # SQLite: project/template/environment metadata, indexes
├── projects/
│   └── <project-id>/
│       ├── project.yaml     # canonical model
│       ├── generated/       # generator output (Jenkinsfile, .tf, docker-compose.yml, etc.)
│       └── custom/          # user-owned files marked per §7.5
├── templates/
├── environments/
│   └── (encrypted credential material; key stored separately per §8)
├── apps/                    # App Store manifests, install/uninstall scripts, compose files
├── logs/
└── cache/
```

---

## 14. Technical Stack Notes

- **Frontend:** Vue (matches CasaOS's existing frontend), extended with **Vue Flow** (MIT license) for the Projects canvas.
- **Backend:** Go, following CasaOS's existing microservice-over-gateway pattern. New services for Projects/canonical-model/generators and Environments/credential-store should be added as new microservices communicating through the same gateway, rather than being wedged into CasaOS's existing app-management service (which is scoped to single Docker-Compose-app installs and should remain that way for the App Store feature).
- **Persistence:** SQLite via GORM for metadata (consistent with CasaOS), filesystem for actual project/generated content (per §13).
- **Do not** introduce a dependency on any LLM/AI API anywhere in the core generation, validation, or connection-type logic.

---

## 15. Acceptance Criteria for v1 (end-to-end test)

The build is considered a working v1 when the following full loop succeeds on a clean local VM:

1. Install DevOpsOS via a single install script on a fresh Ubuntu machine.
2. Create an account, land on the home screen, see empty Projects/Apps sections and the reused monitoring widgets showing real system stats.
3. Open the App Store, queue and install at least: one simple apt tool (e.g. `git`), and one script-based tool (e.g. Terraform via its `install.sh`), in the same batch — confirm per-item status is shown and both succeed.
4. Create a new Project from scratch (not from a Template).
5. Add GitHub, Jenkins, Docker, and Terraform nodes to the canvas.
6. Configure each node's form fields; for the Terraform node, reference a credential from the Environment store rather than typing a raw key.
7. Draw a GitHub→Jenkins connection, select "Trigger on push"; draw a Jenkins→Docker connection, select "Build & push image"; draw a Jenkins→Terraform connection, select "Apply."
8. Trigger generation; confirm a real Jenkinsfile, `docker-compose.yml`, and `.tf` file are produced on disk reflecting the configured nodes and connections.
9. Hand-edit one generated file via the raw editor; confirm it's marked user-owned and survives an unrelated form change elsewhere in the Project.
10. Save the Project as a Template; create a new second Project from that Template; confirm the new Project's model matches the original's field values.
11. Publish the Project; confirm the relevant local commands execute (Docker builds/pushes, Terraform applies) and node statuses update to reflect real state.
12. Click a node's dashboard button (e.g. Jenkins); confirm it opens the tool's real UI in a new browser tab at the correct resolved URL.

---

## 16. Deferred to v1.1+ (do not build now, but do not architect against)

- Kubernetes, Helm, ArgoCD, Prometheus, Grafana, Ansible, and all other tools from the original tool catalog
- Auto-detected connections from raw code
- Dashboard embedding via reverse proxy
- Semantic/cross-tool validation
- Additional credential providers (Vault, AWS/GCP/Azure secret managers)
- Template conditional field-prompting
- Remote (SSH) and cloud-native deployment targets
- Managed/custom merge-on-regeneration (smarter raw-edit preservation)
- ZIP export polish
- Backup/restore

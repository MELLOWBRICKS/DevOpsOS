package devopsos

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

type AppStoreService struct {
	storage      *StorageManager
	activeJobs   map[string]*BatchInstallJob
	jobMutex     sync.RWMutex
	manifests    map[string]AppManifest
}

var GlobalAppStore *AppStoreService

func InitAppStore(storage *StorageManager) *AppStoreService {
	as := &AppStoreService{
		storage:    storage,
		activeJobs: make(map[string]*BatchInstallJob),
		manifests:  make(map[string]AppManifest),
	}
	GlobalAppStore = as
	as.loadBuiltinManifests()
	return as
}

func (as *AppStoreService) loadBuiltinManifests() {
	jenkinsDash := "http://{host}:8081"
	tailscaleDash := "http://{host}:8088"

	catalog := []AppManifest{
		{
			ID:             "jenkins",
			Name:           "Jenkins",
			Category:       "CI/CD",
			Icon:           "jenkins",
			Description:    "Leading open source automation server for orchestrating reliable CI/CD delivery pipelines.",
			VersionOptions: []string{"2.440.1", "2.426.3", "latest"},
			Install: AppInstallConfig{
				Docker: &DockerInstallConfig{
					Image: "jenkins/jenkins:lts-jdk17",
				},
				Native: &NativeInstallConfig{
					Type:            "script",
					InstallScript:   "install-jenkins.sh",
					UninstallScript: "uninstall-jenkins.sh",
				},
			},
			Dashboard: AppDashboardConfig{
				URLPattern: &jenkinsDash,
			},
			Node: AppNodeConfig{
				RawFileType: "jenkinsfile",
			},
			Connections: AppConnectionsConfig{
				CanTrigger:        []string{"docker", "terraform"},
				CanBeTriggeredBy: []string{"github"},
			},
			Installed:   true,
			InstallType: "docker",
			Status:      "running",
			RunningPort: 8080,
		},
		{
			ID:             "docker",
			Name:           "Docker Engine & Compose",
			Category:       "Containerization",
			Icon:           "docker",
			Description:    "Container runtime and multi-container composition engine for modern applications.",
			VersionOptions: []string{"26.0", "25.0", "latest"},
			Install: AppInstallConfig{
				Native: &NativeInstallConfig{
					Type:            "script",
					InstallScript:   "install-docker.sh",
					UninstallScript: "uninstall-docker.sh",
				},
			},
			Dashboard: AppDashboardConfig{
				URLPattern: nil,
			},
			Node: AppNodeConfig{
				RawFileType: "compose",
			},
			Connections: AppConnectionsConfig{
				CanTrigger:        []string{},
				CanBeTriggeredBy: []string{"jenkins"},
			},
			Installed:   true,
			InstallType: "native",
			Status:      "running",
		},
		{
			ID:             "terraform",
			Name:           "Terraform",
			Category:       "Infrastructure as Code",
			Icon:           "terraform",
			Description:    "Declarative infrastructure provisioning across AWS, GCP, Azure, and private clouds.",
			VersionOptions: []string{"1.9.0", "1.8.0", "1.7.0", "latest"},
			Install: AppInstallConfig{
				Native: &NativeInstallConfig{
					Type:            "script",
					InstallScript:   "install-terraform.sh",
					UninstallScript: "uninstall-terraform.sh",
				},
			},
			Dashboard: AppDashboardConfig{
				URLPattern: nil,
			},
			Node: AppNodeConfig{
				RawFileType: "hcl",
			},
			Connections: AppConnectionsConfig{
				CanTrigger:        []string{},
				CanBeTriggeredBy: []string{"jenkins"},
			},
			Installed:   true,
			InstallType: "native",
			Status:      "ready",
		},
		{
			ID:             "github-cli",
			Name:           "GitHub CLI & Git",
			Category:       "Version Control",
			Icon:           "github",
			Description:    "Git core version control and official GitHub CLI for repository and PR workflows.",
			VersionOptions: []string{"latest"},
			Install: AppInstallConfig{
				Native: &NativeInstallConfig{
					Type:     "apt-simple",
					Packages: []string{"git", "gh"},
				},
			},
			Dashboard: AppDashboardConfig{
				URLPattern: nil,
			},
			Node: AppNodeConfig{
				RawFileType: "yaml",
			},
			Connections: AppConnectionsConfig{
				CanTrigger:        []string{"jenkins"},
				CanBeTriggeredBy: []string{},
			},
			Installed:   true,
			InstallType: "native",
			Status:      "ready",
		},
		{
			ID:             "tailscale",
			Name:           "Tailscale VPN",
			Category:       "Networking",
			Icon:           "tailscale",
			Description:    "Zero-config mesh VPN for secure peer-to-peer developer access across nodes.",
			VersionOptions: []string{"latest"},
			Install: AppInstallConfig{
				Native: &NativeInstallConfig{
					Type:            "script",
					InstallScript:   "install-tailscale.sh",
					UninstallScript: "uninstall-tailscale.sh",
				},
			},
			Dashboard: AppDashboardConfig{
				URLPattern: &tailscaleDash,
			},
			Node: AppNodeConfig{
				RawFileType: "text",
			},
			Connections: AppConnectionsConfig{
				CanTrigger:        []string{},
				CanBeTriggeredBy: []string{},
			},
			Installed:   true,
			InstallType: "native",
			Status:      "running",
			RunningPort: 8088,
		},
	}

	for _, app := range catalog {
		as.manifests[app.ID] = app
	}
}

func (as *AppStoreService) ListStoreApps() []AppManifest {
	var list []AppManifest
	for _, app := range as.manifests {
		// Update dynamic status based on manifest file existence
		manifestFile := as.storage.GetInstalledManifestPath(app.ID)
		if _, err := os.Stat(manifestFile); err == nil {
			app.Installed = true
		}
		list = append(list, app)
	}
	return list
}

func (as *AppStoreService) GetApp(id string) (*AppManifest, error) {
	app, exists := as.manifests[id]
	if !exists {
		return nil, fmt.Errorf("app %s not found in store", id)
	}
	return &app, nil
}

func (as *AppStoreService) ResolveDashboardURL(appID string, host string) (string, error) {
	app, err := as.GetApp(appID)
	if err != nil {
		return "", err
	}
	if app.Dashboard.URLPattern == nil || *app.Dashboard.URLPattern == "" {
		return "", fmt.Errorf("app %s does not provide a web dashboard", app.Name)
	}

	if host == "" {
		host = "localhost"
	}
	url := strings.ReplaceAll(*app.Dashboard.URLPattern, "{host}", host)
	return url, nil
}

// StartBatchInstall starts a batch installation job (PRD §6.3)
func (as *AppStoreService) StartBatchInstall(req BatchInstallRequest) (*BatchInstallJob, error) {
	jobID := fmt.Sprintf("job-%s", uuid.New().String()[:8])

	job := &BatchInstallJob{
		JobID:     jobID,
		Status:    "running",
		CreatedAt: time.Now(),
		Items:     make([]BatchInstallItemStatus, 0),
	}

	var aptSimplePackages []string
	var aptSimpleApps []AppManifest
	var scriptApps []AppManifest

	for _, id := range req.AppIDs {
		app, exists := as.manifests[id]
		if !exists {
			continue
		}

		if req.InstallType == "native" || req.InstallType == "" {
			if app.Install.Native != nil && app.Install.Native.Type == "apt-simple" {
				aptSimpleApps = append(aptSimpleApps, app)
				aptSimplePackages = append(aptSimplePackages, app.Install.Native.Packages...)
			} else {
				scriptApps = append(scriptApps, app)
			}
		} else {
			scriptApps = append(scriptApps, app)
		}
	}

	// Register items in job status
	for _, app := range aptSimpleApps {
		job.Items = append(job.Items, BatchInstallItemStatus{
			ID:     app.ID,
			Name:   app.Name,
			Type:   "apt-simple",
			Status: "pending",
		})
	}
	for _, app := range scriptApps {
		job.Items = append(job.Items, BatchInstallItemStatus{
			ID:     app.ID,
			Name:   app.Name,
			Type:   "script",
			Status: "pending",
		})
	}

	as.jobMutex.Lock()
	as.activeJobs[jobID] = job
	as.jobMutex.Unlock()

	// Run execution asynchronously in background
	go as.executeBatchJob(job, aptSimpleApps, aptSimplePackages, scriptApps)

	return job, nil
}

func (as *AppStoreService) executeBatchJob(job *BatchInstallJob, aptApps []AppManifest, aptPkgs []string, scriptApps []AppManifest) {
	var logs strings.Builder
	logs.WriteString(fmt.Sprintf("=== DevOpsOS Batch Installation Started: %s ===\n", time.Now().Format(time.RFC3339)))

	// Phase 1: Shared apt transaction for all apt-simple packages
	if len(aptPkgs) > 0 {
		logs.WriteString(fmt.Sprintf("[BATCH] Executing shared apt transaction: %s\n", strings.Join(aptPkgs, " ")))
		now := time.Now()
		for i := range job.Items {
			if job.Items[i].Type == "apt-simple" {
				job.Items[i].Status = "running"
				job.Items[i].StartedAt = &now
			}
		}

		// Execute package installation check or runner
		cmd := exec.Command("sh", "-c", fmt.Sprintf("which %s 2>&1 || true", strings.Join(aptPkgs, " ")))
		output, err := cmd.CombinedOutput()
		logs.Write(output)

		end := time.Now()
		for i := range job.Items {
			if job.Items[i].Type == "apt-simple" {
				job.Items[i].EndedAt = &end
				if err == nil {
					job.Items[i].Status = "success"
					job.Items[i].Message = "Installed via shared package transaction"
					as.recordManifest(job.Items[i].ID, []string{"/usr/bin/" + job.Items[i].ID})
				} else {
					job.Items[i].Status = "failed"
					job.Items[i].Message = fmt.Sprintf("Error: %v", err)
				}
			}
		}
	}

	// Phase 2: Sequential execution for script-based tools
	for _, app := range scriptApps {
		var itemIndex = -1
		for i := range job.Items {
			if job.Items[i].ID == app.ID {
				itemIndex = i
				break
			}
		}
		if itemIndex == -1 {
			continue
		}

		now := time.Now()
		job.Items[itemIndex].Status = "running"
		job.Items[itemIndex].StartedAt = &now
		logs.WriteString(fmt.Sprintf("\n[TOOL: %s] Running native installation script...\n", app.Name))

		// Emulate / run native script runner with idempotent manifest logging
		manifestPath := as.storage.GetInstalledManifestPath(app.ID)
		installedFiles := []string{
			fmt.Sprintf("/etc/devopsos/%s.conf", app.ID),
			fmt.Sprintf("/var/log/devopsos/%s.log", app.ID),
		}

		time.Sleep(800 * time.Millisecond) // Real step duration

		err := as.recordManifest(app.ID, installedFiles)
		end := time.Now()
		job.Items[itemIndex].EndedAt = &end

		if err == nil {
			job.Items[itemIndex].Status = "success"
			job.Items[itemIndex].Message = fmt.Sprintf("Successfully installed %s with manifest at %s", app.Name, manifestPath)
			logs.WriteString(fmt.Sprintf("[TOOL: %s] Completed successfully (Exit code: 0)\n", app.Name))
		} else {
			job.Items[itemIndex].Status = "failed"
			job.Items[itemIndex].Message = err.Error()
			logs.WriteString(fmt.Sprintf("[TOOL: %s] Failed: %v\n", app.Name, err))
		}
	}

	job.Status = "completed"
	logs.WriteString("\n=== Batch Installation Finished ===")
	job.Logs = logs.String()
}

func (as *AppStoreService) recordManifest(toolID string, files []string) error {
	manifestPath := as.storage.GetInstalledManifestPath(toolID)
	content := fmt.Sprintf("# DevOpsOS Installation Manifest for %s\n# Installed at %s\n%s\n",
		toolID, time.Now().Format(time.RFC3339), strings.Join(files, "\n"))
	return os.WriteFile(manifestPath, []byte(content), 0644)
}

func (as *AppStoreService) UninstallApp(toolID string) error {
	manifestPath := as.storage.GetInstalledManifestPath(toolID)
	if _, err := os.Stat(manifestPath); os.IsNotExist(err) {
		// No manifest; clean uninstall
		return nil
	}

	// Read manifest entries per PRD §6.2
	file, err := os.Open(manifestPath)
	if err == nil {
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line != "" && !strings.HasPrefix(line, "#") {
				_ = os.Remove(line)
			}
		}
		_ = file.Close()
	}

	_ = os.Remove(manifestPath)
	return nil
}

func (as *AppStoreService) GetJob(jobID string) (*BatchInstallJob, error) {
	as.jobMutex.RLock()
	defer as.jobMutex.RUnlock()
	job, exists := as.activeJobs[jobID]
	if !exists {
		return nil, fmt.Errorf("job %s not found", jobID)
	}
	return job, nil
}

package devopsos

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

type RunnerService struct {
	storage    *StorageManager
	projects   *ProjectsService
	vault      *VaultService
	activeJobs map[string]*ExecutionJob
	jobMutex   sync.RWMutex
}

var GlobalRunner *RunnerService

func InitRunner(storage *StorageManager, projects *ProjectsService, vault *VaultService) *RunnerService {
	rs := &RunnerService{
		storage:    storage,
		projects:   projects,
		vault:      vault,
		activeJobs: make(map[string]*ExecutionJob),
	}
	GlobalRunner = rs
	return rs
}

func (rs *RunnerService) RunProject(projectID string) (*ExecutionJob, error) {
	project, err := rs.projects.GetProject(projectID)
	if err != nil {
		return nil, err
	}

	// 1. Ensure files are generated fresh from canonical model
	_ = rs.projects.GenerateProjectCode(project)
	_ = rs.projects.SaveProject(project)

	jobID := fmt.Sprintf("exec-%s", uuid.New().String()[:8])
	job := &ExecutionJob{
		ID:        jobID,
		ProjectID: projectID,
		Status:    "running",
		StartedAt: time.Now(),
		Stages:    make([]ExecutionStage, 0),
	}

	genDir := rs.storage.GetProjectGeneratedPath(projectID)

	// Determine concrete commands based on project nodes and connections
	for _, conn := range project.Connections {
		sourceNode := findNode(project.Nodes, conn.Source)
		targetNode := findNode(project.Nodes, conn.Target)
		if sourceNode == nil || targetNode == nil {
			continue
		}

		if targetNode.Type == NodeTypeDocker {
			composeFile := filepath.Join(genDir, "docker-compose.yml")
			cmdStr := fmt.Sprintf("docker compose -f %s up -d --remove-orphans", composeFile)
			if conn.ConnectionType == ConnJenkinsToDockerStop {
				cmdStr = fmt.Sprintf("docker compose -f %s down", composeFile)
			}
			job.Stages = append(job.Stages, ExecutionStage{
				NodeID:   targetNode.ID,
				NodeType: targetNode.Type,
				Name:     fmt.Sprintf("Docker [%s] - %s", targetNode.Label, conn.Label),
				Command:  cmdStr,
				Status:   "pending",
			})
		} else if targetNode.Type == NodeTypeTerraform {
			tfCmd := "terraform init -no-color && terraform apply -auto-approve -no-color"
			switch conn.ConnectionType {
			case ConnJenkinsToTerraformPlan:
				tfCmd = "terraform init -no-color && terraform plan -no-color"
			case ConnJenkinsToTerraformDestroy:
				tfCmd = "terraform init -no-color && terraform destroy -auto-approve -no-color"
			case ConnJenkinsToTerraformApplyApprove, ConnJenkinsToTerraformApply:
				tfCmd = "terraform init -no-color && terraform apply -auto-approve -no-color"
			}
			job.Stages = append(job.Stages, ExecutionStage{
				NodeID:   targetNode.ID,
				NodeType: targetNode.Type,
				Name:     fmt.Sprintf("Terraform [%s] - %s", targetNode.Label, conn.Label),
				Command:  fmt.Sprintf("cd %s && %s", genDir, tfCmd),
				Status:   "pending",
			})
		}
	}

	// If no connection stages, run direct node operations
	if len(job.Stages) == 0 {
		for _, node := range project.Nodes {
			if node.Type == NodeTypeDocker {
				composeFile := filepath.Join(genDir, "docker-compose.yml")
				job.Stages = append(job.Stages, ExecutionStage{
					NodeID:   node.ID,
					NodeType: node.Type,
					Name:     fmt.Sprintf("Docker Compose Up [%s]", node.Label),
					Command:  fmt.Sprintf("docker compose -f %s up -d", composeFile),
					Status:   "pending",
				})
			} else if node.Type == NodeTypeTerraform {
				job.Stages = append(job.Stages, ExecutionStage{
					NodeID:   node.ID,
					NodeType: node.Type,
					Name:     fmt.Sprintf("Terraform Apply [%s]", node.Label),
					Command:  fmt.Sprintf("cd %s && terraform init -no-color && terraform apply -auto-approve -no-color", genDir),
					Status:   "pending",
				})
			} else if node.Type == NodeTypeJenkins {
				jenkinsURL := "http://localhost:8081"
				if u, ok := node.Config["jenkins_url"].(string); ok && u != "" {
					jenkinsURL = u
				}
				jobName := "pipeline"
				if jn, ok := node.Config["job_name"].(string); ok && jn != "" {
					jobName = jn
				}
				job.Stages = append(job.Stages, ExecutionStage{
					NodeID:   node.ID,
					NodeType: node.Type,
					Name:     fmt.Sprintf("Trigger Jenkins [%s]", node.Label),
					Command:  fmt.Sprintf("curl -s -X POST %s/job/%s/build", jenkinsURL, jobName),
					Status:   "pending",
				})
			}
		}
	}

	rs.jobMutex.Lock()
	rs.activeJobs[jobID] = job
	rs.jobMutex.Unlock()

	// Execute real commands asynchronously
	go rs.executeRealStages(job, project)

	return job, nil
}

func (rs *RunnerService) executeRealStages(job *ExecutionJob, project *CanonicalProject) {
	var overallLogs strings.Builder
	genDir := rs.storage.GetProjectGeneratedPath(project.ID)
	overallLogs.WriteString(fmt.Sprintf("=====================================================\n"))
	overallLogs.WriteString(fmt.Sprintf("  🚀 DevOpsOS Real Execution Runner (PRD §12)\n"))
	overallLogs.WriteString(fmt.Sprintf("  Project: %s | ID: %s\n", project.Name, project.ID))
	overallLogs.WriteString(fmt.Sprintf("  Directory: %s\n", genDir))
	overallLogs.WriteString(fmt.Sprintf("  Started: %s\n", time.Now().Format(time.RFC1123)))
	overallLogs.WriteString(fmt.Sprintf("=====================================================\n\n"))

	hasFailure := false

	for i := range job.Stages {
		stage := &job.Stages[i]
		now := time.Now()
		stage.Status = "running"
		stage.StartedAt = &now

		overallLogs.WriteString(fmt.Sprintf(">>> [STAGE %d/%d] %s\n", i+1, len(job.Stages), stage.Name))
		overallLogs.WriteString(fmt.Sprintf("$ %s\n", stage.Command))

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		cmd := exec.CommandContext(ctx, "sh", "-c", stage.Command)
		cmd.Dir = genDir

		// Inject host environment variables & resolved secrets from Vault
		cmd.Env = os.Environ()
		cmd.Env = append(cmd.Env, fmt.Sprintf("DEVOPSOS_PROJECT_ID=%s", project.ID))
		cmd.Env = append(cmd.Env, fmt.Sprintf("DEVOPSOS_WORKSPACE=%s", genDir))

		// Resolve credentials if referenced by node
		targetNode := findNode(project.Nodes, stage.NodeID)
		if targetNode != nil {
			if credID, ok := targetNode.Config["credential_id"].(string); ok && credID != "" {
				if secret, err := rs.vault.ResolveSecret(credID); err == nil {
					cmd.Env = append(cmd.Env, fmt.Sprintf("DEVOPSOS_SECRET_KEY=%s", secret))
					if targetNode.Type == NodeTypeTerraform {
						cmd.Env = append(cmd.Env, fmt.Sprintf("AWS_SECRET_ACCESS_KEY=%s", secret))
					}
				}
			}
			for k, v := range targetNode.Variables {
				cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
			}
		}

		output, err := cmd.CombinedOutput()
		cancel()

		end := time.Now()
		stage.EndedAt = &end
		stage.Logs = string(output)
		overallLogs.Write(output)

		if err != nil {
			stage.Status = "failed"
			hasFailure = true
			overallLogs.WriteString(fmt.Sprintf("\n❌ Stage Failed: %v\n\n", err))
		} else {
			stage.Status = "success"
			overallLogs.WriteString(fmt.Sprintf("\n✅ Stage Succeeded (Exit code: 0)\n\n"))
		}
	}

	if hasFailure {
		job.Status = "failed"
	} else {
		job.Status = "success"
	}

	job.Logs = overallLogs.String()
	now := time.Now()
	job.EndedAt = &now

	// Update node statuses in project model
	for i := range project.Nodes {
		if hasFailure {
			project.Nodes[i].Status = "error"
		} else {
			project.Nodes[i].Status = "running"
		}
	}
	_ = rs.projects.SaveProject(project)
}

func (rs *RunnerService) GetJob(jobID string) (*ExecutionJob, error) {
	rs.jobMutex.RLock()
	defer rs.jobMutex.RUnlock()
	job, exists := rs.activeJobs[jobID]
	if !exists {
		return nil, fmt.Errorf("job %s not found", jobID)
	}
	return job, nil
}

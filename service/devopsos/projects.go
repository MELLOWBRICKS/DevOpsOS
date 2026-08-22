package devopsos

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"gopkg.in/yaml.v3"
)

type ProjectsService struct {
	storage *StorageManager
}

var GlobalProjects *ProjectsService

func InitProjects(storage *StorageManager) *ProjectsService {
	ps := &ProjectsService{storage: storage}
	GlobalProjects = ps
	return ps
}

func (ps *ProjectsService) ListProjects() ([]CanonicalProject, error) {
	var projects []CanonicalProject
	if err := ps.storage.DB.Find(&projects).Error; err != nil {
		return nil, err
	}

	for i := range projects {
		_ = json.Unmarshal([]byte(projects[i].NodesJSON), &projects[i].Nodes)
		_ = json.Unmarshal([]byte(projects[i].ConnsJSON), &projects[i].Connections)
		_ = json.Unmarshal([]byte(projects[i].FilesJSON), &projects[i].RawFiles)
	}
	return projects, nil
}

func (ps *ProjectsService) GetProject(id string) (*CanonicalProject, error) {
	var project CanonicalProject
	if err := ps.storage.DB.First(&project, "id = ?", id).Error; err != nil {
		return nil, err
	}

	_ = json.Unmarshal([]byte(project.NodesJSON), &project.Nodes)
	_ = json.Unmarshal([]byte(project.ConnsJSON), &project.Connections)
	_ = json.Unmarshal([]byte(project.FilesJSON), &project.RawFiles)

	return &project, nil
}

func (ps *ProjectsService) CreateProject(name, description, templateID string) (*CanonicalProject, error) {
	if name == "" {
		name = "New DevOps Project"
	}

	projectID := fmt.Sprintf("proj-%s", uuid.New().String()[:8])
	projectDir := ps.storage.GetProjectPath(projectID)
	genDir := ps.storage.GetProjectGeneratedPath(projectID)
	customDir := ps.storage.GetProjectCustomPath(projectID)

	if err := os.MkdirAll(projectDir, 0755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(genDir, 0755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(customDir, 0755); err != nil {
		return nil, err
	}

	project := CanonicalProject{
		ID:          projectID,
		Name:        name,
		Description: description,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Status:      "ready",
		Version:     "1.0.0",
		RawFiles:    make(map[string]RawFile),
	}

	if templateID != "" {
		// Clone from Template
		var tmpl Template
		if err := ps.storage.DB.First(&tmpl, "id = ?", templateID).Error; err == nil {
			_ = json.Unmarshal([]byte(tmpl.NodesJSON), &project.Nodes)
			_ = json.Unmarshal([]byte(tmpl.ConnsJSON), &project.Connections)
		}
	} else {
		// Default blank project with canonical four tools available
		project.Nodes = []Node{
			{
				ID:        "node-github-1",
				Type:      NodeTypeGitHub,
				Label:     "GitHub Repo",
				PositionX: 100,
				PositionY: 100,
				Status:    "ready",
				Config: map[string]interface{}{
					"repo_url": "https://github.com/example/devops-app.git",
					"branch":   "main",
				},
				Variables: map[string]string{},
			},
			{
				ID:        "node-jenkins-1",
				Type:      NodeTypeJenkins,
				Label:     "Jenkins CI/CD",
				PositionX: 450,
				PositionY: 100,
				Status:    "ready",
				Config: map[string]interface{}{
					"jenkins_url": "http://localhost:8080",
					"job_name":    "devops-pipeline",
				},
				Variables: map[string]string{
					"ENVIRONMENT": "production",
				},
			},
			{
				ID:        "node-docker-1",
				Type:      NodeTypeDocker,
				Label:     "Docker App",
				PositionX: 800,
				PositionY: 50,
				Status:    "ready",
				Config: map[string]interface{}{
					"image_name": "my-service",
					"tag":        "latest",
					"ports":      "3000:3000",
				},
				Variables: map[string]string{
					"PORT": "3000",
				},
			},
			{
				ID:        "node-terraform-1",
				Type:      NodeTypeTerraform,
				Label:     "Terraform AWS",
				PositionX: 800,
				PositionY: 280,
				Status:    "ready",
				Config: map[string]interface{}{
					"provider":      "aws",
					"region":        "us-east-1",
					"resource_type": "ec2_instance",
				},
				Variables: map[string]string{},
			},
		}

		project.Connections = []Connection{
			{
				ID:             "conn-gh-jenkins",
				Source:         "node-github-1",
				Target:         "node-jenkins-1",
				ConnectionType: ConnGitHubToJenkinsPush,
				Label:          "Trigger on push",
			},
			{
				ID:             "conn-jenkins-docker",
				Source:         "node-jenkins-1",
				Target:         "node-docker-1",
				ConnectionType: ConnJenkinsToDockerBuildPush,
				Label:          "Build & push image",
			},
			{
				ID:             "conn-jenkins-tf",
				Source:         "node-jenkins-1",
				Target:         "node-terraform-1",
				ConnectionType: ConnJenkinsToTerraformApply,
				Label:          "Apply",
			},
		}
	}

	// Generate initial code
	_ = ps.GenerateProjectCode(&project)

	if err := ps.SaveProject(&project); err != nil {
		return nil, err
	}

	return &project, nil
}

func (ps *ProjectsService) SaveProject(project *CanonicalProject) error {
	project.UpdatedAt = time.Now()

	nodesJSON, _ := json.Marshal(project.Nodes)
	connsJSON, _ := json.Marshal(project.Connections)
	filesJSON, _ := json.Marshal(project.RawFiles)

	project.NodesJSON = string(nodesJSON)
	project.ConnsJSON = string(connsJSON)
	project.FilesJSON = string(filesJSON)

	// Save to SQLite
	if err := ps.storage.DB.Save(project).Error; err != nil {
		return err
	}

	// Write project.yaml canonical model file
	modelBytes, err := yaml.Marshal(project)
	if err == nil {
		modelFile := ps.storage.GetProjectModelFilePath(project.ID)
		_ = os.WriteFile(modelFile, modelBytes, 0644)
	}

	return nil
}

func (ps *ProjectsService) UpdateProject(id string, update CanonicalProject) (*CanonicalProject, error) {
	project, err := ps.GetProject(id)
	if err != nil {
		return nil, err
	}

	if update.Name != "" {
		project.Name = update.Name
	}
	if update.Description != "" {
		project.Description = update.Description
	}
	if update.Nodes != nil {
		project.Nodes = update.Nodes
	}
	if update.Connections != nil {
		project.Connections = update.Connections
	}
	if update.Status != "" {
		project.Status = update.Status
	}

	// Re-run code generators for managed (non-user-owned) files
	_ = ps.GenerateProjectCode(project)

	if err := ps.SaveProject(project); err != nil {
		return nil, err
	}

	return project, nil
}

func (ps *ProjectsService) DeleteProject(id string) error {
	projectDir := ps.storage.GetProjectPath(id)
	_ = os.RemoveAll(projectDir)
	return ps.storage.DB.Delete(&CanonicalProject{}, "id = ?", id).Error
}

// GenerateProjectCode executes deterministic generation for all nodes and connections
func (ps *ProjectsService) GenerateProjectCode(project *CanonicalProject) error {
	if project.RawFiles == nil {
		project.RawFiles = make(map[string]RawFile)
	}

	genDir := ps.storage.GetProjectGeneratedPath(project.ID)
	_ = os.MkdirAll(genDir, 0755)

	// 1. Generate Jenkinsfile if Jenkins node exists
	var hasJenkins bool
	for _, n := range project.Nodes {
		if n.Type == NodeTypeJenkins {
			hasJenkins = true
			break
		}
	}

	if hasJenkins {
		existing, exists := project.RawFiles["Jenkinsfile"]
		if !exists || !existing.UserOwned {
			jenkinsCode, err := GenerateJenkinsfile(project)
			if err == nil {
				project.RawFiles["Jenkinsfile"] = RawFile{
					Filename:     "Jenkinsfile",
					FileType:     "jenkinsfile",
					Content:      jenkinsCode,
					UserOwned:    false,
					LastModified: time.Now(),
				}
				_ = os.WriteFile(filepath.Join(genDir, "Jenkinsfile"), []byte(jenkinsCode), 0644)
			}
		}
	}

	// 2. Generate Docker files
	for _, n := range project.Nodes {
		if n.Type == NodeTypeDocker {
			existing, exists := project.RawFiles["docker-compose.yml"]
			if !exists || !existing.UserOwned {
				composeCode, err := GenerateDockerCompose(&n)
				if err == nil {
					project.RawFiles["docker-compose.yml"] = RawFile{
						Filename:     "docker-compose.yml",
						FileType:     "compose",
						Content:      composeCode,
						UserOwned:    false,
						LastModified: time.Now(),
					}
					_ = os.WriteFile(filepath.Join(genDir, "docker-compose.yml"), []byte(composeCode), 0644)
				}
			}
		}
	}

	// 3. Generate Terraform files
	for _, n := range project.Nodes {
		if n.Type == NodeTypeTerraform {
			tfFiles, err := GenerateTerraformCode(&n)
			if err == nil {
				for filename, content := range tfFiles {
					existing, exists := project.RawFiles[filename]
					if !exists || !existing.UserOwned {
						project.RawFiles[filename] = RawFile{
							Filename:     filename,
							FileType:     "hcl",
							Content:      content,
							UserOwned:    false,
							LastModified: time.Now(),
						}
						_ = os.WriteFile(filepath.Join(genDir, filename), []byte(content), 0644)
					}
				}
			}
		}
	}

	return nil
}

// UpdateRawFile saves manual edits and marks file as user-owned (PRD §7.5)
func (ps *ProjectsService) UpdateRawFile(projectID, filename, content string) (*RawFile, error) {
	project, err := ps.GetProject(projectID)
	if err != nil {
		return nil, err
	}

	if project.RawFiles == nil {
		project.RawFiles = make(map[string]RawFile)
	}

	rawFile := RawFile{
		Filename:     filename,
		FileType:     inferFileType(filename),
		Content:      content,
		UserOwned:    true, // Marked user-owned upon manual edit
		LastModified: time.Now(),
	}

	project.RawFiles[filename] = rawFile

	// Save to custom directory
	customDir := ps.storage.GetProjectCustomPath(projectID)
	_ = os.MkdirAll(customDir, 0755)
	_ = os.WriteFile(filepath.Join(customDir, filename), []byte(content), 0644)

	if err := ps.SaveProject(project); err != nil {
		return nil, err
	}

	return &rawFile, nil
}

// ResetToManaged discards manual edits and regenerates fresh from model (PRD §7.5)
func (ps *ProjectsService) ResetToManaged(projectID, filename string) (*RawFile, error) {
	project, err := ps.GetProject(projectID)
	if err != nil {
		return nil, err
	}

	// Remove from custom folder
	customDir := ps.storage.GetProjectCustomPath(projectID)
	_ = os.Remove(filepath.Join(customDir, filename))

	if project.RawFiles != nil {
		delete(project.RawFiles, filename)
	}

	// Force fresh generation
	_ = ps.GenerateProjectCode(project)

	if err := ps.SaveProject(project); err != nil {
		return nil, err
	}

	file, exists := project.RawFiles[filename]
	if !exists {
		return nil, errors.New("file could not be regenerated")
	}

	return &file, nil
}

func inferFileType(filename string) string {
	switch {
	case filename == "Jenkinsfile":
		return "jenkinsfile"
	case filepath.Ext(filename) == ".tf":
		return "hcl"
	case filename == "docker-compose.yml" || filepath.Ext(filename) == ".yaml" || filepath.Ext(filename) == ".yml":
		return "compose"
	case filename == "Dockerfile":
		return "dockerfile"
	default:
		return "text"
	}
}

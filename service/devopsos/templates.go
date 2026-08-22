package devopsos

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"
	"gopkg.in/yaml.v3"
)

type TemplatesService struct {
	storage *StorageManager
}

var GlobalTemplates *TemplatesService

func InitTemplates(storage *StorageManager) *TemplatesService {
	ts := &TemplatesService{storage: storage}
	GlobalTemplates = ts

	// Initialize default starter templates if none exist
	var count int64
	storage.DB.Model(&Template{}).Count(&count)
	if count == 0 {
		_ = ts.seedDefaultTemplates()
	}

	return ts
}

func (ts *TemplatesService) ListTemplates() ([]Template, error) {
	var templates []Template
	if err := ts.storage.DB.Find(&templates).Error; err != nil {
		return nil, err
	}
	for i := range templates {
		_ = json.Unmarshal([]byte(templates[i].NodesJSON), &templates[i].Nodes)
		_ = json.Unmarshal([]byte(templates[i].ConnsJSON), &templates[i].Connections)
	}
	return templates, nil
}

func (ts *TemplatesService) GetTemplate(id string) (*Template, error) {
	var template Template
	if err := ts.storage.DB.First(&template, "id = ?", id).Error; err != nil {
		return nil, err
	}
	_ = json.Unmarshal([]byte(template.NodesJSON), &template.Nodes)
	_ = json.Unmarshal([]byte(template.ConnsJSON), &template.Connections)
	return &template, nil
}

func (ts *TemplatesService) SaveAsTemplate(projectID, name, description string) (*Template, error) {
	var project CanonicalProject
	if err := ts.storage.DB.First(&project, "id = ?", projectID).Error; err != nil {
		return nil, err
	}

	if name == "" {
		name = fmt.Sprintf("Template from %s", project.Name)
	}

	tmplID := fmt.Sprintf("tmpl-%s", uuid.New().String()[:8])
	tmpl := Template{
		ID:          tmplID,
		Name:        name,
		Description: description,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		NodesJSON:   project.NodesJSON,
		ConnsJSON:   project.ConnsJSON,
	}

	_ = json.Unmarshal([]byte(project.NodesJSON), &tmpl.Nodes)
	_ = json.Unmarshal([]byte(project.ConnsJSON), &tmpl.Connections)

	if err := ts.storage.DB.Create(&tmpl).Error; err != nil {
		return nil, err
	}

	// Persist template YAML file
	tmplDir := ts.storage.GetTemplatePath(tmplID)
	_ = os.MkdirAll(tmplDir, 0755)
	yamlBytes, err := yaml.Marshal(tmpl)
	if err == nil {
		_ = os.WriteFile(fmt.Sprintf("%s/template.yaml", tmplDir), yamlBytes, 0644)
	}

	return &tmpl, nil
}

func (ts *TemplatesService) DeleteTemplate(id string) error {
	tmplDir := ts.storage.GetTemplatePath(id)
	_ = os.RemoveAll(tmplDir)
	return ts.storage.DB.Delete(&Template{}, "id = ?", id).Error
}

func (ts *TemplatesService) seedDefaultTemplates() error {
	starterTmpl := Template{
		ID:          "tmpl-starter-cicd-iac",
		Name:        "Standard CI/CD & Cloud Infrastructure",
		Description: "Full stack orchestration with GitHub triggers, Jenkins CI pipeline, Docker build/push, and Terraform AWS deployment.",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Nodes: []Node{
			{
				ID:        "node-gh-default",
				Type:      NodeTypeGitHub,
				Label:     "GitHub Repository",
				PositionX: 100,
				PositionY: 120,
				Status:    "ready",
				Config: map[string]interface{}{
					"repo_url": "https://github.com/my-org/core-service.git",
					"branch":   "main",
				},
				Variables: map[string]string{},
			},
			{
				ID:        "node-jenkins-default",
				Type:      NodeTypeJenkins,
				Label:     "Jenkins Master Pipeline",
				PositionX: 420,
				PositionY: 120,
				Status:    "ready",
				Config: map[string]interface{}{
					"jenkins_url": "http://localhost:8080",
					"job_name":    "main-build",
				},
				Variables: map[string]string{
					"APP_ENV": "production",
				},
			},
			{
				ID:        "node-docker-default",
				Type:      NodeTypeDocker,
				Label:     "Docker Application",
				PositionX: 780,
				PositionY: 60,
				Status:    "ready",
				Config: map[string]interface{}{
					"image_name": "my-app-image",
					"tag":        "latest",
					"ports":      "8080:80",
				},
				Variables: map[string]string{},
			},
			{
				ID:        "node-tf-default",
				Type:      NodeTypeTerraform,
				Label:     "Terraform AWS Stack",
				PositionX: 780,
				PositionY: 260,
				Status:    "ready",
				Config: map[string]interface{}{
					"provider": "aws",
					"region":   "us-east-1",
				},
				Variables: map[string]string{},
			},
		},
		Connections: []Connection{
			{
				ID:             "conn-1",
				Source:         "node-gh-default",
				Target:         "node-jenkins-default",
				ConnectionType: ConnGitHubToJenkinsPush,
				Label:          "Trigger on push",
			},
			{
				ID:             "conn-2",
				Source:         "node-jenkins-default",
				Target:         "node-docker-default",
				ConnectionType: ConnJenkinsToDockerBuildPush,
				Label:          "Build & push image",
			},
			{
				ID:             "conn-3",
				Source:         "node-jenkins-default",
				Target:         "node-tf-default",
				ConnectionType: ConnJenkinsToTerraformApply,
				Label:          "Apply",
			},
		},
	}

	nodesJSON, _ := json.Marshal(starterTmpl.Nodes)
	connsJSON, _ := json.Marshal(starterTmpl.Connections)
	starterTmpl.NodesJSON = string(nodesJSON)
	starterTmpl.ConnsJSON = string(connsJSON)

	return ts.storage.DB.Create(&starterTmpl).Error
}

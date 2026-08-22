package devopsos

import (
	"time"
)

// Node types supported in v1
const (
	NodeTypeGitHub    = "github"
	NodeTypeDocker    = "docker"
	NodeTypeJenkins   = "jenkins"
	NodeTypeTerraform = "terraform"
)

// Connection types supported in v1
const (
	// GitHub -> Jenkins
	ConnGitHubToJenkinsPush    = "github_to_jenkins_push"
	ConnGitHubToJenkinsPR      = "github_to_jenkins_pr"
	ConnGitHubToJenkinsTag     = "github_to_jenkins_tag"
	ConnGitHubToJenkinsManual  = "github_to_jenkins_manual"

	// Jenkins -> Docker
	ConnJenkinsToDockerBuild      = "jenkins_to_docker_build"
	ConnJenkinsToDockerBuildPush  = "jenkins_to_docker_build_push"
	ConnJenkinsToDockerRun        = "jenkins_to_docker_run"
	ConnJenkinsToDockerStop       = "jenkins_to_docker_stop"

	// Jenkins -> Terraform
	ConnJenkinsToTerraformPlan         = "jenkins_to_terraform_plan"
	ConnJenkinsToTerraformApply        = "jenkins_to_terraform_apply"
	ConnJenkinsToTerraformApplyApprove = "jenkins_to_terraform_apply_approve"
	ConnJenkinsToTerraformDestroy      = "jenkins_to_terraform_destroy"
)

// Credential types in v1
const (
	CredTypeSSHKey   = "ssh_key"
	CredTypePassword = "password"
	CredTypeToken    = "token"
)

// RawFile holds generated or user-owned file state
type RawFile struct {
	Filename     string    `json:"filename" yaml:"filename"`
	FileType     string    `json:"file_type" yaml:"file_type"` // jenkinsfile, hcl, yaml, dockerfile
	Content      string    `json:"content" yaml:"content"`
	UserOwned    bool      `json:"user_owned" yaml:"user_owned"`
	LastModified time.Time `json:"last_modified" yaml:"last_modified"`
}

// Node represents a tool node on the canvas
type Node struct {
	ID        string                 `json:"id" yaml:"id"`
	Type      string                 `json:"type" yaml:"type"` // github, docker, jenkins, terraform
	Label     string                 `json:"label" yaml:"label"`
	PositionX float64                `json:"position_x" yaml:"position_x"`
	PositionY float64                `json:"position_y" yaml:"position_y"`
	Config    map[string]interface{} `json:"config" yaml:"config"`
	Variables map[string]string      `json:"variables" yaml:"variables"`
	Status    string                 `json:"status" yaml:"status"` // unconfigured, ready, running, stopped, error
	Version   string                 `json:"version,omitempty" yaml:"version,omitempty"`
	RawFiles  map[string]RawFile     `json:"raw_files,omitempty" yaml:"raw_files,omitempty"`
}

// Connection represents a directed wire between two nodes
type Connection struct {
	ID              string `json:"id" yaml:"id"`
	Source          string `json:"source" yaml:"source"` // source node ID
	Target          string `json:"target" yaml:"target"` // target node ID
	ConnectionType  string `json:"connection_type" yaml:"connection_type"`
	Label           string `json:"label" yaml:"label"`
	CustomStageCode string `json:"custom_stage_code,omitempty" yaml:"custom_stage_code,omitempty"`
	UserOwned       bool   `json:"user_owned" yaml:"user_owned"`
}

// CanonicalProject is the persistent canonical model for a project
type CanonicalProject struct {
	ID          string                 `json:"id" yaml:"id" gorm:"primaryKey"`
	Name        string                 `json:"name" yaml:"name"`
	Description string                 `json:"description" yaml:"description"`
	CreatedAt   time.Time              `json:"created_at" yaml:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at" yaml:"updated_at"`
	Nodes       []Node                 `json:"nodes" yaml:"nodes" gorm:"-"`
	Connections []Connection           `json:"connections" yaml:"connections" gorm:"-"`
	RawFiles    map[string]RawFile     `json:"raw_files" yaml:"raw_files" gorm:"-"`
	Status      string                 `json:"status" yaml:"status"`
	Version     string                 `json:"version" yaml:"version"`
	Metadata    map[string]interface{} `json:"metadata,omitempty" yaml:"metadata,omitempty" gorm:"-"`
	NodesJSON   string                 `json:"-" yaml:"-" gorm:"type:text"`
	ConnsJSON   string                 `json:"-" yaml:"-" gorm:"type:text"`
	FilesJSON   string                 `json:"-" yaml:"-" gorm:"type:text"`
}

// Template represents a saved project template
type Template struct {
	ID          string       `json:"id" yaml:"id" gorm:"primaryKey"`
	Name        string       `json:"name" yaml:"name"`
	Description string       `json:"description" yaml:"description"`
	CreatedAt   time.Time    `json:"created_at" yaml:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at" yaml:"updated_at"`
	Nodes       []Node       `json:"nodes" yaml:"nodes" gorm:"-"`
	Connections []Connection `json:"connections" yaml:"connections" gorm:"-"`
	NodesJSON   string       `json:"-" yaml:"-" gorm:"type:text"`
	ConnsJSON   string       `json:"-" yaml:"-" gorm:"type:text"`
}

// Credential represents encrypted credential metadata
type Credential struct {
	ID             string    `json:"id" gorm:"primaryKey"`
	Name           string    `json:"name"`
	Type           string    `json:"type"` // ssh_key, password, token
	Description    string    `json:"description"`
	EncryptedValue string    `json:"-"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// CredentialRequest payload for adding/updating credentials
type CredentialRequest struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
	Value       string `json:"value"`
}

// AppManifest represents an application in the App Store
type AppManifest struct {
	ID             string                 `json:"id" yaml:"id"`
	Name           string                 `json:"name" yaml:"name"`
	Category       string                 `json:"category" yaml:"category"`
	Icon           string                 `json:"icon" yaml:"icon"`
	Description    string                 `json:"description" yaml:"description"`
	VersionOptions []string               `json:"version_options" yaml:"version_options"`
	Install        AppInstallConfig       `json:"install" yaml:"install"`
	Dashboard      AppDashboardConfig     `json:"dashboard" yaml:"dashboard"`
	Node           AppNodeConfig          `json:"node" yaml:"node"`
	Connections    AppConnectionsConfig   `json:"connections" yaml:"connections"`
	Installed      bool                   `json:"installed" yaml:"installed"`
	InstallType    string                 `json:"install_type,omitempty" yaml:"install_type,omitempty"` // docker or native
	Status         string                 `json:"status,omitempty" yaml:"status,omitempty"`
	RunningPort    int                    `json:"running_port,omitempty" yaml:"running_port,omitempty"`
}

type AppInstallConfig struct {
	Docker *DockerInstallConfig `json:"docker,omitempty" yaml:"docker,omitempty"`
	Native *NativeInstallConfig `json:"native,omitempty" yaml:"native,omitempty"`
}

type DockerInstallConfig struct {
	ComposeFile string `json:"compose_file" yaml:"compose_file"`
	Image       string `json:"image" yaml:"image"`
}

type NativeInstallConfig struct {
	Type            string `json:"type" yaml:"type"` // apt-simple or script
	Packages        []string `json:"packages,omitempty" yaml:"packages,omitempty"`
	InstallScript   string `json:"install_script,omitempty" yaml:"install_script,omitempty"`
	UninstallScript string `json:"uninstall_script,omitempty" yaml:"uninstall_script,omitempty"`
}

type AppDashboardConfig struct {
	URLPattern *string `json:"url_pattern" yaml:"url_pattern"`
}

type AppNodeConfig struct {
	ConfigSchema string `json:"config_schema,omitempty" yaml:"config_schema,omitempty"`
	RawFileType  string `json:"raw_file_type" yaml:"raw_file_type"`
}

type AppConnectionsConfig struct {
	CanTrigger        []string `json:"can_trigger" yaml:"can_trigger"`
	CanBeTriggeredBy []string `json:"can_be_triggered_by" yaml:"can_be_triggered_by"`
}

// Batch install structures
type BatchInstallRequest struct {
	AppIDs      []string `json:"app_ids"`
	InstallType string   `json:"install_type"` // docker or native (default native/script where applicable)
}

type BatchInstallItemStatus struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"` // apt-simple or script or docker
	Status    string `json:"status"` // pending, running, success, failed
	Message   string `json:"message"`
	ExitCode  int    `json:"exit_code"`
	StartedAt *time.Time `json:"started_at,omitempty"`
	EndedAt   *time.Time `json:"ended_at,omitempty"`
}

type BatchInstallJob struct {
	JobID     string                   `json:"job_id"`
	Status    string                   `json:"status"` // queued, running, completed, partially_failed
	Items     []BatchInstallItemStatus `json:"items"`
	Logs      string                   `json:"logs"`
	CreatedAt time.Time                `json:"created_at"`
}

// Publish/Execution Run Log
type ExecutionJob struct {
	ID        string            `json:"id"`
	ProjectID string            `json:"project_id"`
	Status    string            `json:"status"` // running, success, failed
	Stages    []ExecutionStage  `json:"stages"`
	Logs      string            `json:"logs"`
	StartedAt time.Time         `json:"started_at"`
	EndedAt   *time.Time        `json:"ended_at,omitempty"`
}

type ExecutionStage struct {
	NodeID    string     `json:"node_id"`
	NodeType  string     `json:"node_type"`
	Name      string     `json:"name"`
	Command   string     `json:"command"`
	Status    string     `json:"status"` // pending, running, success, failed
	Logs      string     `json:"logs"`
	StartedAt *time.Time `json:"started_at,omitempty"`
	EndedAt   *time.Time `json:"ended_at,omitempty"`
}

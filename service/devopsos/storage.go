package devopsos

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type StorageManager struct {
	BasePath        string
	DatabasePath    string
	ProjectsPath    string
	TemplatesPath   string
	EnvironmentsPath string
	AppsPath        string
	LogsPath        string
	CachePath       string
	InstalledPath   string
	DB              *gorm.DB
}

var GlobalStorage *StorageManager

// InitStorage initializes the storage structure according to PRD §13
func InitStorage(customBaseDir string) (*StorageManager, error) {
	baseDir := customBaseDir
	if baseDir == "" {
		// Prefer /var/lib/devopsos if writable, otherwise use user's home ~/.devopsos
		if os.Geteuid() == 0 || isDirectoryWritable("/var/lib") {
			baseDir = "/var/lib/devopsos"
		} else {
			home, err := os.UserHomeDir()
			if err != nil {
				baseDir = "./devopsos-data"
			} else {
				baseDir = filepath.Join(home, ".devopsos")
			}
		}
	}

	sm := &StorageManager{
		BasePath:         baseDir,
		DatabasePath:     filepath.Join(baseDir, "database"),
		ProjectsPath:     filepath.Join(baseDir, "projects"),
		TemplatesPath:    filepath.Join(baseDir, "templates"),
		EnvironmentsPath: filepath.Join(baseDir, "environments"),
		AppsPath:         filepath.Join(baseDir, "apps"),
		LogsPath:         filepath.Join(baseDir, "logs"),
		CachePath:        filepath.Join(baseDir, "cache"),
		InstalledPath:    filepath.Join(baseDir, "installed"),
	}

	dirs := []string{
		sm.BasePath,
		sm.DatabasePath,
		sm.ProjectsPath,
		sm.TemplatesPath,
		sm.EnvironmentsPath,
		sm.AppsPath,
		sm.LogsPath,
		sm.CachePath,
		sm.InstalledPath,
	}

	for _, d := range dirs {
		if err := os.MkdirAll(d, 0755); err != nil {
			return nil, fmt.Errorf("failed to create directory %s: %w", d, err)
		}
	}

	// Initialize SQLite database
	dbFile := filepath.Join(sm.DatabasePath, "platform.db")
	db, err := gorm.Open(sqlite.Open(dbFile), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to open database at %s: %w", dbFile, err)
	}

	// Auto-migrate tables
	if err := db.AutoMigrate(&CanonicalProject{}, &Template{}, &Credential{}); err != nil {
		return nil, fmt.Errorf("failed to auto-migrate database: %w", err)
	}

	sm.DB = db
	GlobalStorage = sm
	return sm, nil
}

func (sm *StorageManager) GetProjectPath(projectID string) string {
	return filepath.Join(sm.ProjectsPath, projectID)
}

func (sm *StorageManager) GetProjectGeneratedPath(projectID string) string {
	return filepath.Join(sm.ProjectsPath, projectID, "generated")
}

func (sm *StorageManager) GetProjectCustomPath(projectID string) string {
	return filepath.Join(sm.ProjectsPath, projectID, "custom")
}

func (sm *StorageManager) GetProjectModelFilePath(projectID string) string {
	return filepath.Join(sm.ProjectsPath, projectID, "project.yaml")
}

func (sm *StorageManager) GetTemplatePath(templateID string) string {
	return filepath.Join(sm.TemplatesPath, templateID)
}

func (sm *StorageManager) GetInstalledManifestPath(toolID string) string {
	return filepath.Join(sm.InstalledPath, fmt.Sprintf("%s.manifest", toolID))
}

func isDirectoryWritable(path string) bool {
	testFile := filepath.Join(path, ".writable_test")
	if err := os.WriteFile(testFile, []byte("test"), 0600); err != nil {
		return false
	}
	_ = os.Remove(testFile)
	return true
}

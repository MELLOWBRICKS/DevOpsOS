package devopsos_route

import (
	"fmt"
	"net/http"
	"runtime"
	"time"

	"github.com/IceWhaleTech/CasaOS/service/devopsos"
	"github.com/labstack/echo/v4"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

var lastNetStats []net.IOCountersStat
var lastNetTime time.Time

func RegisterRoutes(e *echo.Echo) {
	g := e.Group("/v1/devopsos")

	// System / Hardware Stats (Reused & Enhanced monitoring widgets per PRD §5 & wireframe)
	g.GET("/sys/stats", getSystemStats)

	// Projects Endpoints
	g.GET("/projects", listProjects)
	g.POST("/projects", createProject)
	g.GET("/projects/:id", getProject)
	g.PUT("/projects/:id", updateProject)
	g.DELETE("/projects/:id", deleteProject)
	g.POST("/projects/:id/generate", generateProjectCode)
	g.PUT("/projects/:id/files/:filename", updateRawFile)
	g.POST("/projects/:id/files/:filename/reset", resetToManaged)
	g.POST("/projects/:id/save-template", saveProjectAsTemplate)
	g.POST("/projects/:id/publish", publishProject)
	g.GET("/jobs/:id", getJobStatus)

	// Templates Endpoints
	g.GET("/templates", listTemplates)
	g.GET("/templates/:id", getTemplate)
	g.DELETE("/templates/:id", deleteTemplate)

	// Credentials / Environments Vault Endpoints
	g.GET("/credentials", listCredentials)
	g.POST("/credentials", createCredential)
	g.PUT("/credentials/:id", updateCredential)
	g.DELETE("/credentials/:id", deleteCredential)

	// App Store Endpoints
	g.GET("/apps", listApps)
	g.GET("/apps/:id", getApp)
	g.GET("/apps/:id/dashboard", getAppDashboard)
	g.POST("/apps/batch-install", startBatchInstall)
	g.GET("/apps/batch-install/:id", getBatchInstallStatus)
	g.POST("/apps/:id/uninstall", uninstallApp)
}

// System monitoring handler providing real system metrics for widgets
func getSystemStats(c echo.Context) error {
	// CPU
	cpuPercentages, _ := cpu.Percent(200*time.Millisecond, false)
	cpuPercent := 0.0
	if len(cpuPercentages) > 0 {
		cpuPercent = cpuPercentages[0]
	}

	// Memory
	vm, _ := mem.VirtualMemory()
	memUsedGB := float64(vm.Used) / (1024 * 1024 * 1024)
	memTotalGB := float64(vm.Total) / (1024 * 1024 * 1024)
	memPercent := vm.UsedPercent

	// Disk
	d, _ := disk.Usage("/")
	diskUsedGB := float64(d.Used) / (1024 * 1024 * 1024)
	diskTotalGB := float64(d.Total) / (1024 * 1024 * 1024)
	diskPercent := d.UsedPercent

	// Network
	netIO, _ := net.IOCounters(false)
	var rxBytesPerSec, txBytesPerSec uint64
	now := time.Now()
	if len(netIO) > 0 && len(lastNetStats) > 0 && !lastNetTime.IsZero() {
		durationSec := now.Sub(lastNetTime).Seconds()
		if durationSec > 0 {
			rxBytesPerSec = uint64(float64(netIO[0].BytesRecv-lastNetStats[0].BytesRecv) / durationSec)
			txBytesPerSec = uint64(float64(netIO[0].BytesSent-lastNetStats[0].BytesSent) / durationSec)
		}
	}
	lastNetStats = netIO
	lastNetTime = now

	return c.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"os":       runtime.GOOS,
			"arch":     runtime.GOARCH,
			"num_cpu":  runtime.NumCPU(),
			"cpu_percent": fmt.Sprintf("%.1f", cpuPercent),
			"mem": map[string]interface{}{
				"used_gb":  fmt.Sprintf("%.1f", memUsedGB),
				"total_gb": fmt.Sprintf("%.1f", memTotalGB),
				"percent":  fmt.Sprintf("%.1f", memPercent),
			},
			"disk": map[string]interface{}{
				"used_gb":  fmt.Sprintf("%.1f", diskUsedGB),
				"total_gb": fmt.Sprintf("%.1f", diskTotalGB),
				"percent":  fmt.Sprintf("%.1f", diskPercent),
			},
			"network": map[string]interface{}{
				"rx_bytes_sec": rxBytesPerSec,
				"tx_bytes_sec": txBytesPerSec,
				"rx_kb_sec":    fmt.Sprintf("%.1f", float64(rxBytesPerSec)/1024.0),
				"tx_kb_sec":    fmt.Sprintf("%.1f", float64(txBytesPerSec)/1024.0),
			},
			"timestamp": time.Now().Format(time.Kitchen),
		},
	})
}

// Project Handlers
func listProjects(c echo.Context) error {
	projects, err := devopsos.GlobalProjects.ListProjects()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "message": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"success": true, "data": projects})
}

func createProject(c echo.Context) error {
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		TemplateID  string `json:"template_id"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"success": false, "message": "invalid request body"})
	}

	p, err := devopsos.GlobalProjects.CreateProject(req.Name, req.Description, req.TemplateID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "message": err.Error()})
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{"success": true, "data": p})
}

func getProject(c echo.Context) error {
	id := c.Param("id")
	p, err := devopsos.GlobalProjects.GetProject(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{"success": false, "message": "project not found"})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"success": true, "data": p})
}

func updateProject(c echo.Context) error {
	id := c.Param("id")
	var req devopsos.CanonicalProject
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"success": false, "message": "invalid request body"})
	}

	p, err := devopsos.GlobalProjects.UpdateProject(id, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "message": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"success": true, "data": p})
}

func deleteProject(c echo.Context) error {
	id := c.Param("id")
	if err := devopsos.GlobalProjects.DeleteProject(id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "message": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"success": true})
}

func generateProjectCode(c echo.Context) error {
	id := c.Param("id")
	p, err := devopsos.GlobalProjects.GetProject(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{"success": false, "message": "project not found"})
	}

	if err := devopsos.GlobalProjects.GenerateProjectCode(p); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "message": err.Error()})
	}
	_ = devopsos.GlobalProjects.SaveProject(p)

	return c.JSON(http.StatusOK, map[string]interface{}{"success": true, "data": p.RawFiles})
}

func updateRawFile(c echo.Context) error {
	projectID := c.Param("id")
	filename := c.Param("filename")

	var req struct {
		Content string `json:"content"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"success": false, "message": "invalid request body"})
	}

	file, err := devopsos.GlobalProjects.UpdateRawFile(projectID, filename, req.Content)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "message": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"success": true, "data": file})
}

func resetToManaged(c echo.Context) error {
	projectID := c.Param("id")
	filename := c.Param("filename")

	file, err := devopsos.GlobalProjects.ResetToManaged(projectID, filename)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "message": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"success": true, "data": file})
}

func saveProjectAsTemplate(c echo.Context) error {
	id := c.Param("id")
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	_ = c.Bind(&req)

	tmpl, err := devopsos.GlobalTemplates.SaveAsTemplate(id, req.Name, req.Description)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "message": err.Error()})
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{"success": true, "data": tmpl})
}

func publishProject(c echo.Context) error {
	id := c.Param("id")
	job, err := devopsos.GlobalRunner.RunProject(id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "message": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"success": true, "data": job})
}

func getJobStatus(c echo.Context) error {
	id := c.Param("id")
	job, err := devopsos.GlobalRunner.GetJob(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{"success": false, "message": "job not found"})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"success": true, "data": job})
}

// Templates Handlers
func listTemplates(c echo.Context) error {
	list, err := devopsos.GlobalTemplates.ListTemplates()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "message": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"success": true, "data": list})
}

func getTemplate(c echo.Context) error {
	id := c.Param("id")
	t, err := devopsos.GlobalTemplates.GetTemplate(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{"success": false, "message": "template not found"})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"success": true, "data": t})
}

func deleteTemplate(c echo.Context) error {
	id := c.Param("id")
	if err := devopsos.GlobalTemplates.DeleteTemplate(id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "message": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"success": true})
}

// Credentials Handlers
func listCredentials(c echo.Context) error {
	creds, err := devopsos.GlobalVault.ListCredentials()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "message": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"success": true, "data": creds})
}

func createCredential(c echo.Context) error {
	var req devopsos.CredentialRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"success": false, "message": "invalid request body"})
	}

	cred, err := devopsos.GlobalVault.CreateCredential(req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "message": err.Error()})
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{"success": true, "data": cred})
}

func updateCredential(c echo.Context) error {
	id := c.Param("id")
	var req devopsos.CredentialRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"success": false, "message": "invalid request body"})
	}

	cred, err := devopsos.GlobalVault.UpdateCredential(id, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "message": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"success": true, "data": cred})
}

func deleteCredential(c echo.Context) error {
	id := c.Param("id")
	if err := devopsos.GlobalVault.DeleteCredential(id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "message": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"success": true})
}

// App Store Handlers
func listApps(c echo.Context) error {
	apps := devopsos.GlobalAppStore.ListStoreApps()
	return c.JSON(http.StatusOK, map[string]interface{}{"success": true, "data": apps})
}

func getApp(c echo.Context) error {
	id := c.Param("id")
	app, err := devopsos.GlobalAppStore.GetApp(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{"success": false, "message": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"success": true, "data": app})
}

func getAppDashboard(c echo.Context) error {
	id := c.Param("id")
	url, err := devopsos.GlobalAppStore.ResolveDashboardURL(id, c.Request().Host)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"success": false, "message": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"success": true, "data": map[string]string{"url": url}})
}

func startBatchInstall(c echo.Context) error {
	var req devopsos.BatchInstallRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"success": false, "message": "invalid request body"})
	}

	job, err := devopsos.GlobalAppStore.StartBatchInstall(req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "message": err.Error()})
	}
	return c.JSON(http.StatusAccepted, map[string]interface{}{"success": true, "data": job})
}

func getBatchInstallStatus(c echo.Context) error {
	id := c.Param("id")
	job, err := devopsos.GlobalAppStore.GetJob(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{"success": false, "message": "job not found"})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"success": true, "data": job})
}

func uninstallApp(c echo.Context) error {
	id := c.Param("id")
	if err := devopsos.GlobalAppStore.UninstallApp(id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "message": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"success": true})
}

package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/IceWhaleTech/CasaOS/route/v1/devopsos"
	"github.com/IceWhaleTech/CasaOS/service/devopsos"
	"github.com/labstack/echo/v4"
	echo_middleware "github.com/labstack/echo/v4/middleware"
)

func main() {
	portFlag := flag.String("port", "8080", "Port to bind HTTP server")
	hostFlag := flag.String("host", "0.0.0.0", "Host to bind HTTP server")
	dataDirFlag := flag.String("data-dir", "", "Custom data storage directory (default /var/lib/devopsos or ~/.devopsos)")
	uiDirFlag := flag.String("ui-dir", "./ui/dist", "Path to frontend UI dist folder")
	flag.Parse()

	fmt.Println("=====================================================")
	fmt.Println("       🚀 DevOpsOS — Linux-First DevOps OS           ")
	fmt.Println("=====================================================")

	// 1. Initialize Storage Architecture (PRD §13)
	storage, err := devopsos.InitStorage(*dataDirFlag)
	if err != nil {
		fmt.Printf("[FATAL] Failed to initialize storage: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("[STORAGE] Base directory: %s\n", storage.BasePath)
	fmt.Printf("[DATABASE] SQLite platform.db initialized at: %s\n", storage.DatabasePath)

	// 2. Initialize Credential Vault (PRD §8)
	vault, err := devopsos.InitVault(storage)
	if err != nil {
		fmt.Printf("[FATAL] Failed to initialize vault: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("[VAULT] Credential vault initialized with AES-256-GCM encryption.")

	// 3. Initialize Projects Service (PRD §7)
	projects := devopsos.InitProjects(storage)
	fmt.Println("[PROJECTS] Canonical project manager & deterministic code generators ready.")

	// 4. Initialize Templates Service (PRD §10)
	devopsos.InitTemplates(storage)
	fmt.Println("[TEMPLATES] Template catalog initialized.")

	// 5. Initialize App Store Service (PRD §6)
	devopsos.InitAppStore(storage)
	fmt.Println("[APPSTORE] App store with Docker & native script install queues ready.")

	// 6. Initialize Local Runner (PRD §12)
	devopsos.InitRunner(storage, projects, vault)
	fmt.Println("[RUNNER] Local publish and execution runner ready.")

	// 7. Configure Web Server
	e := echo.New()
	e.HideBanner = true

	e.Use(echo_middleware.CORSWithConfig(echo_middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders: []string{"*"},
	}))
	e.Use(echo_middleware.Gzip())
	e.Use(echo_middleware.Recover())

	// Register DevOpsOS API routes
	devopsos_route.RegisterRoutes(e)

	// Serve Static UI Assets with Single Page Application (SPA) fallback
	uiDir := *uiDirFlag
	if absUiDir, err := filepath.Abs(uiDir); err == nil {
		if _, err := os.Stat(filepath.Join(absUiDir, "index.html")); err == nil {
			e.Use(echo_middleware.StaticWithConfig(echo_middleware.StaticConfig{
				Root:   absUiDir,
				Index:  "index.html",
				HTML5:  true,
				Browse: false,
			}))
			fmt.Printf("[UI] Serving frontend UI from %s\n", absUiDir)
		}
	}

	addr := fmt.Sprintf("%s:%s", *hostFlag, *portFlag)
	fmt.Printf("[SERVER] DevOpsOS listening on http://%s\n", addr)
	fmt.Printf("[SERVER] Open in browser: http://localhost:%s\n", *portFlag)
	fmt.Println("=====================================================")

	if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
		fmt.Printf("[FATAL] Server error: %v\n", err)
	}
}

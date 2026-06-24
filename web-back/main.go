package main

import (
	"log"
	"os"
	"path/filepath"

	"nettools-backend/controllers"
	"nettools-backend/db"

	beego "github.com/beego/beego/v2/server/web"
)

func main() {
	os.MkdirAll("uploads", 0755)
	os.MkdirAll("file", 0755)

	beego.BConfig.MaxMemory = 1 << 27  // 128MB for chunk uploads
	beego.BConfig.CopyRequestBody = true

	if err := db.Init("data.db"); err != nil {
		log.Fatalf("DB init: %v", err)
	}
	defer db.DB.Close()

	// API routes
	beego.Router("/api/settings", &controllers.SettingsController{}, "get:Get;post:Save")
	beego.Router("/api/projects", &controllers.ProjectController{}, "post:Create;get:List")
	beego.Router("/api/projects/:id", &controllers.ProjectController{}, "get:Detail;delete:Delete")
	beego.Router("/api/plugins", &controllers.PluginController{}, "get:List")
	beego.Router("/api/execute", &controllers.ExecuteController{}, "post:Run")
	beego.Router("/api/task/:id", &controllers.TaskController{}, "delete:Delete")
	beego.Router("/api/task/:id/files", &controllers.TaskController{}, "get:Files")
	beego.Router("/api/download/:taskId/:filename", &controllers.TaskController{}, "get:Download")
	beego.Router("/api/upload/init", &controllers.UploadInitController{}, "post:Post")
	beego.Router("/api/upload/chunk", &controllers.UploadChunkController{}, "post:Post")
	beego.Router("/api/upload/complete", &controllers.UploadCompleteController{}, "post:Post")
	beego.Router("/api/upload/progress/:uploadId", &controllers.UploadProgressController{}, "get:Get")
	beego.Router("/api/upload/:filename", &controllers.FileController{}, "get:Serve")
	// Vue SPA static files — resolve dist/ relative to executable, not CWD
	exePath, _ := os.Executable()
	exeDir := filepath.Dir(exePath)
	distDir := filepath.Join(exeDir, "dist")
	if _, err := os.Stat(distDir); os.IsNotExist(err) {
		// Fallback: old layout with ../web-front/dist
		distDir, _ = filepath.Abs("../web-front/dist")
	}
	beego.SetStaticPath("/assets", filepath.Join(distDir, "assets"))
	beego.SetStaticPath("/", distDir)
	controllers.RegisterSPAFallback(distDir)

	log.Printf("Server on http://localhost:8080 | Dist: %s", distDir)
	beego.Run(":8080")
}

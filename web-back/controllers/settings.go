package controllers

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"nettools-backend/db"

	beego "github.com/beego/beego/v2/server/web"
)

type SettingsController struct{ beego.Controller }

func (c *SettingsController) Get() {
	data, err := db.GetAllSettings()
	if err != nil {
		c.Data["json"] = map[string]string{}
		c.ServeJSON()
		return
	}
	c.Ctx.Output.Header("Content-Type", "application/json")
	c.Ctx.Output.Body(data)
}

func (c *SettingsController) Save() {
	var settings map[string]string
	body := c.Ctx.Input.RequestBody
	json.Unmarshal(body, &settings)
	db.SaveSettings(settings)
	c.Data["json"] = map[string]string{"message": "已保存"}
	c.ServeJSON()
}

type ProjectController struct{ beego.Controller }

func (c *ProjectController) Create() {
	filePath := c.GetString("file_path")
	if filePath == "" {
		c.Data["json"] = map[string]string{"error": "缺少 file_path"}
		c.ServeJSON()
		return
	}
	// Check file exists
	info, err := os.Stat(filePath)
	if err != nil {
		c.Data["json"] = map[string]string{"error": "文件不存在: " + filePath}
		c.ServeJSON()
		return
	}
	filename := filepath.Base(filePath)
	id, err := db.InsertProject(filePath, filename, info.Size())
	if err != nil {
		c.Data["json"] = map[string]string{"error": err.Error()}
		c.ServeJSON()
		return
	}
	proj, _ := db.GetProject(int(id))
	c.Data["json"] = map[string]interface{}{"project": proj}
	c.ServeJSON()
}

func (c *ProjectController) List() {
	projects, err := db.ListProjects()
	if err != nil {
		projects = []db.Project{}
	}
	c.Data["json"] = map[string]interface{}{"projects": projects}
	c.ServeJSON()
}

func (c *ProjectController) Detail() {
	id, _ := strconv.Atoi(c.Ctx.Input.Param(":id"))
	proj, err := db.GetProject(id)
	if err != nil {
		c.Data["json"] = map[string]string{"error": "项目不存在"}
		c.ServeJSON()
		return
	}
	tasks, _ := db.GetTasksByProject(id)
	if tasks == nil {
		tasks = []db.Task{}
	}
	c.Data["json"] = map[string]interface{}{"project": proj, "tasks": tasks}
	c.ServeJSON()
}

func (c *ProjectController) Delete() {
	id, _ := strconv.Atoi(c.Ctx.Input.Param(":id"))
	db.DeleteProject(id)
	c.Data["json"] = map[string]string{"message": "已删除"}
	c.ServeJSON()
}

// Ensure strings and json are referenced
var _ = strings.TrimSpace
var _ = json.Valid
var _ = fmt.Sprintf

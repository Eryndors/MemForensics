package controllers

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"nettools-backend/db"
	"nettools-backend/volatility"

	beego "github.com/beego/beego/v2/server/web"
)

type PluginController struct{ beego.Controller }

func (c *PluginController) List() {
	c.Data["json"] = allPlugins()
	c.ServeJSON()
}

type ExecuteController struct{ beego.Controller }

func (c *ExecuteController) Run() {
	var req struct {
		ProjectID  int                        `json:"project_id"`
		Tool       string                     `json:"tool"`
		Plugin     string                     `json:"plugin"`
		Parameters map[string]interface{}     `json:"parameters"`
		Advanced   volatility.AdvancedConfig  `json:"advanced"`
	}
	// Beego v2 BindJSON can be unreliable; parse manually
	body := c.Ctx.Input.RequestBody
	json.Unmarshal(body, &req)
	log.Printf("[execute] raw body: %s", string(body))
	log.Printf("[execute] PID=%d plugin=%s tool=%s", req.ProjectID, req.Plugin, req.Tool)

	if req.ProjectID == 0 {
		c.Data["json"] = map[string]string{"error": "缺少 project_id"}
		c.ServeJSON()
		return
	}

	p, err := db.GetProject(req.ProjectID)
	if err != nil {
		log.Printf("[execute] Project %d not found: %v", req.ProjectID, err)
		c.Data["json"] = map[string]string{"error": "项目不存在"}
		c.ServeJSON()
		return
	}
	if _, err := os.Stat(p.FilePath); os.IsNotExist(err) {
		c.Data["json"] = map[string]string{"error": "镜像文件已丢失"}
		c.ServeJSON()
		return
	}

	paramsJSON, _ := json.Marshal(req.Parameters)
	outDir := req.Advanced.OutputDir
	if outDir == "" {
		outDir = fmt.Sprintf("file/%d/%d", req.ProjectID, time.Now().UnixMilli())
	}
	os.MkdirAll(outDir, 0755)

	task := &db.Task{
		ProjectID:  req.ProjectID,
		Tool:       req.Tool,
		Plugin:     req.Plugin,
		Parameters: string(paramsJSON),
		Status:     "running",
	}
	tid, _ := db.InsertTask(task)
	task.ID = int(tid)

	py2 := db.GetSetting("py2_path")
	if py2 == "" { py2 = "python2" }
	py3 := db.GetSetting("py3_path")
	if py3 == "" { py3 = "python3" }
	vol3Exe := resolveVolPath(db.GetSetting("vol3_path"), "volatility3", "vol")
	vol2Exe := resolveVolPath(db.GetSetting("vol2_path"), "volatility2", "vol2")

	var result string
	var runErr error
	start := time.Now()

	if req.Tool == "vol2" {
		vol2Plugin, ok := volatility.GetVol2Plugin(req.Plugin)
		if !ok { vol2Plugin = req.Plugin }
		profile := req.Advanced.DTB
		if profile == "" { profile = "Win2008R2SP1x64" }
		cmdArgs := volatility.BuildVol2Command(p.FilePath, profile, vol2Plugin, req.Parameters, outDir)
		// Prepend python interpreter if vol2_path is a .py file
		exe := vol2Exe
		if strings.HasSuffix(vol2Exe, ".py") {
			cmdArgs = append([]string{vol2Exe}, cmdArgs...)
			exe = py2
		}
		log.Printf("[task %d] %s %s", tid, exe, strings.Join(cmdArgs, " "))
		result, runErr = volatility.RunVol(exe, cmdArgs)
	} else if manualName, ok := volatility.GetManualPluginName(req.Plugin); ok {
		log.Printf("[task %d] Manual: %s", tid, manualName)
		result, runErr = volatility.RunManual(p.FilePath, req.Plugin, py3)
	} else {
		cmdArgs := volatility.BuildVol3Command(p.FilePath, req.Plugin, req.Parameters, req.Advanced, outDir)
		exe := vol3Exe
		if strings.HasSuffix(vol3Exe, ".py") {
			cmdArgs = append([]string{vol3Exe}, cmdArgs...)
			exe = py3
		}
		log.Printf("[task %d] %s %s", tid, exe, strings.Join(cmdArgs, " "))
		result, runErr = volatility.RunVol(exe, cmdArgs)
	}
	// Clean vol2 output for safe JSON
	for _, ch := range []string{"\r", "\b", "\f", "\x1b"} {
		result = strings.ReplaceAll(result, ch, "")
	}
	result = strings.ReplaceAll(result, "\\", "/")
	// Remove ANSI escape sequences and other non-printable chars
	// Keep only: \n, \t, printable ASCII, and UTF-8
	var cleaned strings.Builder
	for _, r := range result {
		if r == '\n' || r == '\t' || (r >= 32 && r < 127) || r > 127 {
			cleaned.WriteRune(r)
		}
	}
	result = cleaned.String()

	dur := time.Since(start).Milliseconds()

	status := "done"
	errMsg := ""
	if runErr != nil {
		status = "error"
		errMsg = runErr.Error()
	}

	var outputFiles []db.OutputFile
	if status == "done" {
		entries, _ := os.ReadDir(outDir)
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			info, _ := e.Info()
			of := db.OutputFile{
				TaskID:   int(tid),
				Filename: e.Name(),
				FilePath: filepath.Join(outDir, e.Name()),
				FileSize: info.Size(),
			}
			db.InsertOutputFile(&of)
			outputFiles = append(outputFiles, of)
		}
	}

	db.UpdateTask(int(tid), status, result, errMsg, dur, outDir)
	task.Status = status
	task.Result = result
	task.OutputDir = outDir
	task.ErrorMsg = errMsg
	task.DurationMs = dur

	// Manual JSON to ensure proper escaping
	resp, _ := json.Marshal(map[string]interface{}{"task": task, "output_files": outputFiles})
	c.Ctx.Output.Header("Content-Type", "application/json")
	c.Ctx.Output.Body(resp)
}

type TaskController struct{ beego.Controller }

func (c *TaskController) Delete() {
	id, _ := strconv.Atoi(c.Ctx.Input.Param(":id"))
	t, _ := db.GetTask(id)
	if t != nil {
		os.RemoveAll(t.OutputDir)
	}
	db.DeleteTask(id)
	c.Data["json"] = map[string]string{"message": "已删除"}
	c.ServeJSON()
}

func (c *TaskController) Files() {
	id, _ := strconv.Atoi(c.Ctx.Input.Param(":id"))
	files, _ := db.GetOutputFiles(id)
	if files == nil {
		files = []db.OutputFile{}
	}
	c.Data["json"] = map[string]interface{}{"files": files}
	c.ServeJSON()
}

func (c *TaskController) Download() {
	taskID, _ := strconv.Atoi(c.Ctx.Input.Param(":taskId"))
	filename := c.Ctx.Input.Param(":filename")
	f, err := db.GetOutputFileByTaskAndName(taskID, filename)
	if err != nil {
		c.Data["json"] = map[string]string{"error": "文件不存在"}
		c.ServeJSON()
		return
	}
	c.Ctx.Output.Download(f.FilePath, f.Filename)
}

func allPlugins() []PluginDef {
	return []PluginDef{
		{Name: "banners", Category: "通用", OS: "通用", Description: "识别 PDB banner"},
		{Name: "isfinfo", Category: "通用", OS: "通用", Description: "ISF 符号文件信息"},
		{Name: "layerwriter", Category: "通用", OS: "通用", Description: "写出内存层", HasOutput: true},
		{Name: "yarascan", Category: "通用", OS: "通用", Description: "Yara 扫描", Parameters: []PluginParam{{Name: "yara_file", Flag: "--yara-file", Type: "string", Description: "规则文件"}}},
		{Name: "timeliner", Category: "通用", OS: "通用", Description: "时间线"},
		{Name: "vmscan", Category: "通用", OS: "通用", Description: "虚拟机扫描"},

		{Name: "windows.info", Category: "系统信息", OS: "Windows", Description: "系统基本信息"},
		{Name: "windows.verinfo", Category: "系统信息", OS: "Windows", Description: "版本信息"},
		{Name: "windows.kpcrs", Category: "系统信息", OS: "Windows", Description: "KPCR 结构"},
		{Name: "windows.crashinfo", Category: "系统信息", OS: "Windows", Description: "崩溃信息"},

		{Name: "windows.pslist", Category: "进程", OS: "Windows", Description: "进程列表", Parameters: []PluginParam{{Name: "pid", Flag: "--pid", Type: "int", Description: "过滤PID"}}},
		{Name: "windows.pstree", Category: "进程", OS: "Windows", Description: "进程树"},
		{Name: "windows.psscan", Category: "进程", OS: "Windows", Description: "物理进程扫描"},
		{Name: "windows.cmdline", Category: "进程", OS: "Windows", Description: "进程命令行"},
		{Name: "windows.consoles", Category: "进程", OS: "Windows", Description: "控制台历史"},
		{Name: "windows.dlllist", Category: "进程", OS: "Windows", Description: "DLL 列表"},
		{Name: "windows.handles", Category: "进程", OS: "Windows", Description: "句柄表"},
		{Name: "windows.threads", Category: "进程", OS: "Windows", Description: "线程列表"},
		{Name: "windows.getsids", Category: "进程", OS: "Windows", Description: "进程SID"},

		{Name: "windows.memmap", Category: "内存", OS: "Windows", Description: "内存映射", HasOutput: true},
		{Name: "windows.vadinfo", Category: "内存", OS: "Windows", Description: "VAD 信息"},
		{Name: "windows.malfind", Category: "内存", OS: "Windows", Description: "恶意代码检测"},
		{Name: "windows.modules", Category: "内存", OS: "Windows", Description: "内核模块"},
		{Name: "windows.driverscan", Category: "内存", OS: "Windows", Description: "驱动扫描"},
		{Name: "windows.ssdt", Category: "内存", OS: "Windows", Description: "SSDT 表"},
		{Name: "windows.callbacks", Category: "内存", OS: "Windows", Description: "系统回调"},
		{Name: "windows.devicetree", Category: "内存", OS: "Windows", Description: "设备树"},

		{Name: "windows.netscan", Category: "网络", OS: "Windows", Description: "网络连接"},
		{Name: "windows.netstat", Category: "网络", OS: "Windows", Description: "网络统计"},

		{Name: "windows.filescan", Category: "文件系统", OS: "Windows", Description: "文件扫描"},
		{Name: "windows.dumpfiles", Category: "文件系统", OS: "Windows", Description: "扫描/提取文件", HasOutput: true, Parameters: []PluginParam{
			{Name: "regex", Flag: "--regex", Type: "string", Description: "文件名正则(扫描)"},
			{Name: "physoffset", Flag: "--physoffset", Type: "string", Description: "物理偏移(精确dump)"},
			{Name: "pid", Flag: "--pid", Type: "int", Description: "进程ID(过滤/dump)"},
			{Name: "ignore_case", Flag: "--ignore-case", Type: "bool", Description: "忽略大小写"},
			{Name: "filter", Flag: "--filter", Type: "string", Description: "类型过滤(逗号分隔)"},
		}},
		{Name: "windows.mftscan", Category: "文件系统", OS: "Windows", Description: "MFT 扫描"},

		{Name: "windows.registry.hivelist", Category: "注册表", OS: "Windows", Description: "蜂巢列表", HasOutput: true},
		{Name: "windows.registry.hivescan", Category: "注册表", OS: "Windows", Description: "蜂巢扫描"},
		{Name: "windows.registry.printkey", Category: "注册表", OS: "Windows", Description: "打印键值"},
		{Name: "windows.registry.userassist", Category: "注册表", OS: "Windows", Description: "UserAssist"},

		{Name: "windows.hashdump", Category: "凭据", OS: "Windows", Description: "NTLM 哈希", HasOutput: true},
		{Name: "windows.lsadump", Category: "凭据", OS: "Windows", Description: "LSA 凭据", HasOutput: true},
		{Name: "windows.cachedump", Category: "凭据", OS: "Windows", Description: "缓存凭据", HasOutput: true},

		{Name: "windows.sessions", Category: "会话", OS: "Windows", Description: "用户会话"},
		{Name: "windows.svcscan", Category: "服务", OS: "Windows", Description: "服务扫描"},
		{Name: "windows.svclist", Category: "服务", OS: "Windows", Description: "服务列表"},

		{Name: "windows.pedump", Category: "其他", OS: "Windows", Description: "PE 转储", HasOutput: true},
		{Name: "windows.strings", Category: "其他", OS: "Windows", Description: "字符串提取"},
		{Name: "windows.envars", Category: "进程", OS: "Windows", Description: "环境变量", Parameters: []PluginParam{{Name: "pid", Flag: "--pid", Type: "int", Description: "过滤PID"}}},
		{Name: "windows.cmdscan", Category: "进程", OS: "Windows", Description: "CMD历史扫描"},
		{Name: "windows.privs", Category: "进程", OS: "Windows", Description: "进程权限"},
		{Name: "windows.psxview", Category: "进程", OS: "Windows", Description: "进程交叉视图"},

		{Name: "windows.iehistory", Category: "浏览器", OS: "Windows", Description: "IE历史记录"},
		{Name: "windows.notepad", Category: "浏览器", OS: "Windows", Description: "记事本内容"},
		{Name: "windows.clipboard", Category: "浏览器", OS: "Windows", Description: "剪贴板数据"},
		{Name: "windows.editbox", Category: "浏览器", OS: "Windows", Description: "编辑框内容"},
		{Name: "windows.screenshot", Category: "浏览器", OS: "Windows", Description: "屏幕截图", HasOutput: true},

		{Name: "windows.memdump", Category: "内存", OS: "Windows", Description: "进程内存dump", HasOutput: true, Parameters: []PluginParam{{Name: "pid", Flag: "--pid", Type: "int", Description: "进程PID"}}},
		{Name: "windows.procdump", Category: "内存", OS: "Windows", Description: "进程EXE转储", HasOutput: true, Parameters: []PluginParam{{Name: "pid", Flag: "--pid", Type: "int", Description: "进程PID"}}},
		{Name: "windows.hivedump", Category: "注册表", OS: "Windows", Description: "注册表键值dump", Parameters: []PluginParam{{Name: "offset", Flag: "-o", Type: "string", Description: "蜂巢偏移"}}},
		{Name: "windows.registry.dumpregistry", Category: "注册表", OS: "Windows", Description: "导出注册表", HasOutput: true},
		{Name: "windows.shimcache", Category: "文件系统", OS: "Windows", Description: "ShimCache应用兼容"},

		{Name: "windows.mutantscan", Category: "其他", OS: "Windows", Description: "互斥体"},

		{Name: "linux.pslist", Category: "Linux进程", OS: "Linux", Description: "进程列表"},
		{Name: "linux.pstree", Category: "Linux进程", OS: "Linux", Description: "进程树"},
		{Name: "linux.bash", Category: "Linux进程", OS: "Linux", Description: "Bash历史"},
		{Name: "linux.elfs", Category: "Linux内存", OS: "Linux", Description: "ELF文件"},
		{Name: "linux.lsmod", Category: "Linux内存", OS: "Linux", Description: "内核模块"},
		{Name: "linux.sockscan", Category: "Linux网络", OS: "Linux", Description: "Socket扫描"},
		{Name: "linux.lsof", Category: "Linux文件", OS: "Linux", Description: "打开文件"},
		{Name: "linux.check_syscall", Category: "Linux内核", OS: "Linux", Description: "系统调用检查"},

		{Name: "mac.pslist", Category: "Mac", OS: "Mac", Description: "进程列表"},
		{Name: "mac.pstree", Category: "Mac", OS: "Mac", Description: "进程树"},
		{Name: "mac.malfind", Category: "Mac", OS: "Mac", Description: "恶意代码检测"},
		{Name: "mac.netstat", Category: "Mac", OS: "Mac", Description: "网络连接"},
	}
}

type PluginDef struct {
	Name        string        `json:"name"`
	Category    string        `json:"category"`
	Description string        `json:"description"`
	OS          string        `json:"os"`
	Parameters  []PluginParam `json:"parameters,omitempty"`
	HasOutput   bool          `json:"has_output"`
}
type PluginParam struct {
	Name        string `json:"name"`
	Flag        string `json:"flag"`
	Type        string `json:"type"`
	Description string `json:"description"`
}

// resolveVolPath returns the best available vol path.
// Prefers project-bundled vol.py, then user setting, then system command.
func resolveVolPath(setting, volDir, sysDefault string) string {
	// Try project vol.py relative to executable directory
	exeDir := filepath.Dir(os.Args[0])
	candidate := filepath.Join(exeDir, "..", "volatility", volDir, "vol.py")
	if _, err := os.Stat(candidate); err == nil {
		return candidate
	}
	// Try relative to CWD
	candidate = "../volatility/" + volDir + "/vol.py"
	if _, err := os.Stat(candidate); err == nil {
		return candidate
	}
	// Fall back to user setting or system command
	if setting != "" {
		return setting
	}
	return sysDefault
}

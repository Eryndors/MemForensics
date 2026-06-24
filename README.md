# MemForensics — 内存取证分析平台

基于 Volatility 2/3 的 Web 图形化内存取证工具，支持 Windows / Linux / macOS 全平台。

---

## 项目简介

MemForensics 是一个面向安全分析人员的**内存取证 Web 平台**，通过图形化界面操作 Volatility 2/3 引擎，对内存镜像（`.raw`、`.vmem`、`.dmp`、`.mem`、`.img`、`.bin`、`.dd`）进行深度分析。内置 **60+ 插件**，覆盖进程分析、网络连接、文件系统、注册表、凭据提取、恶意代码检测等场景，并支持 Windows、Linux、Mac 多系统内存镜像。

## 技术栈

| 层 | 技术 |
|---|------|
| 前端 | Vue 3 + Vite + Axios |
| 后端 | Go (Beego v2) |
| 数据库 | SQLite |
| 引擎 | Volatility 2 + Volatility 3 + 内置手动解析器 |

## 功能特性

- **双引擎支持** — 一键切换 Volatility 2 / 3，部分核心插件内置手动解析器，即使未安装 Volatility 也可使用
- **图形化操作** — 插件按类别分组，参数表单化，执行结果实时展示
- **8 套主题** — 暗夜、极简、海洋、森林、日落、紫韵、深蓝、黑白
- **分块上传** — 支持大文件拖拽上传，5MB 分块，断点状态显示
- **历史管理** — 每个镜像的分析结果自动记录，可随时回溯
- **文件导出** — dump 类插件产出的文件可直接下载
- **结果搜索** — 关键字搜索与黄色高亮，一键复制结果
- **连接监控** — 顶部状态灯每 10 秒检测后端在线状态
- **多系统支持** — Windows / Linux / Mac 内存镜像分析

## 快速开始

### Windows

```
1. 确保 server.exe、dist/ 在同一目录
2. 双击 server.exe（或 start.bat）
3. 浏览器打开 http://localhost:8080
4. 左侧「设置」面板配置 Python 和 Volatility 路径，保存
5. 输入镜像路径或拖拽上传，开始分析
```

```batch
start.bat         # 启动
start.bat stop    # 停止
```

### Linux / macOS

```bash
# 开发模式（需要 Go + Node.js）
bash start.sh start

# 生产模式 — 确保 dist/ 与 server 二进制同目录
cd web-back && ./server
```

```bash
bash start.sh start      # 启动（后端 + 前端开发服务器）
bash start.sh stop       # 停止
bash start.sh restart    # 重启
```

### 交叉编译 Windows 版本

```bash
cd web-back
CC=x86_64-w64-mingw32-gcc GOOS=windows GOARCH=amd64 CGO_ENABLED=1 go build -o server.exe .
```

## 目录结构

```
netTools/
├── start.bat                # Windows 启动脚本
├── start.sh                 # Linux/macOS 启动脚本
├── web-back/                # Go 后端
│   ├── main.go              # 入口，路由注册
│   ├── controllers/         # 控制器（插件、项目、上传、执行）
│   ├── db/                  # SQLite 数据库层
│   ├── volatility/          # Go 端 Vol 调用封装
│   ├── vol_manual.py        # 内置手动解析器（无需 vol3）
│   ├── vol2_wrapper.bat/sh  # Vol 2 调用包装
│   ├── vol3_wrapper.py      # Vol 3 调用包装
│   ├── dist/                # 前端构建产物（生产模式）
│   ├── data.db              # SQLite 数据库（运行时生成）
│   ├── uploads/             # 上传镜像存放（运行时生成）
│   └── file/                # dump 文件输出（运行时生成）
├── web-front/               # Vue 3 前端
│   ├── src/
│   │   ├── App.vue          # 主组件（全部 UI 逻辑）
│   │   ├── main.js          # 入口
│   │   └── api/index.js     # Axios 封装
│   ├── dist/                # Vite 构建产物
│   └── vite.config.js
└── volatility/              # 捆绑的 Volatility 2 / 3
    ├── volatility2/         # Volatility 2 完整源码
    └── volatility3/         # Volatility 3 完整源码
```

## 配置说明

首次使用需在左侧「设置」面板配置以下路径：

| 配置项 | 说明 | 示例 |
|--------|------|------|
| Python2 路径 | Volatility 2 依赖的 Python 2 解释器 | `python2` 或 `C:\Python27\python.exe` |
| Python3 路径 | Volatility 3 / 手动解析器依赖 | `python3` 或 `python.exe` |
| Volatility 2 | vol2 可执行文件 | `vol2` 或 `C:\volatility\vol2.exe` |
| Volatility 3 | vol3 可执行文件 | `vol` 或 `C:\volatility3\vol.exe` |
| Symbol 目录 | vol3 符号表路径（可选） | 留空使用默认 |

后端会自动检测项目捆绑的 `volatility/volatility2/vol.py` 和 `volatility/volatility3/vol.py`，优先使用。

## 核心插件一览

### 系统信息
`windows.info` `windows.verinfo` `windows.kpcrs` `windows.crashinfo`

### 进程分析
`windows.pslist` `windows.pstree` `windows.psscan` `windows.psxview` `windows.cmdline` `windows.cmdscan` `windows.consoles` `windows.dlllist` `windows.handles` `windows.threads` `windows.getsids` `windows.privs` `windows.envars`

### 内存检测
`windows.memmap` `windows.vadinfo` `windows.malfind` `windows.modules` `windows.driverscan` `windows.ssdt` `windows.callbacks` `windows.devicetree` `windows.memdump` `windows.procdump`

### 网络
`windows.netscan` `windows.netstat`

### 文件系统
`windows.filescan` `windows.dumpfiles` `windows.mftscan` `windows.shimcache`

### 注册表
`windows.registry.hivelist` `windows.registry.hivescan` `windows.registry.printkey` `windows.registry.userassist` `windows.registry.dumpregistry` `windows.hivedump`

### 凭据提取
`windows.hashdump` `windows.lsadump` `windows.cachedump`

### 会话与服务
`windows.sessions` `windows.svcscan` `windows.svclist`

### 浏览器与用户痕迹
`windows.iehistory` `windows.notepad` `windows.clipboard` `windows.editbox` `windows.screenshot`

### 通用 / Linux / Mac
`banners` `isfinfo` `yarascan` `timeliner` `vmscan` `linux.pslist` `linux.bash` `linux.elfs` `linux.lsmod` `linux.sockscan` `linux.check_syscall` `mac.pslist` `mac.malfind` `mac.netstat`

## 内置手动解析器

部分核心插件（`windows.info`、`windows.pslist`、`windows.netscan`、`windows.filescan`、`windows.hivelist`）在 vol3 模式下会调用内置的 `vol_manual.py`，通过直接解析内存结构提取数据，**无需依赖 Volatility 3 完整环境**。

## API 接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/settings` | 获取配置 |
| POST | `/api/settings` | 保存配置 |
| GET | `/api/projects` | 项目列表 |
| POST | `/api/projects` | 添加项目 |
| GET | `/api/projects/:id` | 项目详情（含任务历史） |
| DELETE | `/api/projects/:id` | 删除项目 |
| GET | `/api/plugins` | 插件列表（支持 `?tool=vol2\|vol3`） |
| POST | `/api/execute` | 执行分析 |
| DELETE | `/api/task/:id` | 删除任务 |
| GET | `/api/task/:id/files` | 任务产出文件列表 |
| GET | `/api/download/:taskId/:filename` | 下载产出文件 |
| POST | `/api/upload/init` | 初始化分块上传 |
| POST | `/api/upload/chunk` | 上传分块 |
| POST | `/api/upload/complete` | 完成上传 |
| GET | `/api/upload/progress/:uploadId` | 上传进度 |

## 注意事项

- 路径引用模式下**不会复制镜像文件**，请勿在分析过程中移动或删除原始镜像
- 上传的镜像文件存放在 `uploads/` 目录，删除项目时自动清理
- dump 产出文件存放在 `file/<项目ID>/<时间戳>/` 目录
- 所有配置和任务记录保存在 `data.db`（SQLite），可跨平台复用
- 路径配置错误会导致执行失败，请确保 Python 和 Volatility 正确安装
- 端口默认 `8080`，如有冲突请修改 `main.go` 中 `beego.Run(":8080")` 的端口号

---

**MemForensics** — 让内存取证更简单。

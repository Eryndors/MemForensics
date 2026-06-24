# MemForensics — Memory Forensics Analysis Platform

A web-based graphical memory forensics tool powered by Volatility 2/3. Cross-platform support for Windows, Linux, and macOS.

---

## Overview

MemForensics is a **web-based memory forensics platform** for security analysts. It provides a graphical interface to operate Volatility 2/3 engines for deep analysis of memory dumps (`.raw`, `.vmem`, `.dmp`, `.mem`, `.img`, `.bin`, `.dd`). With **60+ built-in plugins** covering process analysis, network connections, filesystem, registry, credential extraction, malware detection, and more — it supports Windows, Linux, and Mac memory images.

## Tech Stack

| Layer | Technology |
|-------|-------------|
| Frontend | Vue 3 + Vite + Axios |
| Backend | Go (Beego v2) |
| Database | SQLite |
| Engines | Volatility 2 + Volatility 3 + Built-in Manual Parser |

## Features

- **Dual Engine** — One-click toggle between Volatility 2 and 3. Core plugins have a built-in manual parser that works without a full Volatility installation.
- **Graphical Interface** — Plugins organized by category, parameter forms, real-time result display.
- **8 Color Themes** — Dark, Light, Ocean, Forest, Sunset, Purple, Midnight, Monochrome.
- **Chunked Upload** — Drag-and-drop large file uploads with 5MB chunks and progress tracking.
- **History Management** — Analysis results automatically recorded per image for easy review.
- **File Export** — Output files from dump plugins are downloadable.
- **Result Search** — Keyword search with yellow highlighting, one-click copy.
- **Connection Monitor** — Status indicator polls backend health every 10 seconds.
- **Multi-OS Support** — Windows, Linux, and Mac memory image analysis.

## Quick Start

### Windows

```
1. Ensure server.exe and dist/ are in the same directory
2. Double-click server.exe (or start.bat)
3. Open http://localhost:8080 in your browser
4. Expand the Settings panel on the left, configure Python and Volatility paths, then save
5. Enter an image path or drag-and-drop upload to begin analysis
```

```batch
start.bat         # Start
start.bat stop    # Stop
```

### Linux / macOS

```bash
# Development mode (requires Go + Node.js)
bash start.sh start

# Production mode — ensure dist/ is in the same directory as the server binary
cd web-back && ./server
```

```bash
bash start.sh start      # Start (backend + frontend dev server)
bash start.sh stop       # Stop
bash start.sh restart    # Restart
```

### Cross-compile for Windows

```bash
cd web-back
CC=x86_64-w64-mingw32-gcc GOOS=windows GOARCH=amd64 CGO_ENABLED=1 go build -o server.exe .
```

## Directory Structure

```
netTools/
├── start.bat                # Windows startup script
├── start.sh                 # Linux/macOS startup script
├── web-back/                # Go backend
│   ├── main.go              # Entry point, route registration
│   ├── controllers/         # Controllers (plugins, projects, upload, execution)
│   ├── db/                  # SQLite database layer
│   ├── volatility/          # Go-side Vol command wrappers
│   ├── vol_manual.py        # Built-in manual parser (no vol3 required)
│   ├── vol2_wrapper.bat/sh  # Vol 2 invocation wrapper
│   ├── vol3_wrapper.py      # Vol 3 invocation wrapper
│   ├── dist/                # Frontend build output (production)
│   ├── data.db              # SQLite database (generated at runtime)
│   ├── uploads/             # Uploaded images (generated at runtime)
│   └── file/                # Dump file output (generated at runtime)
├── web-front/               # Vue 3 frontend
│   ├── src/
│   │   ├── App.vue          # Main component (all UI logic)
│   │   ├── main.js          # Entry point
│   │   └── api/index.js     # Axios wrapper
│   ├── dist/                # Vite build output
│   └── vite.config.js
└── volatility/              # Bundled Volatility 2 / 3
    ├── volatility2/         # Volatility 2 full source
    └── volatility3/         # Volatility 3 full source
```

## Configuration

On first use, expand the Settings panel on the left and configure the following paths:

| Setting | Description | Example |
|---------|-------------|---------|
| Python2 Path | Python 2 interpreter for Volatility 2 | `python2` or `C:\Python27\python.exe` |
| Python3 Path | Python 3 interpreter for Volatility 3 / manual parser | `python3` or `python.exe` |
| Volatility 2 | vol2 executable path | `vol2` or `C:\volatility\vol2.exe` |
| Volatility 3 | vol3 executable path | `vol` or `C:\volatility3\vol.exe` |
| Symbol Dir | vol3 symbol table path (optional) | Leave empty for default |

The backend auto-detects bundled `volatility/volatility2/vol.py` and `volatility/volatility3/vol.py` and prefers them when available.

## Core Plugins

### System Info
`windows.info` `windows.verinfo` `windows.kpcrs` `windows.crashinfo`

### Process Analysis
`windows.pslist` `windows.pstree` `windows.psscan` `windows.psxview` `windows.cmdline` `windows.cmdscan` `windows.consoles` `windows.dlllist` `windows.handles` `windows.threads` `windows.getsids` `windows.privs` `windows.envars`

### Memory Detection
`windows.memmap` `windows.vadinfo` `windows.malfind` `windows.modules` `windows.driverscan` `windows.ssdt` `windows.callbacks` `windows.devicetree` `windows.memdump` `windows.procdump`

### Network
`windows.netscan` `windows.netstat`

### Filesystem
`windows.filescan` `windows.dumpfiles` `windows.mftscan` `windows.shimcache`

### Registry
`windows.registry.hivelist` `windows.registry.hivescan` `windows.registry.printkey` `windows.registry.userassist` `windows.registry.dumpregistry` `windows.hivedump`

### Credentials
`windows.hashdump` `windows.lsadump` `windows.cachedump`

### Sessions & Services
`windows.sessions` `windows.svcscan` `windows.svclist`

### Browser & User Artifacts
`windows.iehistory` `windows.notepad` `windows.clipboard` `windows.editbox` `windows.screenshot`

### General / Linux / Mac
`banners` `isfinfo` `yarascan` `timeliner` `vmscan` `linux.pslist` `linux.bash` `linux.elfs` `linux.lsmod` `linux.sockscan` `linux.check_syscall` `mac.pslist` `mac.malfind` `mac.netstat`

## Built-in Manual Parser

Several core plugins (`windows.info`, `windows.pslist`, `windows.netscan`, `windows.filescan`, `windows.hivelist`) use the built-in `vol_manual.py` in vol3 mode. This parser extracts data by directly reading memory structures and does **not require a full Volatility 3 installation**.

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/settings` | Get settings |
| POST | `/api/settings` | Save settings |
| GET | `/api/projects` | List projects |
| POST | `/api/projects` | Add project |
| GET | `/api/projects/:id` | Project detail (with task history) |
| DELETE | `/api/projects/:id` | Delete project |
| GET | `/api/plugins` | List plugins (supports `?tool=vol2\|vol3`) |
| POST | `/api/execute` | Execute analysis |
| DELETE | `/api/task/:id` | Delete task |
| GET | `/api/task/:id/files` | List task output files |
| GET | `/api/download/:taskId/:filename` | Download output file |
| POST | `/api/upload/init` | Initialize chunked upload |
| POST | `/api/upload/chunk` | Upload chunk |
| POST | `/api/upload/complete` | Complete upload |
| GET | `/api/upload/progress/:uploadId` | Upload progress |

## Notes

- In path-reference mode, the original image file is **not copied** — do not move or delete it during analysis.
- Uploaded images are stored in `uploads/` and cleaned up automatically when the project is deleted.
- Dump output files are stored in `file/<projectID>/<timestamp>/`.
- All settings and task records are stored in `data.db` (SQLite) and can be reused across platforms.
- Incorrect path configuration will cause execution failures — ensure Python and Volatility are properly installed.
- Default port is `8080`. If there is a conflict, modify the port in `beego.Run(":8080")` in `main.go`.

---

**MemForensics** — Memory forensics made simple.

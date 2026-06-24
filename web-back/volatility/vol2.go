package volatility

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

type AdvancedConfig struct {
	OutputDir string `json:"output_dir"`
	DTB       string `json:"dtb"`
	Profile   string `json:"profile"`
}

// GetVol2Plugin maps vol3-style plugin names to vol2 plugin names where they differ
func GetVol2Plugin(name string) (string, bool) {
	mapping := map[string]string{
		"windows.info":              "imageinfo",
		"windows.verinfo":           "verinfo",
		"windows.pslist":            "pslist",
		"windows.pstree":            "pstree",
		"windows.psscan":            "psscan",
		"windows.psxview":           "psxview",
		"windows.cmdline":           "cmdline",
		"windows.cmdscan":           "cmdscan",
		"windows.consoles":          "consoles",
		"windows.dlllist":           "dlllist",
		"windows.handles":           "handles",
		"windows.threads":           "threads",
		"windows.getsids":           "getsids",
		"windows.privs":             "privs",
		"windows.envars":            "envars",
		"windows.memmap":            "memmap",
		"windows.vadinfo":           "vadinfo",
		"windows.malfind":           "malfind",
		"windows.modules":           "modules",
		"windows.driverscan":        "driverscan",
		"windows.ssdt":              "ssdt",
		"windows.callbacks":         "callbacks",
		"windows.devicetree":        "devicetree",
		"windows.netscan":           "netscan",
		"windows.netstat":           "netscan",
		"windows.filescan":          "filescan",
		"windows.dumpfiles":         "dumpfiles",
		"windows.mftscan":           "mftparser",
		"windows.registry.hivelist": "hivelist",
		"windows.registry.hivescan": "hivescan",
		"windows.registry.printkey": "printkey",
		"windows.registry.userassist": "userassist",
		"windows.hashdump":          "hashdump",
		"windows.lsadump":           "lsadump",
		"windows.cachedump":         "cachedump",
		"windows.sessions":          "sessions",
		"windows.svcscan":           "svcscan",
		"windows.svclist":           "svcscan",
		"windows.strings":           "strings",
		"windows.pedump":            "procdump",
		"windows.memdump":           "memdump",
		"windows.procdump":          "procdump",
		"windows.iehistory":         "iehistory",
		"windows.notepad":           "notepad",
		"windows.clipboard":         "clipboard",
		"windows.editbox":           "editbox",
		"windows.screenshot":        "screenshot",
		"windows.shimcache":         "shimcache",
		"windows.hivedump":          "hivedump",
		"windows.mutantscan":        "mutantscan",
		"linux.pslist":              "linux_pslist",
		"linux.pstree":              "linux_pstree",
		"linux.bash":                "linux_bash",
		"linux.elfs":                "linux_elfs",
		"linux.lsmod":               "linux_lsmod",
		"linux.sockscan":            "linux_sockscan",
		"linux.lsof":                "linux_lsof",
		"linux.check_syscall":       "linux_check_syscall",
		"mac.pslist":                "mac_pslist",
		"mac.pstree":                "mac_pstree",
		"mac.malfind":               "mac_malfind",
		"mac.netstat":               "mac_netstat",
	}
	v, ok := mapping[name]
	return v, ok
}

// BuildVol2Command builds the vol2 command line arguments
func BuildVol2Command(imagePath, profile, plugin string, params map[string]interface{}, outDir string) []string {
	args := []string{"-f", imagePath, "--profile=" + profile, plugin}
	// Process parameters
	for k, v := range params {
		switch val := v.(type) {
		case string:
			if val != "" {
				args = append(args, k+"="+val)
			}
		case float64:
			if val != 0 {
				args = append(args, fmt.Sprintf("%s=%d", k, int(val)))
			}
		case bool:
			if val {
				args = append(args, k+"=True")
			}
		}
	}
	// Dump directory
	if strings.Contains(plugin, "dump") || plugin == "procdump" || plugin == "memdump" || plugin == "dumpfiles" {
		args = append(args, "--dump-dir="+outDir)
	}
	return args
}

// BuildVol3Command builds the vol3 command line arguments
func BuildVol3Command(imagePath, plugin string, params map[string]interface{}, advanced AdvancedConfig, outDir string) []string {
	args := []string{"-f", imagePath, plugin}
	// Process parameters
	for k, v := range params {
		switch val := v.(type) {
		case string:
			if val != "" {
				args = append(args, "--"+k, val)
			}
		case float64:
			if val != 0 {
				args = append(args, "--"+k, fmt.Sprintf("%d", int(val)))
			}
		case bool:
			if val {
				args = append(args, "--"+k)
			}
		}
	}
	// Dump directory for dump plugins
	if strings.Contains(plugin, "dump") {
		args = append(args, "--dump-dir", outDir)
	}
	// DTB if specified
	if advanced.DTB != "" {
		args = append(args, "--dtb", advanced.DTB)
	}
	return args
}

// RunVol executes a volatility command
func RunVol(exe string, args []string) (string, error) {
	cmd := exec.Command(exe, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	output := stdout.String()
	if stderr.Len() > 0 {
		if output != "" {
			output += "\n"
		}
		output += stderr.String()
	}
	return output, err
}

// GetManualPluginName maps plugin names to manual parser commands
func GetManualPluginName(plugin string) (string, bool) {
	mapping := map[string]string{
		"windows.pslist":             "pslist",
		"windows.netscan":            "netscan",
		"windows.netstat":            "netscan",
		"windows.filescan":           "filescan",
		"windows.registry.hivelist":  "hivelist",
		"windows.info":               "info",
	}
	v, ok := mapping[plugin]
	return v, ok
}

// RunManual executes the built-in manual parser
func RunManual(imagePath, plugin, py3 string) (string, error) {
	manualName, _ := GetManualPluginName(plugin)
	args := []string{"./vol_manual.py", imagePath, manualName}
	// Try to find vol_manual.py next to the binary first
	return RunVol(py3, args)
}

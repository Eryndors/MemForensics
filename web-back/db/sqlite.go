package db

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
	"time"
)

// --- Public types ---
type Project struct {
	ID        int    `json:"id"`
	FilePath  string `json:"file_path"`
	Filename  string `json:"filename"`
	FileSize  int64  `json:"file_size"`
	CreatedAt string `json:"created_at"`
}

type Task struct {
	ID         int    `json:"id"`
	ProjectID  int    `json:"project_id"`
	Tool       string `json:"tool"`
	Plugin     string `json:"plugin"`
	Parameters string `json:"parameters"`
	Status     string `json:"status"`
	Result     string `json:"result"`
	ErrorMsg   string `json:"error_msg"`
	DurationMs int64  `json:"duration_ms"`
	OutputDir  string `json:"output_dir"`
	CreatedAt  string `json:"created_at"`
}

type OutputFile struct {
	ID       int    `json:"id"`
	TaskID   int    `json:"task_id"`
	Filename string `json:"filename"`
	FilePath string `json:"file_path"`
	FileSize int64  `json:"file_size"`
}

// --- JSON store ---
type store struct {
	mu       sync.Mutex
	path     string
	Projects []Project            `json:"projects"`
	Tasks    []Task               `json:"tasks"`
	OutFiles []OutputFile         `json:"output_files"`
	Settings map[string]string    `json:"settings"`
	NextPID  int                  `json:"next_pid"`
	NextTID  int                  `json:"next_tid"`
	NextFID  int                  `json:"next_fid"`
}

var s *store

// DB is a dummy closer for main.go compatibility
var DB = &closer{}

type closer struct{}

func (c *closer) Close() error { return nil }

func Init(path string) error {
	s = &store{
		path:     path,
		Settings: make(map[string]string),
		NextPID:  1,
		NextTID:  1,
		NextFID:  1,
	}
	// Load existing
	if data, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(data, s); err != nil {
			log.Printf("DB: failed to parse, starting fresh: %v", err)
		}
		// Bump counters past max IDs
		for _, p := range s.Projects {
			if p.ID >= s.NextPID {
				s.NextPID = p.ID + 1
			}
		}
		for _, t := range s.Tasks {
			if t.ID >= s.NextTID {
				s.NextTID = t.ID + 1
			}
		}
		for _, f := range s.OutFiles {
			if f.ID >= s.NextFID {
				s.NextFID = f.ID + 1
			}
		}
	}
	ensureDefaults()
	s.save()
	log.Println("DB initialized:", path)
	return nil
}

func ensureDefaults() {
	defaults := map[string]string{
		"vol2_path":  "../volatility/volatility2/vol.py",
		"vol3_path":  "../volatility/volatility3/vol.py",
		"py2_path":   "python2",
		"py3_path":   "python3",
		"symbol_dir": "",
	}
	for k, v := range defaults {
		if _, ok := s.Settings[k]; !ok {
			s.Settings[k] = v
		}
	}
}

func (s *store) save() {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		log.Printf("DB marshal error: %v", err)
		return
	}
	tmp := s.path + ".tmp"
	os.WriteFile(tmp, data, 0644)
	os.Rename(tmp, s.path)
}

// ---- Settings ----
func GetSetting(key string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Settings[key]
}

func SaveSettings(settings map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, v := range settings {
		s.Settings[k] = v
	}
	s.save()
	return nil
}

func GetAllSettings() ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return json.Marshal(s.Settings)
}

// ---- Projects ----
func InsertProject(filePath, filename string, fileSize int64) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := Project{
		ID:        s.NextPID,
		FilePath:  filePath,
		Filename:  filename,
		FileSize:  fileSize,
		CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
	}
	s.NextPID++
	s.Projects = append(s.Projects, p)
	s.save()
	return int64(p.ID), nil
}

func GetProject(id int) (*Project, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.Projects {
		if s.Projects[i].ID == id {
			c := s.Projects[i]
			return &c, nil
		}
	}
	return nil, fmt.Errorf("project %d not found", id)
}

func ListProjects() ([]Project, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Newest first
	ps := make([]Project, len(s.Projects))
	for i, p := range s.Projects {
		ps[len(ps)-1-i] = p
	}
	return ps, nil
}

func DeleteProject(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Collect task IDs for this project
	taskIDs := map[int]bool{}
	for _, t := range s.Tasks {
		if t.ProjectID == id {
			taskIDs[t.ID] = true
		}
	}
	// Remove output files
	filteredF := s.OutFiles[:0]
	for _, f := range s.OutFiles {
		if !taskIDs[f.TaskID] {
			filteredF = append(filteredF, f)
		}
	}
	s.OutFiles = filteredF
	// Remove tasks
	filteredT := s.Tasks[:0]
	for _, t := range s.Tasks {
		if t.ProjectID != id {
			filteredT = append(filteredT, t)
		}
	}
	s.Tasks = filteredT
	// Remove project
	filteredP := s.Projects[:0]
	for _, p := range s.Projects {
		if p.ID != id {
			filteredP = append(filteredP, p)
		}
	}
	s.Projects = filteredP
	s.save()
	return nil
}

// ---- Tasks ----
func InsertTask(t *Task) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t.ID = s.NextTID
	s.NextTID++
	t.CreatedAt = time.Now().Format("2006-01-02 15:04:05")
	s.Tasks = append(s.Tasks, *t)
	s.save()
	return int64(t.ID), nil
}

func UpdateTask(id int, status, result, errMsg string, durationMs int64, outputDir string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.Tasks {
		if s.Tasks[i].ID == id {
			s.Tasks[i].Status = status
			s.Tasks[i].Result = result
			s.Tasks[i].ErrorMsg = errMsg
			s.Tasks[i].DurationMs = durationMs
			s.Tasks[i].OutputDir = outputDir
			s.save()
			return nil
		}
	}
	return fmt.Errorf("task %d not found", id)
}

func GetTask(id int) (*Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.Tasks {
		if s.Tasks[i].ID == id {
			c := s.Tasks[i]
			return &c, nil
		}
	}
	return nil, fmt.Errorf("task %d not found", id)
}

func GetTasksByProject(projectID int) ([]Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var ts []Task
	for i := len(s.Tasks) - 1; i >= 0; i-- {
		if s.Tasks[i].ProjectID == projectID {
			ts = append(ts, s.Tasks[i])
		}
	}
	if ts == nil {
		ts = []Task{}
	}
	return ts, nil
}

func DeleteTask(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	filteredT := s.Tasks[:0]
	for _, t := range s.Tasks {
		if t.ID != id {
			filteredT = append(filteredT, t)
		}
	}
	s.Tasks = filteredT
	// Also remove output files
	filteredF := s.OutFiles[:0]
	for _, f := range s.OutFiles {
		if f.TaskID != id {
			filteredF = append(filteredF, f)
		}
	}
	s.OutFiles = filteredF
	s.save()
	return nil
}

// ---- Output Files ----
func InsertOutputFile(f *OutputFile) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	f.ID = s.NextFID
	s.NextFID++
	s.OutFiles = append(s.OutFiles, *f)
	s.save()
	return nil
}

func GetOutputFiles(taskID int) ([]OutputFile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var fs []OutputFile
	for _, f := range s.OutFiles {
		if f.TaskID == taskID {
			fs = append(fs, f)
		}
	}
	if fs == nil {
		fs = []OutputFile{}
	}
	return fs, nil
}

func GetOutputFileByTaskAndName(taskID int, filename string) (*OutputFile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, f := range s.OutFiles {
		if f.TaskID == taskID && f.Filename == filename {
			c := f
			return &c, nil
		}
	}
	return nil, fmt.Errorf("file %s not found for task %d", filename, taskID)
}

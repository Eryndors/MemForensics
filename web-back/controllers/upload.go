package controllers

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"nettools-backend/db"

	beego "github.com/beego/beego/v2/server/web"
)

// Upload session
type uploadSession struct {
	ID           string    `json:"upload_id"`
	Filename     string    `json:"filename"`
	FileSize     int64     `json:"file_size"`
	TotalChunks  int       `json:"total_chunks"`
	ChunkSize    int64     `json:"chunk_size"`
	Received     int       `json:"received"`
	TempDir      string    `json:"temp_dir"`
	CreatedAt    time.Time `json:"created_at"`
}

var (
	uploadSessions = make(map[string]*uploadSession)
	uploadLock     sync.Mutex
)

type UploadInitController struct{ beego.Controller }

func (c *UploadInitController) Post() {
	var req struct {
		Filename    string `json:"filename"`
		FileSize    int64  `json:"file_size"`
		TotalChunks int    `json:"total_chunks"`
		ChunkSize   int64  `json:"chunk_size"`
	}
	body := c.Ctx.Input.RequestBody
	json.Unmarshal(body, &req)

	uploadID := fmt.Sprintf("%d", time.Now().UnixNano())
	tempDir := fmt.Sprintf("tmp/upload_%s", uploadID)
	os.MkdirAll(tempDir, 0755)

	session := &uploadSession{
		ID:          uploadID,
		Filename:    req.Filename,
		FileSize:    req.FileSize,
		TotalChunks: req.TotalChunks,
		ChunkSize:   req.ChunkSize,
		TempDir:     tempDir,
		CreatedAt:   time.Now(),
	}

	uploadLock.Lock()
	uploadSessions[uploadID] = session
	uploadLock.Unlock()

	c.Data["json"] = map[string]string{"upload_id": uploadID}
	c.ServeJSON()
}

type UploadChunkController struct{ beego.Controller }

func (c *UploadChunkController) Post() {
	uploadID := c.GetString("upload_id")
	chunkIndex := c.GetString("chunk_index")

	uploadLock.Lock()
	session, ok := uploadSessions[uploadID]
	uploadLock.Unlock()
	if !ok {
		c.Data["json"] = map[string]string{"error": "Upload session not found"}
		c.ServeJSON()
		return
	}

	// Save chunk to temp directory
	chunkPath := filepath.Join(session.TempDir, fmt.Sprintf("chunk_%s", chunkIndex))
	file, header, err := c.GetFile("chunk")
	if err != nil {
		log.Printf("[upload] chunk %s read error: %v", chunkIndex, err)
		c.Data["json"] = map[string]string{"error": "Failed to read chunk"}
		c.ServeJSON()
		return
	}
	defer file.Close()

	// Move uploaded file to chunk path
	c.SaveToFile("chunk", chunkPath)

	uploadLock.Lock()
	session.Received++
	received := session.Received
	uploadLock.Unlock()

	c.Data["json"] = map[string]interface{}{
		"chunk_index": chunkIndex,
		"received":    received,
		"total":       session.TotalChunks,
		"size":        header.Size,
	}
	c.ServeJSON()
}

type UploadCompleteController struct{ beego.Controller }

func (c *UploadCompleteController) Post() {
	var req struct {
		UploadID string `json:"upload_id"`
	}
	body := c.Ctx.Input.RequestBody
	json.Unmarshal(body, &req)

	uploadLock.Lock()
	session, ok := uploadSessions[req.UploadID]
	delete(uploadSessions, req.UploadID)
	uploadLock.Unlock()

	if !ok {
		c.Data["json"] = map[string]string{"error": "Upload session not found"}
		c.ServeJSON()
		return
	}

	// Assemble chunks into final file
	os.MkdirAll("uploads", 0755)
	finalPath := filepath.Join("uploads", session.Filename)
	// If file already exists, append timestamp
	if _, err := os.Stat(finalPath); err == nil {
		ext := filepath.Ext(session.Filename)
		base := strings.TrimSuffix(session.Filename, ext)
		finalPath = filepath.Join("uploads", fmt.Sprintf("%s_%d%s", base, time.Now().UnixMilli(), ext))
	}

	finalFile, err := os.Create(finalPath)
	if err != nil {
		c.Data["json"] = map[string]string{"error": "Failed to create file"}
		c.ServeJSON()
		return
	}
	defer finalFile.Close()

	for i := 0; i < session.TotalChunks; i++ {
		chunkPath := filepath.Join(session.TempDir, fmt.Sprintf("chunk_%d", i))
		chunkData, err := os.ReadFile(chunkPath)
		if err != nil {
			c.Data["json"] = map[string]string{"error": fmt.Sprintf("Missing chunk %d", i)}
			c.ServeJSON()
			return
		}
		finalFile.Write(chunkData)
	}

	// Cleanup temp directory
	os.RemoveAll(session.TempDir)

	// Create project entry
	info, _ := os.Stat(finalPath)
	id, _ := db.InsertProject(finalPath, session.Filename, info.Size())
	proj, _ := db.GetProject(int(id))

	c.Data["json"] = map[string]interface{}{"project": proj}
	c.ServeJSON()
}

type UploadProgressController struct{ beego.Controller }

func (c *UploadProgressController) Get() {
	uploadID := c.Ctx.Input.Param(":uploadId")

	uploadLock.Lock()
	session, ok := uploadSessions[uploadID]
	uploadLock.Unlock()

	if !ok {
		c.Data["json"] = map[string]int{"received": 0, "total": 0}
		c.ServeJSON()
		return
	}

	c.Data["json"] = map[string]int{
		"received": session.Received,
		"total":    session.TotalChunks,
	}
	c.ServeJSON()
}

type FileController struct{ beego.Controller }

func (c *FileController) Serve() {
	filename := c.Ctx.Input.Param(":filename")
	filePath := filepath.Join("uploads", filename)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		c.Ctx.Output.SetStatus(404)
		c.Data["json"] = map[string]string{"error": "File not found"}
		c.ServeJSON()
		return
	}
	c.Ctx.Output.Download(filePath, filename)
}

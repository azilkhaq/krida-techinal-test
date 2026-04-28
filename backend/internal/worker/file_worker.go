package worker

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"

	"asset-management/internal/domain"
)

type FileWorker struct {
	queue   domain.QueueService
	storage domain.FileStorage
	repo    domain.AssetRepository
	bucket  string
}

type UploadJob struct {
	AssetID    uint   `json:"asset_id"`
	FileName   string `json:"file_name"`
	FilePath   string `json:"file_path"`
	Bucket     string `json:"bucket"`
	UploadType string `json:"upload_type"`
}

var mimeTypes = map[string]string{
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".gif":  "image/gif",
	".webp": "image/webp",
	".pdf":  "application/pdf",
	".doc":  "application/msword",
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".xls":  "application/vnd.ms-excel",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
}

func NewFileWorker(queue domain.QueueService, storage domain.FileStorage, repo domain.AssetRepository, bucket string) *FileWorker {
	return &FileWorker{
		queue:   queue,
		storage: storage,
		repo:    repo,
		bucket:  bucket,
	}
}

func (w *FileWorker) Start() {
	ctx := context.Background()
	log.Println("File worker started, waiting for jobs...")

	for {
		data, err := w.queue.Dequeue(ctx, "file_upload_queue")
		if err != nil {
			continue
		}

		var job UploadJob
		if err := json.Unmarshal([]byte(data), &job); err != nil {
			log.Printf("failed to parse job: %v", err)
			continue
		}

		w.processUpload(ctx, job)
	}
}

func detectContentType(fileName string) string {
	ext := strings.ToLower(filepath.Ext(fileName))
	if ct, ok := mimeTypes[ext]; ok {
		return ct
	}
	return "application/octet-stream"
}

func (w *FileWorker) processUpload(ctx context.Context, job UploadJob) {
	contentType := detectContentType(job.FileName)

	if err := w.storage.Upload(ctx, w.bucket, job.FileName, job.FilePath, contentType); err != nil {
		log.Printf("failed to upload to storage: %v", err)
		return
	}

	os.Remove(job.FilePath)

	fileURL := job.FileName
	if job.UploadType == "document" {
		if err := w.repo.UpdateDocumentURL(job.AssetID, fileURL); err != nil {
			log.Printf("failed to update document URL for asset %d: %v", job.AssetID, err)
		}
	} else {
		if err := w.repo.UpdateImageURL(job.AssetID, fileURL); err != nil {
			log.Printf("failed to update image URL for asset %d: %v", job.AssetID, err)
		}
	}

	log.Printf("uploaded %s for asset %d: %s", job.UploadType, job.AssetID, job.FileName)
}

package domain

import "context"

// FileStorage defines the interface for file storage operations.
type FileStorage interface {
	Upload(ctx context.Context, bucket, objectName, filePath, contentType string) error
	GetPresignedURL(ctx context.Context, bucket, objectName string) (string, error)
}

// QueueService defines the interface for message queue operations.
type QueueService interface {
	Enqueue(ctx context.Context, queue string, data []byte) error
	Dequeue(ctx context.Context, queue string) (string, error)
}

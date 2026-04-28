package infrastructure

import (
	"context"
	"os"
	"time"

	"asset-management/internal/domain"

	"github.com/minio/minio-go/v7"
)

type minioStorage struct {
	client *minio.Client
}

func NewMinioStorage(client *minio.Client) domain.FileStorage {
	return &minioStorage{client: client}
}

func (s *minioStorage) Upload(ctx context.Context, bucket, objectName, filePath, contentType string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		return err
	}

	_, err = s.client.PutObject(ctx, bucket, objectName, file, stat.Size(), minio.PutObjectOptions{
		ContentType: contentType,
	})
	return err
}

func (s *minioStorage) GetPresignedURL(ctx context.Context, bucket, objectName string) (string, error) {
	url, err := s.client.PresignedGetObject(ctx, bucket, objectName, 15*time.Minute, nil)
	if err != nil {
		return "", err
	}
	return url.String(), nil
}

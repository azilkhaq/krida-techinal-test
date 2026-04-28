package config

import (
	"context"
	"log"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func NewMinio(cfg MinioConfig) *minio.Client {
	var client *minio.Client
	var err error

	for i := 0; i < 10; i++ {
		client, err = minio.New(cfg.Endpoint, &minio.Options{
			Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
			Secure: cfg.UseSSL,
		})
		if err == nil {
			ctx := context.Background()
			_, bucketErr := client.BucketExists(ctx, cfg.Bucket)
			if bucketErr == nil {
				client.MakeBucket(ctx, cfg.Bucket, minio.MakeBucketOptions{})
				return client
			}
		}
		log.Printf("waiting for minio... attempt %d/10", i+1)
		time.Sleep(2 * time.Second)
	}

	log.Fatalf("failed to connect minio: %v", err)
	return nil
}

func NewMinioPublic(cfg MinioConfig) *minio.Client {
	client, err := minio.New(cfg.PublicEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
		Region: "us-east-1",
	})
	if err != nil {
		log.Fatalf("failed to create public minio client: %v", err)
	}
	return client
}

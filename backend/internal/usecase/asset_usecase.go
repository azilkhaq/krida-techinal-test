package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"asset-management/internal/domain"
)

type AssetUsecase struct {
	repo        domain.AssetRepository
	queue       domain.QueueService
	storage     domain.FileStorage
	publicStore domain.FileStorage
	bucket      string
}

func NewAssetUsecase(repo domain.AssetRepository, queue domain.QueueService, storage domain.FileStorage, publicStore domain.FileStorage, bucket string) *AssetUsecase {
	return &AssetUsecase{repo: repo, queue: queue, storage: storage, publicStore: publicStore, bucket: bucket}
}

func (u *AssetUsecase) Create(req domain.AssetRequest) (*domain.Asset, error) {
	asset := &domain.Asset{
		Name:         req.Name,
		Code:         req.Code,
		CategoryID:   req.CategoryID,
		LocationID:   req.LocationID,
		Status:       req.Status,
		Condition:    req.Condition,
		PurchaseDate: req.PurchaseDate,
		PurchaseCost: req.PurchaseCost,
		Description:  req.Description,
	}
	err := u.repo.Create(asset)
	return asset, err
}

func (u *AssetUsecase) GetAll(filter domain.AssetFilter) ([]domain.Asset, int64, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 {
		filter.Limit = 10
	}
	return u.repo.FindAll(filter)
}

func (u *AssetUsecase) GetByID(id uint) (*domain.Asset, error) {
	return u.repo.FindByID(id)
}

func (u *AssetUsecase) Update(id uint, req domain.AssetRequest) (*domain.Asset, error) {
	asset, err := u.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	asset.Name = req.Name
	asset.Code = req.Code
	asset.CategoryID = req.CategoryID
	asset.LocationID = req.LocationID
	asset.Status = req.Status
	asset.Condition = req.Condition
	asset.PurchaseDate = req.PurchaseDate
	asset.PurchaseCost = req.PurchaseCost
	asset.Description = req.Description

	err = u.repo.Update(asset)
	return asset, err
}

func (u *AssetUsecase) Delete(id uint) error {
	return u.repo.Delete(id)
}

func (u *AssetUsecase) GetStats() (*domain.AssetStats, error) {
	return u.repo.GetStats()
}

type UploadJob struct {
	AssetID    uint   `json:"asset_id"`
	FileName   string `json:"file_name"`
	FilePath   string `json:"file_path"`
	Bucket     string `json:"bucket"`
	UploadType string `json:"upload_type"`
}

func (u *AssetUsecase) QueueUpload(assetID uint, fileName, filePath, uploadType string) error {
	job := UploadJob{
		AssetID:    assetID,
		FileName:   fmt.Sprintf("%d/%ss/%s", assetID, uploadType, fileName),
		FilePath:   filePath,
		Bucket:     u.bucket,
		UploadType: uploadType,
	}

	data, err := json.Marshal(job)
	if err != nil {
		return err
	}

	return u.queue.Enqueue(context.Background(), "file_upload_queue", data)
}

func (u *AssetUsecase) GetFileURL(assetID uint, fileType string) (string, error) {
	asset, err := u.repo.FindByID(assetID)
	if err != nil {
		return "", err
	}

	var objectName string
	if fileType == "document" {
		objectName = asset.DocumentURL
	} else {
		objectName = asset.ImageURL
	}

	if objectName == "" {
		return "", fmt.Errorf("no %s uploaded for this asset", fileType)
	}

	objectName = strings.TrimPrefix(objectName, "/")
	objectName = strings.TrimPrefix(objectName, u.bucket+"/")

	return u.publicStore.GetPresignedURL(context.Background(), u.bucket, objectName)
}

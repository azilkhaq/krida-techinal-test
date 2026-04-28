package main

import (
	"log"

	"asset-management/internal/config"
	"asset-management/internal/domain"
	"asset-management/internal/handler"
	"asset-management/internal/infrastructure"
	"asset-management/internal/middleware"
	"asset-management/internal/repository"
	"asset-management/internal/usecase"
	"asset-management/internal/worker"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	cfg := config.Load()

	db := config.NewDatabase(cfg.DB)
	rdb := config.NewRedis(cfg.Redis)
	minioClient := config.NewMinio(cfg.Minio)
	publicMinioClient := config.NewMinioPublic(cfg.Minio)

	if err := config.RunMigrations(db, "migrations"); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	var userCount int64
	db.Model(&domain.User{}).Count(&userCount)
	if userCount == 0 {
		hashed, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
		db.Create(&domain.User{
			Name:     "Admin",
			Email:    "admin@admin.com",
			Password: string(hashed),
			Role:     "admin",
		})
		log.Println("default admin created: admin@admin.com / password123")
	}

	userRepo := repository.NewUserRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	locationRepo := repository.NewLocationRepository(db)
	assetRepo := repository.NewAssetRepository(db)
	loanRepo := repository.NewLoanRepository(db)

	storage := infrastructure.NewMinioStorage(minioClient)
	publicStorage := infrastructure.NewMinioStorage(publicMinioClient)
	queue := infrastructure.NewRedisQueue(rdb)

	fileWorker := worker.NewFileWorker(queue, storage, assetRepo, cfg.Minio.Bucket)
	go fileWorker.Start()

	authUsecase := usecase.NewAuthUsecase(userRepo, cfg.JWT.Secret)
	categoryUsecase := usecase.NewCategoryUsecase(categoryRepo)
	locationUsecase := usecase.NewLocationUsecase(locationRepo)
	assetUsecase := usecase.NewAssetUsecase(assetRepo, queue, storage, publicStorage, cfg.Minio.Bucket)
	loanUsecase := usecase.NewLoanUsecase(loanRepo, assetRepo)

	authMiddleware := middleware.NewAuthMiddleware(cfg.JWT.Secret)

	h := handler.NewHandler(
		authUsecase,
		categoryUsecase,
		locationUsecase,
		assetUsecase,
		loanUsecase,
	)

	r := handler.SetupRouter(h, authMiddleware)

	log.Printf("Server running on port %s", cfg.App.Port)
	if err := r.Run(":" + cfg.App.Port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}

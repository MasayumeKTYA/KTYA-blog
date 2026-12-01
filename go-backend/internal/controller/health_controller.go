package controller

import (
	"context"
	"net/http"
	"time"

	"main/internal/database"
	"main/pkg/storage"

	"github.com/gin-gonic/gin"
)

// Healthz 存活检查：进程可响应即视为存活
func Healthz(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// Readyz 就绪检查：探测 MySQL、Redis、MinIO 是否可用
func Readyz(ctx *gin.Context) {
	timeoutCtx, cancel := context.WithTimeout(ctx.Request.Context(), 2*time.Second)
	defer cancel()

	checks := make(map[string]string, 3)
	ready := true

	if sqlDB, err := database.GetDB().DB(); err != nil || sqlDB.PingContext(timeoutCtx) != nil {
		checks["mysql"] = "down"
		ready = false
	} else {
		checks["mysql"] = "up"
	}

	if err := storage.GetRedisClient().Ping(timeoutCtx).Err(); err != nil {
		checks["redis"] = "down"
		ready = false
	} else {
		checks["redis"] = "up"
	}

	if storage.MinioClient == nil {
		checks["minio"] = "down"
		ready = false
	} else if exists, err := storage.MinioClient.Client.BucketExists(storage.MinioClient.BucketName); err != nil || !exists {
		checks["minio"] = "down"
		ready = false
	} else {
		checks["minio"] = "up"
	}

	if !ready {
		ctx.JSON(http.StatusServiceUnavailable, gin.H{"status": "not ready", "checks": checks})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"status": "ready", "checks": checks})
}

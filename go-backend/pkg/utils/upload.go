package utils

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"

	apperrors "main/pkg/errors"
)

// imageContentTypeExt 允许上传的图片类型（按文件魔数识别）
var imageContentTypeExt = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

func checkSize(file *multipart.FileHeader, maxMB float64) *apperrors.AppError {
	if maxMB <= 0 {
		return nil
	}
	if float64(file.Size) > maxMB*1024*1024 {
		return apperrors.WithMessage(apperrors.ErrBadRequest, "文件大小超过限制")
	}
	return nil
}

// ValidateImage 校验图片大小并按文件头识别真实类型，返回识别出的 Content-Type 与扩展名
func ValidateImage(file *multipart.FileHeader, maxMB float64) (contentType, ext string, appErr *apperrors.AppError) {
	if appErr = checkSize(file, maxMB); appErr != nil {
		return "", "", appErr
	}

	f, err := file.Open()
	if err != nil {
		return "", "", apperrors.WithMessage(apperrors.ErrInternalServer, "文件读取失败")
	}
	defer f.Close()

	buf := make([]byte, 512)
	n, err := f.Read(buf)
	if err != nil && err != io.EOF {
		return "", "", apperrors.WithMessage(apperrors.ErrInternalServer, "文件读取失败")
	}

	detected := http.DetectContentType(buf[:n])
	detectedExt, ok := imageContentTypeExt[detected]
	if !ok {
		return "", "", apperrors.WithMessage(apperrors.ErrBadRequest, "仅支持 jpg/png/gif/webp 图片")
	}
	return detected, detectedExt, nil
}

// ValidateStep 校验 STEP 文件大小、扩展名与 ISO-10303-21 文件头
func ValidateStep(file *multipart.FileHeader, maxMB float64) (string, *apperrors.AppError) {
	if appErr := checkSize(file, maxMB); appErr != nil {
		return "", appErr
	}

	f, err := file.Open()
	if err != nil {
		return "", apperrors.WithMessage(apperrors.ErrInternalServer, "文件读取失败")
	}
	defer f.Close()

	buf := make([]byte, 512)
	n, err := f.Read(buf)
	if err != nil && err != io.EOF {
		return "", apperrors.WithMessage(apperrors.ErrInternalServer, "文件读取失败")
	}
	content := bytes.TrimPrefix(buf[:n], []byte{0xEF, 0xBB, 0xBF})
	if !strings.HasPrefix(strings.TrimSpace(string(content)), "ISO-10303-21") {
		return "", apperrors.WithMessage(apperrors.ErrBadRequest, "STEP 文件格式不正确")
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".step" && ext != ".stp" {
		ext = ".step"
	}
	return ext, nil
}

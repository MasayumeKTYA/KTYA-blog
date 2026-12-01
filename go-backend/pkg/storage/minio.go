package storage

import (
	"fmt"
	"log"
	"main/pkg/config"
	"mime/multipart"
	"os"
	"time"

	"github.com/minio/minio-go"
)

var MinioClient *MinioStorage

type MinioStorage struct {
	Client     *minio.Client
	BucketName string
	PublicURL  string
}

func InitMinio(cfg *config.MinioConfig) error {
	endpoint := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)

	client, err := minio.New(endpoint, cfg.User, cfg.Password, cfg.UseSSL)
	if err != nil {
		return fmt.Errorf("failed to create minio client: %w", err)
	}

	// 先确保 bucket 存在，再基于实际 bucket 名设置公开读策略
	exists, err := client.BucketExists(cfg.Bucket)
	if err != nil {
		return fmt.Errorf("failed to check bucket: %w", err)
	}
	if !exists {
		if err := client.MakeBucket(cfg.Bucket, ""); err != nil {
			return fmt.Errorf("failed to create bucket: %w", err)
		}
		log.Printf("Created bucket: %s", cfg.Bucket)
	}

	publicReadPolicy := fmt.Sprintf(`{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {"AWS": ["*"]},
      "Action": [
        "s3:GetBucketLocation",
        "s3:ListBucket",
        "s3:ListBucketMultipartUploads"
      ],
      "Resource": ["arn:aws:s3:::%s"]
    },
    {
      "Effect": "Allow",
      "Principal": {"AWS": ["*"]},
      "Action": [
        "s3:GetObject",
        "s3:ListMultipartUploadParts"
      ],
      "Resource": ["arn:aws:s3:::%s/*"]
    }
  ]
}`, cfg.Bucket, cfg.Bucket)
	if err := client.SetBucketPolicy(cfg.Bucket, publicReadPolicy); err != nil {
		return fmt.Errorf("failed to set bucket policy: %w", err)
	}

	MinioClient = &MinioStorage{
		Client:     client,
		BucketName: cfg.Bucket,
		PublicURL:  cfg.PublicURL,
	}

	log.Println("MinIO connected successfully")
	return nil
}

func (m *MinioStorage) UploadFile(objectName, filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	_, err = m.Client.PutObject(m.BucketName, objectName, file, -1, minio.PutObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to upload file: %w", err)
	}

	return nil
}

func (m *MinioStorage) UploadFromStream(file *multipart.FileHeader, objectName string) (string, error) {
	reader, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer reader.Close()

	_, err = m.Client.PutObject(m.BucketName, objectName, reader, file.Size, minio.PutObjectOptions{
		ContentType: file.Header.Get("Content-Type"),
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload stream: %w", err)
	}

	url := fmt.Sprintf("%s/%s/%s", m.PublicURL, m.BucketName, objectName)
	return url, nil
}

func (m *MinioStorage) FileExists(objectName string) bool {
	_, err := m.Client.StatObject(m.BucketName, objectName, minio.StatObjectOptions{})
	return err == nil
}

func (m *MinioStorage) DownloadFile(objectName, filePath string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	err = m.Client.FGetObject(m.BucketName, objectName, filePath, minio.GetObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to download file: %w", err)
	}

	return nil
}

func (m *MinioStorage) DeleteFile(objectName string) error {
	if !m.FileExists(objectName) {
		fmt.Println("文件不存在:", objectName)
		return nil
	}

	err := m.Client.RemoveObject(m.BucketName, objectName)
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}

func (m *MinioStorage) ListObjects(prefix string) ([]string, error) {
	var objectNames []string

	for object := range m.Client.ListObjects(m.BucketName, prefix, true, nil) {
		if object.Err != nil {
			return nil, object.Err
		}
		objectNames = append(objectNames, object.Key)
	}

	return objectNames, nil
}

func (m *MinioStorage) GetPresignedURL(objectName string, expires time.Duration) (string, error) {
	url, err := m.Client.PresignedGetObject(m.BucketName, objectName, expires, nil)
	if err != nil {
		return "", fmt.Errorf("failed to get presigned url: %w", err)
	}

	return url.String(), nil
}

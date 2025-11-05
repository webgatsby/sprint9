package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"reports-service/internal/config"
	"reports-service/internal/models"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type S3Client struct {
	client     *minio.Client
	bucketName string
}

func NewS3Client(cfg config.S3Config) *S3Client {
	endpoint := strings.TrimPrefix(cfg.Endpoint, "http://")
	endpoint = strings.TrimPrefix(endpoint, "https://")

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		panic(fmt.Sprintf("Failed to create S3 client: %v", err))
	}

	return &S3Client{
		client:     client,
		bucketName: cfg.BucketName,
	}
}

func (s *S3Client) ReportExists(ctx context.Context, userID int) (bool, error) {
	fileName := fmt.Sprintf("report_%d.json", userID)

	_, err := s.client.StatObject(ctx, s.bucketName, fileName, minio.StatObjectOptions{})
	if err != nil {
		if minio.ToErrorResponse(err).Code == "NoSuchKey" {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func (s *S3Client) GetReport(ctx context.Context, userID int) (*models.UserReport, error) {
	fileName := fmt.Sprintf("report_%d.json", userID)

	object, err := s.client.GetObject(ctx, s.bucketName, fileName, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	defer object.Close()

	data, err := io.ReadAll(object)
	if err != nil {
		return nil, err
	}

	var report models.UserReport
	if err := json.Unmarshal(data, &report); err != nil {
		return nil, err
	}

	return &report, nil
}

func (s *S3Client) StoreReport(ctx context.Context, userID int, report *models.UserReport) error {
	fileName := fmt.Sprintf("report_%d.json", userID)

	exists, err := s.client.BucketExists(ctx, s.bucketName)
	if err != nil {
		return err
	}

	if !exists {
		err = s.client.MakeBucket(ctx, s.bucketName, minio.MakeBucketOptions{})
		if err != nil {
			return err
		}
	}

	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}

	reader := bytes.NewReader(data)

	_, err = s.client.PutObject(ctx, s.bucketName, fileName, reader, int64(len(data)), minio.PutObjectOptions{
		ContentType: "application/json",
	})

	return err
}

func (s *S3Client) GenerateCDNLink(userID int, cdnHost string) string {
	fileName := fmt.Sprintf("report_%d.json", userID)
	return fmt.Sprintf("http://%s/%s/%s", cdnHost, s.bucketName, fileName)
}

package storage

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/url"
	"path"
	"time"

	"github.com/kazi/delivery-platform/internal/config"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type S3Client struct {
	client    *minio.Client
	bucket    string
	publicURL string
}

func NewS3Client(cfg *config.Config) (*S3Client, error) {
	client, err := minio.New(cfg.MinioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.MinioAccessKey, cfg.MinioSecretKey, ""),
		Secure: cfg.MinioUseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("minio client init failed: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	exists, err := client.BucketExists(ctx, cfg.MinioBucket)
	if err != nil {
		return nil, fmt.Errorf("minio bucket check failed: %w", err)
	}
	if !exists {
		if err := client.MakeBucket(ctx, cfg.MinioBucket, minio.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("minio bucket create failed: %w", err)
		}

		policy := fmt.Sprintf(`{
			"Version": "2012-10-17",
			"Statement": [{
				"Effect": "Allow",
				"Principal": {"AWS": ["*"]},
				"Action": ["s3:GetObject"],
				"Resource": ["arn:aws:s3:::%s/*"]
			}]
		}`, cfg.MinioBucket)
		client.SetBucketPolicy(ctx, cfg.MinioBucket, policy)
	}

	log.Printf("MinIO connected: bucket=%s endpoint=%s", cfg.MinioBucket, cfg.MinioEndpoint)

	return &S3Client{
		client:    client,
		bucket:    cfg.MinioBucket,
		publicURL: cfg.StorageURL,
	}, nil
}

func (s *S3Client) Upload(ctx context.Context, objectPath string, reader io.Reader, size int64, contentType string) (string, error) {
	opts := minio.PutObjectOptions{
		ContentType: contentType,
		// Uploaded images are content-addressed (name includes a nonce), so they never
		// change. A one-year public cache lets CDNs and browsers skip repeat fetches.
		CacheControl: "public, max-age=31536000, immutable",
	}
	_, err := s.client.PutObject(ctx, s.bucket, objectPath, reader, size, opts)
	if err != nil {
		return "", fmt.Errorf("upload failed: %w", err)
	}

	fileURL := fmt.Sprintf("%s/%s", s.publicURL, objectPath)
	return fileURL, nil
}

// Download fetches an object's bytes — used by the convert-images CLI to re-encode old images.
func (s *S3Client) Download(ctx context.Context, objectPath string) ([]byte, error) {
	obj, err := s.client.GetObject(ctx, s.bucket, objectPath, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("download failed: %w", err)
	}
	defer obj.Close()
	return io.ReadAll(obj)
}

func (s *S3Client) Delete(ctx context.Context, objectPath string) error {
	return s.client.RemoveObject(ctx, s.bucket, objectPath, minio.RemoveObjectOptions{})
}

func (s *S3Client) PresignedURL(ctx context.Context, objectPath string, expiry time.Duration) (string, error) {
	reqParams := make(url.Values)
	u, err := s.client.PresignedGetObject(ctx, s.bucket, objectPath, expiry, reqParams)
	if err != nil {
		return "", err
	}
	return u.String(), nil
}

func (s *S3Client) PublicURL(objectPath string) string {
	return fmt.Sprintf("%s/%s", s.publicURL, objectPath)
}

func ObjectPath(folder string, filename string) string {
	return path.Join(folder, filename)
}

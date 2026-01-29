package utils

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3Client struct {
	Client     *s3.Client
	BucketName string
	Endpoint   string
	Region     string
	BaseFolder string
}

func NewS3Client() (*S3Client, error) {
	endpoint := os.Getenv("DO_SPACES_ENDPOINT")
	key := os.Getenv("DO_SPACES_KEY")
	secret := os.Getenv("DO_SPACES_SECRET")
	region := os.Getenv("DO_SPACES_REGION")
	bucket := os.Getenv("DO_SPACES_BUCKET")
	baseFolder := os.Getenv("DO_SPACES_PATH")

	if endpoint == "" || key == "" || secret == "" || bucket == "" {
		return nil, fmt.Errorf("missing required S3/Spaces configuration")
	}

	r2Resolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
		return aws.Endpoint{
			URL: endpoint,
		}, nil
	})

	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithEndpointResolverWithOptions(r2Resolver),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(key, secret, "")),
		config.WithRegion(region),
	)
	if err != nil {
		return nil, err
	}

	client := s3.NewFromConfig(cfg)

	return &S3Client{
		Client:     client,
		BucketName: bucket,
		Endpoint:   endpoint,
		Region:     region,
		BaseFolder: baseFolder,
	}, nil
}

// UploadFile uploads a file to S3/Spaces and returns the public URL
func (s *S3Client) UploadFile(ctx context.Context, key string, data []byte, contentType string) (string, error) {
	// Add base folder if configured and key doesn't start with it
	finalKey := key
	if s.BaseFolder != "" && !strings.HasPrefix(key, s.BaseFolder) {
		// Ensure clean path joining
		base := strings.TrimSuffix(s.BaseFolder, "/")
		path := strings.TrimPrefix(key, "/")
		finalKey = base + "/" + path
	}

	// Detect content type if not provided
	if contentType == "" {
		contentType = http.DetectContentType(data)
	}

	_, err := s.Client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.BucketName),
		Key:         aws.String(finalKey),
		Body:        bytes.NewReader(data),
		ContentType: aws.String(contentType),
		ACL:         "public-read", // Ensure file is public
	})
	if err != nil {
		return "", err
	}

	return s.GeneratePublicURL(finalKey), nil
}

func (s *S3Client) GeneratePublicURL(key string) string {
	// Format: https://{bucket}.{region}.digitaloceanspaces.com/{key}
	// Note: DO_SPACES_ENDPOINT usually includes https:// and region
	// e.g., https://sgp1.digitaloceanspaces.com

	// If the endpoint is just the domain
	ep := s.Endpoint
	ep = strings.TrimPrefix(ep, "https://")
	ep = strings.TrimPrefix(ep, "http://")

	// If bucket is not in endpoint, prepend it
	// Standard DO Spaces URL format
	return fmt.Sprintf("https://%s.%s/%s", s.BucketName, ep, key)
}

// Package media is a service that uses S3-protocol clients to interact with an object store. MinIO is the object store in this use case.
// Service methods:
// - Presign generates a presigned upload URL
// - Head retrieves object metadata without downloading bytes
// - Delete removes an object
package media

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/FranciscoBarao/catalog/config"
	"github.com/FranciscoBarao/catalog/internal/logging"
	catalogmedia "github.com/FranciscoBarao/catalog/internal/media"
	"github.com/FranciscoBarao/catalog/internal/store"
)

// dummyRegion is required by the AWS SDK even when the endpoint is MinIO, which ignores it. It is a placeholder until a real S3 endpoint is used.
const dummyRegion = "us-east-1"

// objectAPI is the S3-protocol client used for HeadObject and DeleteObject operations on the object store.
type objectAPI interface {
	HeadObject(ctx context.Context, params *s3.HeadObjectInput, optFns ...func(*s3.Options)) (*s3.HeadObjectOutput, error)
	DeleteObject(ctx context.Context, params *s3.DeleteObjectInput, optFns ...func(*s3.Options)) (*s3.DeleteObjectOutput, error)
}

// presignerAPI is the S3-protocol presigning client used to generate presigned upload URLs.
type presignerAPI interface {
	PresignPutObject(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.PresignOptions)) (*v4.PresignedHTTPRequest, error)
}

// Service is an object-store adapter.
type Service struct {
	client        objectAPI
	presigner     presignerAPI
	bucket        string
	publicBaseURL string
	presignTTL    time.Duration
}

// Connect builds an object-store client from MediaConfig.
func Connect(ctx context.Context, cfg config.MediaConfig) (*Service, error) {
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx,
		awsconfig.WithRegion(dummyRegion),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, "")),
	)
	if err != nil {
		return nil, fmt.Errorf("media config: %w", err)
	}
	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(cfg.Endpoint)
		o.UsePathStyle = cfg.UsePathStyle
	})
	return New(client, s3.NewPresignClient(client), cfg), nil
}

// New constructs a Service with object-store clients
func New(client objectAPI, presigner presignerAPI, cfg config.MediaConfig) *Service {
	return &Service{
		client:        client,
		presigner:     presigner,
		bucket:        cfg.Bucket,
		publicBaseURL: strings.TrimRight(cfg.PublicBaseURL, "/"),
		presignTTL:    cfg.PresignTTL,
	}
}

// withPresignTTL sets the presigned upload URL expiry from the Service's configured presignTTL so an old or leaked URL cannot be used indefinitely.
func (s *Service) withPresignTTL(o *s3.PresignOptions) {
	o.Expires = s.presignTTL
}

// Presign cryptographically signs an upload request so the client can PUT to the object store without app credentials.
// It builds a time-limited signed PUT URL for key and contentType, and returns a catalogmedia.Upload with that URL and the headers the client must send.
func (s *Service) Presign(ctx context.Context, key string, contentType string) (catalogmedia.Upload, error) {
	out, err := s.presigner.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	}, s.withPresignTTL)
	if err != nil {
		logging.FromCtx(ctx).Error().Str("key", key).Msg("media presign failed")
		return catalogmedia.Upload{}, errors.New("media presign failed")
	}
	return catalogmedia.Upload{
		Method:    out.Method,
		URL:       out.URL,
		Headers:   buildUploadHeaders(out.SignedHeader, contentType),
		ExpiresIn: int(s.presignTTL.Seconds()),
	}, nil
}

// buildUploadHeaders returns the headers the client must send on the presigned PUT.
// The client must send exactly the Content-Type that was signed; otherwise MinIO rejects the PUT, so the service surfaces the signed value rather than letting the client choose freely.
func buildUploadHeaders(signed http.Header, contentType string) map[string]string {
	headers := map[string]string{"Content-Type": contentType}
	if signed != nil {
		if values := signed.Values("Content-Type"); len(values) > 0 {
			headers["Content-Type"] = values[0]
		}
	}
	return headers
}

// Head asks the object store for metadata only; no object bytes are downloaded.
// It verifies the object exists and reports content type and size so caller can confirm the stored object matches expectations without transferring content.
// Catalog calls it during upload completion and when resolving public URLs.
func (s *Service) Head(ctx context.Context, key string) (catalogmedia.ObjectInfo, error) {
	out, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		if isNotFound(err) {
			return catalogmedia.ObjectInfo{}, store.ErrNotFound
		}
		logging.FromCtx(ctx).Error().Str("key", key).Msg("media head failed")
		return catalogmedia.ObjectInfo{}, errors.New("media head failed")
	}
	info := catalogmedia.ObjectInfo{}
	if out.ContentType != nil {
		info.ContentType = *out.ContentType
	}
	if out.ContentLength != nil {
		info.Size = *out.ContentLength
	}
	return info, nil
}

// Delete removes key from the bucket.
func (s *Service) Delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		if isNotFound(err) {
			return nil
		}
		logging.FromCtx(ctx).Error().Str("key", key).Msg("media delete failed")
		return errors.New("media delete failed")
	}
	return nil
}

// PublicURL is the browser URL for key.
func (s *Service) PublicURL(key string) string {
	return s.publicBaseURL + "/" + key
}

// IsPublicURL reports whether rawURL is an object this service published.
func (s *Service) IsPublicURL(rawURL string) bool {
	return strings.HasPrefix(rawURL, s.publicBaseURL+"/")
}

func isNotFound(err error) bool {
	var apiErr interface{ ErrorCode() string }
	if errors.As(err, &apiErr) {
		switch apiErr.ErrorCode() {
		case "NotFound", "NoSuchKey", "NotFoundException":
			return true
		}
	}
	return false
}

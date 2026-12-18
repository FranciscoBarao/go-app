package media

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"github.com/FranciscoBarao/catalog/config"
	"github.com/FranciscoBarao/catalog/internal/store"
)

type apiError struct {
	code string
}

func (e apiError) Error() string     { return e.code }
func (e apiError) ErrorCode() string { return e.code }

type stubS3 struct {
	head    *s3.HeadObjectOutput
	headErr error
	delErr  error
}

func (s *stubS3) HeadObject(context.Context, *s3.HeadObjectInput, ...func(*s3.Options)) (*s3.HeadObjectOutput, error) {
	return s.head, s.headErr
}

func (s *stubS3) DeleteObject(context.Context, *s3.DeleteObjectInput, ...func(*s3.Options)) (*s3.DeleteObjectOutput, error) {
	return &s3.DeleteObjectOutput{}, s.delErr
}

type stubPresigner struct {
	req *v4.PresignedHTTPRequest
	err error
}

func (s *stubPresigner) PresignPutObject(
	context.Context,
	*s3.PutObjectInput,
	...func(*s3.PresignOptions),
) (*v4.PresignedHTTPRequest, error) {
	return s.req, s.err
}

type ServiceSuite struct {
	suite.Suite
	client    *stubS3
	presigner *stubPresigner
	service   *Service
}

func (suite *ServiceSuite) SetupTest() {
	suite.client = &stubS3{}
	suite.presigner = &stubPresigner{
		req: &v4.PresignedHTTPRequest{
			URL:          "http://minio:9000/catalog/boardgame/catan/thumbnail?X-Amz-Signature=sig",
			Method:       http.MethodPut,
			SignedHeader: http.Header{"Content-Type": []string{"image/webp"}},
		},
	}
	suite.service = New(suite.client, suite.presigner, config.MediaConfig{
		Bucket:        "catalog",
		PublicBaseURL: "http://localhost:9000/catalog/",
		PresignTTL:    5 * time.Minute,
	})
}

func (suite *ServiceSuite) TestPresign() {
	upload, err := suite.service.Presign(context.Background(), "boardgame/catan/thumbnail", "image/webp")
	suite.Require().NoError(err)
	suite.Assert().Equal(http.MethodPut, upload.Method)
	suite.Assert().Equal(suite.presigner.req.URL, upload.URL)
	suite.Assert().Equal("image/webp", upload.Headers["Content-Type"])
	suite.Assert().Equal(300, upload.ExpiresIn)
}

func (suite *ServiceSuite) TestPresign_Error() {
	suite.presigner.err = assert.AnError
	_, err := suite.service.Presign(context.Background(), "boardgame/catan/thumbnail", "image/webp")
	suite.Assert().EqualError(err, "media presign failed")
	suite.Assert().NotErrorIs(err, assert.AnError)
}

func (suite *ServiceSuite) TestHead() {
	suite.client.head = &s3.HeadObjectOutput{
		ContentType:   aws.String("image/png"),
		ContentLength: aws.Int64(2048),
	}
	info, err := suite.service.Head(context.Background(), "boardgame/catan/thumbnail")
	suite.Require().NoError(err)
	suite.Assert().Equal("image/png", info.ContentType)
	suite.Assert().Equal(int64(2048), info.Size)
}

func (suite *ServiceSuite) TestHead_NotFound() {
	suite.client.headErr = apiError{code: "NotFound"}
	_, err := suite.service.Head(context.Background(), "boardgame/catan/thumbnail")
	suite.Assert().ErrorIs(err, store.ErrNotFound)
}

func (suite *ServiceSuite) TestHead_Unexpected() {
	suite.client.headErr = assert.AnError
	_, err := suite.service.Head(context.Background(), "boardgame/catan/thumbnail")
	suite.Assert().EqualError(err, "media head failed")
}

func (suite *ServiceSuite) TestDelete() {
	suite.Require().NoError(suite.service.Delete(context.Background(), "boardgame/catan/thumbnail"))
}

func (suite *ServiceSuite) TestDelete_NotFound() {
	suite.client.delErr = apiError{code: "NoSuchKey"}
	suite.Require().NoError(suite.service.Delete(context.Background(), "boardgame/catan/thumbnail"))
}

func (suite *ServiceSuite) TestDelete_Unexpected() {
	suite.client.delErr = assert.AnError
	err := suite.service.Delete(context.Background(), "boardgame/catan/thumbnail")
	suite.Assert().EqualError(err, "media delete failed")
}

func (suite *ServiceSuite) TestPublicURL() {
	suite.Assert().Equal(
		"http://localhost:9000/catalog/boardgame/catan/thumbnail",
		suite.service.PublicURL("boardgame/catan/thumbnail"),
	)
	suite.Assert().True(suite.service.IsPublicURL("http://localhost:9000/catalog/boardgame/catan/thumbnail"))
	suite.Assert().False(suite.service.IsPublicURL("https://cf.geekdo-images.com/t.webp"))
}

func (suite *ServiceSuite) TestIsNotFound() {
	suite.Require().True(isNotFound(apiError{code: "NotFound"}))
	suite.Require().True(isNotFound(apiError{code: "NoSuchKey"}))
	suite.Assert().False(isNotFound(assert.AnError))
}

func TestServiceSuite(t *testing.T) {
	suite.Run(t, new(ServiceSuite))
}

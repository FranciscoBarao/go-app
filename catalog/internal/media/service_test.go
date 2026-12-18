package media

import (
	"context"
	"testing"

	"github.com/FranciscoBarao/catalog/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type fakeDatabase struct {
	upsert    Record
	upsertErr error
	deleted   Record
	deleteErr error
	listed    []Record
	listErr   error
}

func (f *fakeDatabase) UpsertMedia(_ context.Context, rec Record) error {
	f.upsert = rec
	return f.upsertErr
}

func (f *fakeDatabase) GetMedia(context.Context, Resource, uint, Type) (Record, error) {
	return Record{}, nil
}

func (f *fakeDatabase) DeleteMedia(_ context.Context, _ Resource, _ uint, _ Type) (Record, error) {
	return f.deleted, f.deleteErr
}

func (f *fakeDatabase) ListMedia(context.Context, Resource, []uint) ([]Record, error) {
	return f.listed, f.listErr
}

func (f *fakeDatabase) DeleteMediaForResources(context.Context, Resource, []uint) error {
	return nil
}

type fakeMediaStore struct {
	upload     Upload
	presignErr error
	info       ObjectInfo
	headErr    error
	deleteErr  error
	deleteKeys []string
	publicBase string
}

func (f *fakeMediaStore) Presign(_ context.Context, _ string, contentType string) (Upload, error) {
	upload := f.upload
	if upload.Headers == nil {
		upload.Headers = map[string]string{}
	}
	upload.Headers["Content-Type"] = contentType
	return upload, f.presignErr
}

func (f *fakeMediaStore) Head(_ context.Context, _ string) (ObjectInfo, error) {
	return f.info, f.headErr
}

func (f *fakeMediaStore) Delete(_ context.Context, key string) error {
	f.deleteKeys = append(f.deleteKeys, key)
	return f.deleteErr
}

func (f *fakeMediaStore) PublicURL(key string) string {
	return f.publicBase + "/" + key
}

func (f *fakeMediaStore) IsPublicURL(rawURL string) bool {
	return len(rawURL) >= len(f.publicBase+"/") && rawURL[:len(f.publicBase)+1] == f.publicBase+"/"
}

type ServiceSuite struct {
	suite.Suite
	db         *fakeDatabase
	mediaStore *fakeMediaStore
	svc        *Service
}

func (suite *ServiceSuite) SetupTest() {
	suite.db = &fakeDatabase{}
	suite.mediaStore = &fakeMediaStore{
		upload: Upload{
			Method:    "PUT",
			URL:       "http://media.test/put",
			ExpiresIn: 300,
		},
		info:       ObjectInfo{ContentType: string(ContentTypeWebP), Size: 1024},
		publicBase: "http://localhost:9000/catalog",
	}
	suite.svc = NewService(suite.db, suite.mediaStore)
}

func (suite *ServiceSuite) TestPresign() {
	got, err := suite.svc.Presign(context.Background(), ResourceBoardgame, 1, "catan", TypeThumbnail, string(ContentTypeWebP))
	suite.Require().NoError(err)
	suite.Assert().Equal("PUT", got.Method)
	suite.Assert().Equal("http://media.test/put", got.URL)
	suite.Assert().Equal(string(ContentTypeWebP), got.Headers["Content-Type"])
}

func (suite *ServiceSuite) TestPresign_InvalidContentType() {
	_, err := suite.svc.Presign(context.Background(), ResourceBoardgame, 1, "catan", TypeThumbnail, "image/svg+xml")
	suite.Assert().ErrorIs(err, ErrValidation)
}

func (suite *ServiceSuite) TestPresign_InvalidType() {
	_, err := suite.svc.Presign(context.Background(), ResourceBoardgame, 1, "catan", Type("gallery"), string(ContentTypeWebP))
	suite.Assert().ErrorIs(err, ErrValidation)
}

func (suite *ServiceSuite) TestPresign_ObjectError() {
	suite.mediaStore.presignErr = assert.AnError
	_, err := suite.svc.Presign(context.Background(), ResourceBoardgame, 1, "catan", TypeThumbnail, string(ContentTypeWebP))
	suite.Assert().Error(err)
	suite.Assert().NotErrorIs(err, assert.AnError)
	suite.Assert().Contains(err.Error(), "internal error")
}

func (suite *ServiceSuite) TestComplete() {
	slot, err := suite.svc.Complete(context.Background(), ResourceBoardgame, 1, "catan", TypeThumbnail, string(ContentTypeWebP))
	suite.Require().NoError(err)
	suite.Assert().Equal("http://localhost:9000/catalog/boardgame/catan/thumbnail", slot.URL)
	suite.Assert().Equal(ContentTypeWebP, slot.ContentType)
	suite.Assert().Equal("boardgame/catan/thumbnail", suite.db.upsert.Key)
	suite.Assert().Equal(ResourceBoardgame, suite.db.upsert.Resource)
	suite.Assert().Equal(uint(1), suite.db.upsert.ResourceID)
}

func (suite *ServiceSuite) TestComplete_HeadMissing() {
	suite.mediaStore.headErr = store.ErrNotFound
	_, err := suite.svc.Complete(context.Background(), ResourceBoardgame, 1, "catan", TypeThumbnail, string(ContentTypeWebP))
	suite.Assert().ErrorIs(err, ErrNotFound)
	suite.Assert().Equal(Record{}, suite.db.upsert)
}

func (suite *ServiceSuite) TestComplete_SizeTooLarge() {
	suite.mediaStore.info.Size = MaxSize + 1
	_, err := suite.svc.Complete(context.Background(), ResourceBoardgame, 1, "catan", TypeThumbnail, string(ContentTypeWebP))
	suite.Assert().ErrorIs(err, ErrValidation)
	suite.Assert().Equal(Record{}, suite.db.upsert)
}

func (suite *ServiceSuite) TestComplete_EmptyObject() {
	suite.mediaStore.info.Size = 0
	_, err := suite.svc.Complete(context.Background(), ResourceBoardgame, 1, "catan", TypeThumbnail, string(ContentTypeWebP))
	suite.Assert().ErrorIs(err, ErrValidation)
}

func (suite *ServiceSuite) TestComplete_HeadContentTypeRejected() {
	suite.mediaStore.info.ContentType = "text/html"
	_, err := suite.svc.Complete(context.Background(), ResourceBoardgame, 1, "catan", TypeThumbnail, string(ContentTypeWebP))
	suite.Assert().ErrorIs(err, ErrValidation)
}

func (suite *ServiceSuite) TestDelete() {
	suite.db.deleted = Record{
		Key: "boardgame/catan/thumbnail",
		URL: "http://localhost:9000/catalog/boardgame/catan/thumbnail",
	}
	err := suite.svc.Delete(context.Background(), ResourceBoardgame, 1, TypeThumbnail)
	suite.Require().NoError(err)
	suite.Assert().Equal([]string{"boardgame/catan/thumbnail"}, suite.mediaStore.deleteKeys)
}

func (suite *ServiceSuite) TestDelete_MissingIsNoop() {
	suite.db.deleteErr = store.ErrNotFound
	err := suite.svc.Delete(context.Background(), ResourceBoardgame, 1, TypeThumbnail)
	suite.Require().NoError(err)
	suite.Assert().Empty(suite.mediaStore.deleteKeys)
}

func (suite *ServiceSuite) TestDelete_ObjectDeleteError() {
	suite.db.deleted = Record{
		Key: "boardgame/catan/thumbnail",
		URL: "http://localhost:9000/catalog/boardgame/catan/thumbnail",
	}
	suite.mediaStore.deleteErr = assert.AnError
	err := suite.svc.Delete(context.Background(), ResourceBoardgame, 1, TypeThumbnail)
	suite.Require().NoError(err)
	suite.Assert().Equal([]string{"boardgame/catan/thumbnail"}, suite.mediaStore.deleteKeys)
}

func (suite *ServiceSuite) TestDeleteBatchFromStore_SkipsExternal() {
	suite.svc.DeleteBatchFromStore(context.Background(), []Record{
		{Key: "boardgame/catan/thumbnail", URL: "https://cdn.example/t.webp"},
		{Key: "boardgame/catan/cover", URL: "http://localhost:9000/catalog/boardgame/catan/cover"},
	})
	suite.Assert().Equal([]string{"boardgame/catan/cover"}, suite.mediaStore.deleteKeys)
}

func TestServiceSuite(t *testing.T) {
	suite.Run(t, new(ServiceSuite))
}

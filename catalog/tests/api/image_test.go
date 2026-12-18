package tests

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/steinfletcher/apitest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"go.uber.org/mock/gomock"

	"github.com/FranciscoBarao/catalog/internal/boardgame"
	"github.com/FranciscoBarao/catalog/internal/category"
	"github.com/FranciscoBarao/catalog/internal/media"
	"github.com/FranciscoBarao/catalog/internal/store"
)

type ImageSuite struct {
	suite.Suite
	base *Base
}

func (suite *ImageSuite) SetupTest() {
	suite.base = NewBase(suite.T())
}

func (suite *ImageSuite) TestPresignUnauthorized() {
	apitest.New().
		HandlerFunc(suite.base.router.ServeHTTP).
		Post("/api/boardgame/catan/images/thumbnail/uploads").
		JSON(`{"content_type":"image/webp"}`).
		Expect(suite.T()).
		Status(http.StatusUnauthorized).
		End()
}

func (suite *ImageSuite) TestPresignInvalidType() {
	apitest.New().
		HandlerFunc(suite.base.router.ServeHTTP).
		Post("/api/boardgame/catan/images/gallery/uploads").
		Header("Authorization", "Bearer "+suite.base.oauthHeader).
		JSON(`{"content_type":"image/webp"}`).
		Expect(suite.T()).
		Status(http.StatusBadRequest).
		End()
}

func (suite *ImageSuite) TestPresignInvalidContentType() {
	suite.base.dbMock.EXPECT().
		GetBoardgameBySlug(gomock.Any(), "catan").
		Return(boardgame.Boardgame{ID: 1, Slug: "catan", Name: "Catan", MinPlayers: 2, MaxPlayers: 4}, nil)

	apitest.New().
		HandlerFunc(suite.base.router.ServeHTTP).
		Post("/api/boardgame/catan/images/thumbnail/uploads").
		Header("Authorization", "Bearer "+suite.base.oauthHeader).
		JSON(`{"content_type":"image/svg+xml"}`).
		Expect(suite.T()).
		Status(http.StatusBadRequest).
		End()
}

func (suite *ImageSuite) TestPresign() {
	suite.base.dbMock.EXPECT().
		GetBoardgameBySlug(gomock.Any(), "catan").
		Return(boardgame.Boardgame{ID: 1, Slug: "catan", Name: "Catan", MinPlayers: 2, MaxPlayers: 4}, nil)

	apitest.New().
		HandlerFunc(suite.base.router.ServeHTTP).
		Post("/api/boardgame/catan/images/thumbnail/uploads").
		Header("Authorization", "Bearer "+suite.base.oauthHeader).
		JSON(`{"content_type":"image/webp"}`).
		Expect(suite.T()).
		Status(http.StatusOK).
		Assert(func(res *http.Response, _ *http.Request) error {
			var body media.Upload
			assert.NoError(suite.T(), json.NewDecoder(res.Body).Decode(&body))
			assert.Equal(suite.T(), "PUT", body.Method)
			assert.Equal(suite.T(), "http://media.test/put", body.URL)
			return nil
		}).
		End()
}

func (suite *ImageSuite) TestComplete() {
	suite.base.dbMock.EXPECT().
		GetBoardgameBySlug(gomock.Any(), "catan").
		Return(boardgame.Boardgame{ID: 1, Slug: "catan", Name: "Catan", MinPlayers: 2, MaxPlayers: 4}, nil)
	suite.base.dbMock.EXPECT().
		UpsertMedia(gomock.Any(), gomock.Any()).
		Return(nil)

	apitest.New().
		HandlerFunc(suite.base.router.ServeHTTP).
		Post("/api/boardgame/catan/images/thumbnail").
		Header("Authorization", "Bearer "+suite.base.oauthHeader).
		JSON(`{"content_type":"image/webp"}`).
		Expect(suite.T()).
		Status(http.StatusOK).
		Body(`{"url":"http://localhost:9000/catalog/boardgame/catan/thumbnail","content_type":"image/webp"}`).
		End()
}

func (suite *ImageSuite) TestCompleteTooLarge() {
	suite.base.mediaStore.info.Size = media.MaxSize + 1
	suite.base.dbMock.EXPECT().
		GetBoardgameBySlug(gomock.Any(), "catan").
		Return(boardgame.Boardgame{ID: 1, Slug: "catan", Name: "Catan", MinPlayers: 2, MaxPlayers: 4}, nil)

	apitest.New().
		HandlerFunc(suite.base.router.ServeHTTP).
		Post("/api/boardgame/catan/images/thumbnail").
		Header("Authorization", "Bearer "+suite.base.oauthHeader).
		JSON(`{"content_type":"image/webp"}`).
		Expect(suite.T()).
		Status(http.StatusBadRequest).
		End()
}

func (suite *ImageSuite) TestCompleteHeadMissing() {
	suite.base.mediaStore.headErr = store.ErrNotFound
	suite.base.dbMock.EXPECT().
		GetBoardgameBySlug(gomock.Any(), "catan").
		Return(boardgame.Boardgame{ID: 1, Slug: "catan", Name: "Catan", MinPlayers: 2, MaxPlayers: 4}, nil)

	apitest.New().
		HandlerFunc(suite.base.router.ServeHTTP).
		Post("/api/boardgame/catan/images/thumbnail").
		Header("Authorization", "Bearer "+suite.base.oauthHeader).
		JSON(`{"content_type":"image/webp"}`).
		Expect(suite.T()).
		Status(http.StatusNotFound).
		End()
}

func (suite *ImageSuite) TestGetShowsThumbnail() {
	thumb := &media.Slot{URL: "http://localhost:9000/catalog/boardgame/catan/thumbnail", ContentType: media.ContentTypeWebP}
	suite.base.dbMock.EXPECT().
		GetBoardgameBySlug(gomock.Any(), "catan").
		Return(boardgame.Boardgame{
			ID: 1, Slug: "catan", Name: "Catan", MinPlayers: 2, MaxPlayers: 4, Thumbnail: thumb,
		}, nil)

	apitest.New().
		HandlerFunc(suite.base.router.ServeHTTP).
		Get("/api/boardgame/catan").
		Expect(suite.T()).
		Status(http.StatusOK).
		End()
}

func (suite *ImageSuite) TestListHasThumbnailNotCover() {
	thumb := &media.Slot{URL: "http://localhost:9000/catalog/boardgame/catan/thumbnail", ContentType: media.ContentTypeWebP}
	suite.base.dbMock.EXPECT().
		GetAllBoardgames(gomock.Any(), gomock.Any(), false).
		Return([]boardgame.Boardgame{{
			ID: 1, Slug: "catan", Name: "Catan", MinPlayers: 2, MaxPlayers: 4, Thumbnail: thumb,
		}}, 1, nil)

	apitest.New().
		HandlerFunc(suite.base.router.ServeHTTP).
		Get("/api/boardgame").
		Expect(suite.T()).
		Status(http.StatusOK).
		Assert(func(res *http.Response, _ *http.Request) error {
			raw, err := io.ReadAll(res.Body)
			assert.NoError(suite.T(), err)
			body := string(raw)
			assert.Contains(suite.T(), body, `"thumbnail"`)
			assert.False(suite.T(), strings.Contains(body, `"cover"`))
			return nil
		}).
		End()
}

func (suite *ImageSuite) TestCategoryCoverCompleteAllowed() {
	suite.base.dbMock.EXPECT().
		GetCategoryBySlug(gomock.Any(), "economic").
		Return(category.Category{ID: 2, Slug: "economic", Name: "Economic"}, nil)
	suite.base.dbMock.EXPECT().
		UpsertMedia(gomock.Any(), gomock.Any()).
		Return(nil)

	apitest.New().
		HandlerFunc(suite.base.router.ServeHTTP).
		Post("/api/category/economic/images/cover").
		Header("Authorization", "Bearer "+suite.base.oauthHeader).
		JSON(`{"content_type":"image/png"}`).
		Expect(suite.T()).
		Status(http.StatusOK).
		End()
}

func (suite *ImageSuite) TestSoftDeleteDoesNotDeleteObjects() {
	suite.base.dbMock.EXPECT().
		GetBoardgameBySlug(gomock.Any(), "catan").
		Return(boardgame.Boardgame{ID: 1, Slug: "catan", Name: "Catan", MinPlayers: 2, MaxPlayers: 4}, nil)
	suite.base.dbMock.EXPECT().
		DeleteBoardgame(gomock.Any(), uint(1), false).
		Return(nil)

	apitest.New().
		HandlerFunc(suite.base.router.ServeHTTP).
		Delete("/api/boardgame/catan").
		Header("Authorization", "Bearer "+suite.base.oauthHeader).
		Expect(suite.T()).
		Status(http.StatusNoContent).
		End()
	assert.Empty(suite.T(), suite.base.mediaStore.deleteKeys)
}

func (suite *ImageSuite) TestHardDeleteSucceedsWhenObjectDeleteFails() {
	rec := media.Record{
		Key: "boardgame/catan/thumbnail", Type: media.TypeThumbnail,
		URL: "http://localhost:9000/catalog/boardgame/catan/thumbnail",
	}
	suite.base.mediaStore.deleteErr = assert.AnError
	suite.base.dbMock.EXPECT().
		GetBoardgameBySlug(gomock.Any(), "catan").
		Return(boardgame.Boardgame{ID: 1, Slug: "catan", Name: "Catan", MinPlayers: 2, MaxPlayers: 4}, nil)
	suite.base.dbMock.EXPECT().
		ListMedia(gomock.Any(), media.ResourceBoardgame, []uint{1}).
		Return([]media.Record{rec}, nil)
	suite.base.dbMock.EXPECT().
		DeleteBoardgame(gomock.Any(), uint(1), true).
		Return(nil)

	apitest.New().
		HandlerFunc(suite.base.router.ServeHTTP).
		Delete("/api/boardgame/catan").
		QueryParams(map[string]string{"hard": "true"}).
		Header("Authorization", "Bearer "+suite.base.oauthHeader).
		Expect(suite.T()).
		Status(http.StatusNoContent).
		End()
}

func (suite *ImageSuite) TestSlotDeleteSucceedsWhenObjectDeleteFails() {
	suite.base.mediaStore.deleteErr = assert.AnError
	suite.base.dbMock.EXPECT().
		GetBoardgameBySlug(gomock.Any(), "catan").
		Return(boardgame.Boardgame{ID: 1, Slug: "catan", Name: "Catan", MinPlayers: 2, MaxPlayers: 4}, nil)
	suite.base.dbMock.EXPECT().
		DeleteMedia(gomock.Any(), media.ResourceBoardgame, uint(1), media.TypeThumbnail).
		Return(media.Record{
			Key: "boardgame/catan/thumbnail",
			URL: "http://localhost:9000/catalog/boardgame/catan/thumbnail",
		}, nil)

	apitest.New().
		HandlerFunc(suite.base.router.ServeHTTP).
		Delete("/api/boardgame/catan/images/thumbnail").
		Header("Authorization", "Bearer "+suite.base.oauthHeader).
		Expect(suite.T()).
		Status(http.StatusNoContent).
		End()
}

func TestImageSuite(t *testing.T) {
	suite.Run(t, new(ImageSuite))
}

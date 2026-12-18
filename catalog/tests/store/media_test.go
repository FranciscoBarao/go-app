package store_test

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/FranciscoBarao/catalog/config"
	"github.com/FranciscoBarao/catalog/internal/boardgame"
	"github.com/FranciscoBarao/catalog/internal/listopt"
	"github.com/FranciscoBarao/catalog/internal/media"
	"github.com/FranciscoBarao/catalog/internal/slug"
	"github.com/FranciscoBarao/catalog/internal/store"
	"github.com/FranciscoBarao/catalog/internal/store/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/suite"
)

type MediaSuite struct {
	suite.Suite
	db    *postgres.Postgres
	admin *pgxpool.Pool
	cfg   *config.PostgresConfig
}

func (suite *MediaSuite) SetupSuite() {
	port, stop, err := startTestPostgres("catalog-store-media")
	suite.Require().NoError(err)
	suite.T().Cleanup(stop)

	_, filename, _, _ := runtime.Caller(0)
	migrationDir := filepath.Join(filepath.Dir(filename), "..", "..", "internal", "store", "postgres", "migrations")

	ctx := context.Background()
	suite.cfg = &config.PostgresConfig{
		Host:          "localhost",
		Username:      "postgres",
		Password:      "postgres",
		Port:          fmt.Sprintf("%d", port),
		Database:      "postgres",
		MigrationPath: migrationDir,
	}

	suite.db, err = postgres.Connect(ctx, suite.cfg)
	suite.Require().NoError(err)

	suite.admin, err = pgxpool.New(ctx, fmt.Sprintf(
		"host=localhost port=%s user=postgres password=postgres dbname=postgres sslmode=disable",
		suite.cfg.Port,
	))
	suite.Require().NoError(err)
}

func (suite *MediaSuite) TearDownSuite() {
	if suite.db != nil {
		suite.db.Shutdown()
	}
	if suite.admin != nil {
		suite.admin.Close()
	}
}

func (suite *MediaSuite) TearDownTest() {
	_, err := suite.admin.Exec(context.Background(), `
		TRUNCATE TABLE
			media,
			boardgames
		RESTART IDENTITY CASCADE`)
	suite.Require().NoError(err)
}

func (suite *MediaSuite) createBoardgame(name string) boardgame.Boardgame {
	created, err := suite.db.CreateBoardgame(context.Background(), boardgame.CreateBoardgameDTO{
		Name:       name,
		Slug:       slug.FromName(name),
		MinPlayers: 1,
		MaxPlayers: 4,
	})
	suite.Require().NoError(err)
	return created
}

func (suite *MediaSuite) upsertSlot(bg boardgame.Boardgame, typ media.Type, rawURL string) {
	err := suite.db.UpsertMedia(context.Background(), media.Record{
		Key:         string(media.ResourceBoardgame) + "/" + bg.Slug + "/" + string(typ),
		Type:        typ,
		Resource:    media.ResourceBoardgame,
		ResourceID:  bg.ID,
		URL:         rawURL,
		ContentType: media.ContentTypeWebP,
	})
	suite.Require().NoError(err)
}

func (suite *MediaSuite) TestUpsertReplacesSameKey() {
	ctx := context.Background()
	bg := suite.createBoardgame("Catan")
	suite.upsertSlot(bg, media.TypeThumbnail, "https://cdn.example/old.webp")
	suite.upsertSlot(bg, media.TypeThumbnail, "https://cdn.example/new.webp")

	rec, err := suite.db.GetMedia(ctx, media.ResourceBoardgame, bg.ID, media.TypeThumbnail)
	suite.Require().NoError(err)
	suite.Assert().Equal("boardgame/catan/thumbnail", rec.Key)
	suite.Assert().Equal("https://cdn.example/new.webp", rec.URL)
}

func (suite *MediaSuite) TestUniqueKeyAndType() {
	ctx := context.Background()
	_, err := suite.admin.Exec(ctx, `
		INSERT INTO media (key, type, resource_type, resource_id, url, content_type)
		VALUES ('boardgame/catan/thumbnail', 'thumbnail', 'boardgame', 1, 'https://a.example/x', 'image/webp')`)
	suite.Require().NoError(err)

	_, err = suite.admin.Exec(ctx, `
		INSERT INTO media (key, type, resource_type, resource_id, url, content_type)
		VALUES ('boardgame/catan/thumbnail', 'thumbnail', 'boardgame', 2, 'https://a.example/y', 'image/webp')`)
	suite.Assert().Error(err)
}

func (suite *MediaSuite) TestUniqueSlotPerResource() {
	ctx := context.Background()
	_, err := suite.admin.Exec(ctx, `
		INSERT INTO media (key, type, resource_type, resource_id, url, content_type)
		VALUES ('boardgame/catan/thumbnail', 'thumbnail', 'boardgame', 1, 'https://a.example/x', 'image/webp')`)
	suite.Require().NoError(err)

	_, err = suite.admin.Exec(ctx, `
		INSERT INTO media (key, type, resource_type, resource_id, url, content_type)
		VALUES ('boardgame/other/thumbnail', 'thumbnail', 'boardgame', 1, 'https://a.example/y', 'image/webp')`)
	suite.Assert().Error(err)
}

func (suite *MediaSuite) TestExternalURLKeepsLogicalKey() {
	ctx := context.Background()
	bg := suite.createBoardgame("Catan")
	suite.upsertSlot(bg, media.TypeThumbnail, "https://cf.geekdo-images.com/t.webp")

	rec, err := suite.db.GetMedia(ctx, media.ResourceBoardgame, bg.ID, media.TypeThumbnail)
	suite.Require().NoError(err)
	suite.Assert().Equal("boardgame/catan/thumbnail", rec.Key)
	suite.Assert().Equal("https://cf.geekdo-images.com/t.webp", rec.URL)
}

func (suite *MediaSuite) TestListAttachesThumbnailNotCover() {
	ctx := context.Background()
	bg := suite.createBoardgame("Catan")
	suite.upsertSlot(bg, media.TypeThumbnail, "https://cdn.example/t.webp")
	suite.upsertSlot(bg, media.TypeCover, "https://cdn.example/c.webp")

	all, total, err := suite.db.GetAllBoardgames(ctx, listopt.NewQuery(), false)
	suite.Require().NoError(err)
	suite.Assert().Equal(1, total)
	suite.Require().Len(all, 1)
	suite.Require().NotNil(all[0].Thumbnail)
	suite.Assert().Equal("https://cdn.example/t.webp", all[0].Thumbnail.URL)
	suite.Assert().Nil(all[0].Cover)

	got, err := suite.db.GetBoardgameBySlug(ctx, "catan")
	suite.Require().NoError(err)
	suite.Require().NotNil(got.Thumbnail)
	suite.Require().NotNil(got.Cover)
	suite.Assert().Equal("https://cdn.example/c.webp", got.Cover.URL)
}

func (suite *MediaSuite) TestSoftDeleteKeepsMedia() {
	ctx := context.Background()
	bg := suite.createBoardgame("Catan")
	suite.upsertSlot(bg, media.TypeThumbnail, "https://cdn.example/t.webp")

	suite.Require().NoError(suite.db.DeleteBoardgame(ctx, bg.ID, false))

	_, err := suite.db.GetBoardgameBySlug(ctx, "catan")
	suite.Assert().ErrorIs(err, store.ErrNotFound)

	records, err := suite.db.ListMedia(ctx, media.ResourceBoardgame, []uint{bg.ID})
	suite.Require().NoError(err)
	suite.Require().Len(records, 1)
	suite.Assert().Equal("boardgame/catan/thumbnail", records[0].Key)
}

func (suite *MediaSuite) TestHardDeleteRemovesMedia() {
	ctx := context.Background()
	bg := suite.createBoardgame("Catan")
	suite.upsertSlot(bg, media.TypeThumbnail, "https://cdn.example/t.webp")
	suite.upsertSlot(bg, media.TypeCover, "https://cdn.example/c.webp")

	suite.Require().NoError(suite.db.DeleteBoardgame(ctx, bg.ID, true))

	records, err := suite.db.ListMedia(ctx, media.ResourceBoardgame, []uint{bg.ID})
	suite.Require().NoError(err)
	suite.Assert().Empty(records)
}

func TestMediaSuite(t *testing.T) {
	suite.Run(t, new(MediaSuite))
}

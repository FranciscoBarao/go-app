package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"github.com/FranciscoBarao/catalog/internal/media"
	"github.com/FranciscoBarao/catalog/internal/store"
)

type MediaSuite struct {
	suite.Suite
}

func (suite *MediaSuite) TestUpsertMedia() {
	db := &Postgres{pool: &fakeDB{}}
	err := db.UpsertMedia(context.Background(), media.Record{
		Key: "boardgame/catan/thumbnail", Type: media.TypeThumbnail,
		Resource: media.ResourceBoardgame, ResourceID: 1,
		URL: "http://localhost:9000/catalog/boardgame/catan/thumbnail", ContentType: media.ContentTypeWebP,
	})
	suite.Assert().NoError(err)
}

func (suite *MediaSuite) TestGetMedia() {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	db := &Postgres{pool: &fakeDB{queued: []pgx.Rows{mediaRows(now)}}}

	rec, err := db.GetMedia(context.Background(), media.ResourceBoardgame, 1, media.TypeThumbnail)

	suite.Require().NoError(err)
	suite.Assert().Equal("boardgame/catan/thumbnail", rec.Key)
	suite.Assert().Equal(media.TypeThumbnail, rec.Type)
	suite.Assert().Equal(media.ResourceBoardgame, rec.Resource)
	suite.Assert().Equal(uint(1), rec.ResourceID)
}

func (suite *MediaSuite) TestGetMedia_NotFound() {
	db := &Postgres{pool: &fakeDB{}}

	_, err := db.GetMedia(context.Background(), media.ResourceBoardgame, 1, media.TypeThumbnail)

	suite.Assert().ErrorIs(err, store.ErrNotFound)
}

func (suite *MediaSuite) TestDeleteMedia() {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	db := &Postgres{pool: &fakeDB{queued: []pgx.Rows{mediaRows(now)}}}

	rec, err := db.DeleteMedia(context.Background(), media.ResourceBoardgame, 1, media.TypeThumbnail)

	suite.Require().NoError(err)
	suite.Assert().Equal("boardgame/catan/thumbnail", rec.Key)
}

func (suite *MediaSuite) TestListMedia_EmptyIDs() {
	db := &Postgres{pool: &fakeDB{queryErr: assert.AnError}}

	records, err := db.ListMedia(context.Background(), media.ResourceBoardgame, nil)

	suite.Require().NoError(err)
	suite.Assert().Nil(records)
}

func (suite *MediaSuite) TestListMedia() {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	db := &Postgres{pool: &fakeDB{queued: []pgx.Rows{mediaRows(now)}}}

	records, err := db.ListMedia(context.Background(), media.ResourceBoardgame, []uint{1})

	suite.Require().NoError(err)
	suite.Require().Len(records, 1)
	suite.Assert().Equal("boardgame/catan/thumbnail", records[0].Key)
}

func (suite *MediaSuite) TestDeleteMediaForResources_Empty() {
	db := &Postgres{pool: &fakeDB{execErr: assert.AnError}}

	err := db.DeleteMediaForResources(context.Background(), media.ResourceBoardgame, nil)

	suite.Assert().NoError(err)
}

func mediaRows(now time.Time) *fakeRows {
	return &fakeRows{scans: []func(dest ...any) error{
		func(dest ...any) error {
			return assign(dest,
				"boardgame/catan/thumbnail", "thumbnail", "boardgame", uint(1),
				"http://localhost:9000/catalog/boardgame/catan/thumbnail", "image/webp", now, now,
			)
		},
	}}
}

func TestMediaSuite(t *testing.T) {
	suite.Run(t, new(MediaSuite))
}

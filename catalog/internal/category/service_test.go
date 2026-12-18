package category

import (
	"context"
	"testing"

	"github.com/FranciscoBarao/catalog/internal/listopt"
	"github.com/FranciscoBarao/catalog/internal/media"
	"github.com/FranciscoBarao/catalog/internal/store"
	"github.com/stretchr/testify/suite"
	"go.uber.org/mock/gomock"
)

type CategoryServiceSuite struct {
	suite.Suite
	ctrl             *gomock.Controller
	mockDB           *MockDatabase
	mockMediaService *MockMediaService
	service          *Service
}

func (suite *CategoryServiceSuite) SetupTest() {
	suite.ctrl = gomock.NewController(suite.T())
	suite.mockDB = NewMockDatabase(suite.ctrl)
	suite.mockMediaService = NewMockMediaService(suite.ctrl)
	suite.service = NewService(suite.mockDB, suite.mockMediaService)
}

func (suite *CategoryServiceSuite) TearDownTest() {
	suite.ctrl.Finish()
}

func (suite *CategoryServiceSuite) TestCreate() {
	suite.mockDB.EXPECT().GetCategoryBySlug(gomock.Any(), "strategy").Return(Category{}, store.ErrNotFound)
	suite.mockDB.EXPECT().CreateCategory(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, c *Category) error {
			suite.Equal("strategy", c.Slug)
			suite.Equal("Strategy", c.Name)
			return nil
		},
	)

	cat, err := suite.service.Create(context.Background(), &CreateCategoryRequest{Name: "Strategy"})
	suite.Assert().NoError(err)
	suite.Assert().Equal("strategy", cat.Slug)
}

func (suite *CategoryServiceSuite) TestCreate_DuplicateSlug() {
	suite.mockDB.EXPECT().GetCategoryBySlug(gomock.Any(), "strategy").Return(Category{Slug: "strategy", Name: "Strategy"}, nil)

	_, err := suite.service.Create(context.Background(), &CreateCategoryRequest{Name: "Strategy"})
	suite.Assert().ErrorIs(err, ErrAlreadyExists)
	suite.Assert().ErrorContains(err, "slug \"strategy\" already in use")
}

func (suite *CategoryServiceSuite) TestCreate_EmptySlug() {
	_, err := suite.service.Create(context.Background(), &CreateCategoryRequest{Name: "!!!"})
	suite.Assert().ErrorIs(err, ErrValidation)
	suite.Assert().ErrorContains(err, "name must contain slug-able characters")
}

func (suite *CategoryServiceSuite) TestGet() {
	expected := Category{Slug: "strategy", Name: "Strategy"}
	suite.mockDB.EXPECT().GetCategoryBySlug(gomock.Any(), "strategy").Return(expected, nil)

	cat, err := suite.service.Get(context.Background(), "strategy")
	suite.Assert().NoError(err)
	suite.Assert().Equal(expected, cat)
}

func (suite *CategoryServiceSuite) TestGet_NotFound() {
	ctx := context.Background()
	suite.mockDB.EXPECT().GetCategoryBySlug(ctx, "missing").Return(Category{}, store.ErrNotFound)

	_, err := suite.service.Get(ctx, "missing")
	suite.Assert().ErrorIs(err, ErrNotFound)
	suite.Assert().ErrorContains(err, "category \"missing\"")
}

func (suite *CategoryServiceSuite) TestGetIDBySlug() {
	ctx := context.Background()
	suite.mockDB.EXPECT().GetCategoryIDBySlug(ctx, "strategy").Return(uint(3), nil)

	id, err := suite.service.GetIDBySlug(ctx, "strategy")
	suite.Assert().NoError(err)
	suite.Assert().Equal(uint(3), id)
}

func (suite *CategoryServiceSuite) TestGetIDBySlug_NotFound() {
	ctx := context.Background()
	suite.mockDB.EXPECT().GetCategoryIDBySlug(ctx, "missing").Return(uint(0), store.ErrNotFound)

	id, err := suite.service.GetIDBySlug(ctx, "missing")
	suite.Assert().ErrorIs(err, ErrNotFound)
	suite.Assert().Equal(uint(0), id)
}

func (suite *CategoryServiceSuite) TestGetAll() {
	expected := []Category{{Slug: "strategy", Name: "Strategy"}}
	wantQuery := listopt.Query{
		Sort:       listopt.Sort{Column: "name", Order: "asc"},
		Pagination: listopt.Pagination{Page: listopt.DefaultPage, PageSize: listopt.DefaultPageSize},
	}
	suite.mockDB.EXPECT().GetAllCategories(gomock.Any(), wantQuery).Return(expected, len(expected), nil)

	categories, total, err := suite.service.GetAll(context.Background(), listopt.NewQuery(listopt.WithSort(listopt.Sort{Column: "name", Order: "asc"})))
	suite.Assert().NoError(err)
	suite.Assert().Equal(expected, categories)
	suite.Assert().Equal(len(expected), total)
}

func (suite *CategoryServiceSuite) TestDelete() {
	suite.mockDB.EXPECT().DeleteCategory(gomock.Any(), "strategy", false).Return(nil)

	err := suite.service.Delete(context.Background(), "strategy", false)
	suite.Assert().NoError(err)
}

func (suite *CategoryServiceSuite) TestDelete_Hard() {
	ctx := context.Background()
	existing := Category{ID: 1, Slug: "strategy", Name: "Strategy"}
	suite.mockDB.EXPECT().GetCategoryBySlug(ctx, "strategy").Return(existing, nil)
	suite.mockMediaService.EXPECT().ListByResource(ctx, media.ResourceCategory, []uint{1}).Return(nil, nil)
	suite.mockDB.EXPECT().DeleteCategory(ctx, "strategy", true).Return(nil)
	suite.mockMediaService.EXPECT().DeleteBatchFromStore(ctx, gomock.Nil())

	err := suite.service.Delete(ctx, "strategy", true)
	suite.Assert().NoError(err)
}

func (suite *CategoryServiceSuite) TestDeleteNotFound() {
	suite.mockDB.EXPECT().DeleteCategory(gomock.Any(), "missing", false).Return(store.ErrNotFound)

	err := suite.service.Delete(context.Background(), "missing", false)
	suite.Assert().ErrorIs(err, ErrNotFound)
	suite.Assert().ErrorContains(err, "category \"missing\"")
}

func (suite *CategoryServiceSuite) TestDelete_StillReferenced() {
	ctx := context.Background()
	suite.mockDB.EXPECT().DeleteCategory(ctx, "strategy", false).Return(store.ErrForeignKey)

	err := suite.service.Delete(ctx, "strategy", false)
	suite.Assert().ErrorIs(err, ErrStillReferenced)
	suite.Assert().NotErrorIs(err, store.ErrForeignKey)
}

func TestCategoryServiceSuite(t *testing.T) {
	suite.Run(t, new(CategoryServiceSuite))
}

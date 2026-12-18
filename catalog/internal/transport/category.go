package transport

import (
	"context"
	"errors"
	"net/http"

	"github.com/unrolled/render"

	"github.com/FranciscoBarao/catalog/internal/category"
	"github.com/FranciscoBarao/catalog/internal/listopt"
	"github.com/FranciscoBarao/catalog/internal/logging"
	"github.com/FranciscoBarao/catalog/internal/media"
)

//go:generate mockgen -package transport -destination category_mock.go . CategoryService

// CategoryService defines the interface for category business logic.
type CategoryService interface {
	Create(ctx context.Context, req *category.CreateCategoryRequest) (category.Category, error)
	GetAll(ctx context.Context, query listopt.Query) ([]category.Category, int, error)
	Get(ctx context.Context, slug string) (category.Category, error)
	Delete(ctx context.Context, slug string, hard bool) error
	PresignImage(ctx context.Context, slug string, typ media.Type, contentType string) (media.Upload, error)
	CompleteImage(ctx context.Context, slug string, typ media.Type, contentType string) (media.Slot, error)
	DeleteImage(ctx context.Context, slug string, typ media.Type) error
}

// CategoryController handles HTTP requests for category operations.
type CategoryController struct {
	service CategoryService
}

// NewCategoryController initializes the category controller.
func NewCategoryController(categorySvc CategoryService) *CategoryController {
	return &CategoryController{service: categorySvc}
}

// Create Category godoc
// @Summary 	Creates a Category
// @Tags 		categories
// @Produce 	json
// @Param 		data body category.CreateCategoryRequest true "The Category"
// @Param 		Authorization header string true "Insert your access token" default(Bearer <Add access token here>)
// @Success 	200 {object} category.Category
// @Router 		/category [post]
func (controller *CategoryController) Create(w http.ResponseWriter, r *http.Request) {
	var req category.CreateCategoryRequest
	if err := decodeJSONBody(w, r, &req); err != nil {
		switch {
		case errors.Is(err, errBadRequest):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, errRequestTooLarge):
			http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
		default:
			logging.FromCtx(r.Context()).Error().Err(err).Msg("decode create category")
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if err := validateRequest(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	c, err := controller.service.Create(r.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, category.ErrValidation):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, category.ErrAlreadyExists):
			http.Error(w, err.Error(), http.StatusConflict)
		default:
			logging.FromCtx(r.Context()).Error().Err(err).Msg("create category")
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if err := render.New().JSON(w, http.StatusOK, c); err != nil {
		logging.FromCtx(r.Context()).Error().Err(err).Str("slug", c.Slug).Msg("encode category")
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// GetAll Categories godoc
// @Summary 	Lists Categories with pagination, sorting, and filtering
// @Tags 		categories
// @Produce 	json
// @Param 		page query int false "Page number (default 1)"
// @Param 		pageSize query int false "Items per page (default 10, max 100)"
// @Param 		sort query string false "Sort as field.order, e.g. name.asc"
// @Param 		filter query []string false "Filter as field.op.value, e.g. name.like.eco; repeatable, AND-combined"
// @Success 	200 {object} CategoryPage
// @Router 		/category [get]
func (controller *CategoryController) GetAll(w http.ResponseWriter, r *http.Request) {
	q, err := newQueryRequestFromURL(r.URL.Query())
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	controller.list(w, r, q)
}

// Query lists Categories with filtering, sorting, and pagination.
//
// It handles HTTP QUERY /api/category with a JSON body (pagination, sort,
// filters), for filters too complex to express as GET query parameters. Not
// represented in Swagger because OpenAPI 2.0 has no QUERY method; see GetAll for
// the same envelope.
func (controller *CategoryController) Query(w http.ResponseWriter, r *http.Request) {
	var q QueryRequest
	if err := decodeJSONBody(w, r, &q); err != nil {
		switch {
		case errors.Is(err, errBadRequest):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, errRequestTooLarge):
			http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
		default:
			logging.FromCtx(r.Context()).Error().Err(err).Msg("decode category query")
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	controller.list(w, r, q)
}

// list resolves a validated list request and writes the paginated envelope,
// shared by the GET and QUERY entry points.
func (controller *CategoryController) list(w http.ResponseWriter, r *http.Request, q QueryRequest) {
	query, err := q.toQuery(category.QueryAllowlist)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	categories, total, err := controller.service.GetAll(r.Context(), query)
	if err != nil {
		logging.FromCtx(r.Context()).Error().Err(err).Msg("list categories")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := render.New().JSON(w, http.StatusOK, newPaginatedResponse(categories, total, query.Pagination)); err != nil {
		logging.FromCtx(r.Context()).Error().Err(err).Msg("encode categories")
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Get Category godoc
// @Summary 	Fetches a Category by slug
// @Tags 		categories
// @Produce 	json
// @Param 		slug path string true "Category slug"
// @Success 	200 {object} category.Category
// @Router 		/category/{slug} [get]
func (controller *CategoryController) Get(w http.ResponseWriter, r *http.Request) {
	slugStr := getFieldFromURL(r, "slug")
	c, err := controller.service.Get(r.Context(), slugStr)
	if err != nil {
		switch {
		case errors.Is(err, category.ErrNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		default:
			logging.FromCtx(r.Context()).Error().Err(err).Str("slug", slugStr).Msg("get category")
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if err := render.New().JSON(w, http.StatusOK, c); err != nil {
		logging.FromCtx(r.Context()).Error().Err(err).Str("slug", c.Slug).Msg("encode category")
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Delete Category godoc
// @Summary 	Deletes a Category
// @Tags 		categories
// @Produce 	json
// @Param 		slug path string true "Category slug"
// @Param 		hard query bool false "Hard delete"
// @Param 		Authorization header string true "Insert your access token" default(Bearer <Add access token here>)
// @Success 	204
// @Router 		/category/{slug} [delete]
func (controller *CategoryController) Delete(w http.ResponseWriter, r *http.Request) {
	slugStr := getFieldFromURL(r, "slug")
	hard := r.URL.Query().Get("hard") == "true"

	if err := controller.service.Delete(r.Context(), slugStr, hard); err != nil {
		switch {
		case errors.Is(err, category.ErrNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		case errors.Is(err, category.ErrStillReferenced):
			http.Error(w, err.Error(), http.StatusConflict)
		default:
			logging.FromCtx(r.Context()).Error().Err(err).Str("slug", slugStr).Bool("hard", hard).Msg("delete category")
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// PresignImage godoc
// @Summary 	Issues a presigned PUT URL for a category image slot
// @Tags 		categories
// @Accept 		json
// @Produce 	json
// @Param 		slug path string true "Category slug"
// @Param 		imageType path string true "thumbnail or cover"
// @Param 		data body media.UploadRequest true "Content type"
// @Param 		Authorization header string true "Insert your access token" default(Bearer <Add access token here>)
// @Success 	200 {object} media.Upload
// @Router 		/category/{slug}/images/{imageType}/uploads [post]
func (controller *CategoryController) PresignImage(w http.ResponseWriter, r *http.Request) {
	typ := media.Type(getFieldFromURL(r, "imageType"))
	if !typ.Valid() {
		http.Error(w, "image type is not thumbnail or cover", http.StatusBadRequest)
		return
	}
	var req media.UploadRequest
	if err := decodeJSONBody(w, r, &req); err != nil {
		switch {
		case errors.Is(err, errBadRequest):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, errRequestTooLarge):
			http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
		default:
			logging.FromCtx(r.Context()).Error().Err(err).Msg("decode category image upload")
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if err := validateRequest(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	slugStr := getFieldFromURL(r, "slug")
	upload, err := controller.service.PresignImage(r.Context(), slugStr, typ, req.ContentType)
	if err != nil {
		switch {
		case errors.Is(err, category.ErrNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		case errors.Is(err, category.ErrValidation):
			http.Error(w, err.Error(), http.StatusBadRequest)
		default:
			logging.FromCtx(r.Context()).Error().Err(err).Str("slug", slugStr).Msg("presign category image")
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if err := render.New().JSON(w, http.StatusOK, upload); err != nil {
		logging.FromCtx(r.Context()).Error().Err(err).Str("slug", slugStr).Msg("encode category image upload")
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// CompleteImage godoc
// @Summary 	Completes a category image upload
// @Tags 		categories
// @Accept 		json
// @Produce 	json
// @Param 		slug path string true "Category slug"
// @Param 		imageType path string true "thumbnail or cover"
// @Param 		data body media.UploadRequest true "Content type"
// @Param 		Authorization header string true "Insert your access token" default(Bearer <Add access token here>)
// @Success 	200 {object} media.Slot
// @Router 		/category/{slug}/images/{imageType} [post]
func (controller *CategoryController) CompleteImage(w http.ResponseWriter, r *http.Request) {
	typ := media.Type(getFieldFromURL(r, "imageType"))
	if !typ.Valid() {
		http.Error(w, "image type is not thumbnail or cover", http.StatusBadRequest)
		return
	}
	var req media.UploadRequest
	if err := decodeJSONBody(w, r, &req); err != nil {
		switch {
		case errors.Is(err, errBadRequest):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, errRequestTooLarge):
			http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
		default:
			logging.FromCtx(r.Context()).Error().Err(err).Msg("decode category image complete")
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if err := validateRequest(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	slugStr := getFieldFromURL(r, "slug")
	slot, err := controller.service.CompleteImage(r.Context(), slugStr, typ, req.ContentType)
	if err != nil {
		switch {
		case errors.Is(err, category.ErrNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		case errors.Is(err, category.ErrValidation):
			http.Error(w, err.Error(), http.StatusBadRequest)
		default:
			logging.FromCtx(r.Context()).Error().Err(err).Str("slug", slugStr).Msg("complete category image")
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if err := render.New().JSON(w, http.StatusOK, slot); err != nil {
		logging.FromCtx(r.Context()).Error().Err(err).Str("slug", slugStr).Msg("encode category image slot")
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// DeleteImage godoc
// @Summary 	Deletes a category image slot
// @Tags 		categories
// @Param 		slug path string true "Category slug"
// @Param 		imageType path string true "thumbnail or cover"
// @Param 		Authorization header string true "Insert your access token" default(Bearer <Add access token here>)
// @Success 	204
// @Router 		/category/{slug}/images/{imageType} [delete]
func (controller *CategoryController) DeleteImage(w http.ResponseWriter, r *http.Request) {
	typ := media.Type(getFieldFromURL(r, "imageType"))
	if !typ.Valid() {
		http.Error(w, "image type is not thumbnail or cover", http.StatusBadRequest)
		return
	}
	slugStr := getFieldFromURL(r, "slug")
	if err := controller.service.DeleteImage(r.Context(), slugStr, typ); err != nil {
		switch {
		case errors.Is(err, category.ErrNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		case errors.Is(err, category.ErrValidation):
			http.Error(w, err.Error(), http.StatusBadRequest)
		default:
			logging.FromCtx(r.Context()).Error().Err(err).Str("slug", slugStr).Msg("delete category image")
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

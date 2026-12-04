package transport

import (
	"context"
	"errors"
	"net/http"

	"github.com/unrolled/render"

	"github.com/FranciscoBarao/catalog/internal/contributor"
	"github.com/FranciscoBarao/catalog/internal/listopt"
	"github.com/FranciscoBarao/catalog/internal/logging"
)

//go:generate mockgen -package transport -destination contributor_mock.go . ContributorService

// ContributorService defines contributor business logic.
type ContributorService interface {
	Create(ctx context.Context, req *contributor.CreateContributorRequest) (contributor.Contributor, error)
	Update(ctx context.Context, req *contributor.UpdateContributorRequest, slug string) (contributor.Contributor, error)
	GetAll(ctx context.Context, query listopt.Query) ([]contributor.Contributor, int, error)
	Get(ctx context.Context, slug string) (contributor.Contributor, error)
	Delete(ctx context.Context, slug string, hard bool) error
}

// ContributorController handles HTTP requests for contributors.
type ContributorController struct {
	service ContributorService
}

// NewContributorController creates a contributor controller.
func NewContributorController(svc ContributorService) *ContributorController {
	return &ContributorController{service: svc}
}

// Create Contributor godoc
// @Summary 	Creates a contributor
// @Tags 		contributors
// @Produce 	json
// @Param 		data body contributor.CreateContributorRequest true "Contributor"
// @Param 		Authorization header string true "Insert your access token" default(Bearer <Add access token here>)
// @Success 	200 {object} contributor.Contributor
// @Router 		/contributors [post]
func (c *ContributorController) Create(w http.ResponseWriter, r *http.Request) {
	var req contributor.CreateContributorRequest
	if err := decodeJSONBody(w, r, &req); err != nil {
		switch {
		case errors.Is(err, errBadRequest):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, errRequestTooLarge):
			http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
		default:
			logging.FromCtx(r.Context()).Error().Err(err).Msg("decode create contributor")
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if err := validateRequest(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	contrib, err := c.service.Create(r.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, contributor.ErrValidation):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, contributor.ErrAlreadyExists):
			http.Error(w, err.Error(), http.StatusConflict)
		default:
			logging.FromCtx(r.Context()).Error().Err(err).Msg("create contributor")
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if err := render.New().JSON(w, http.StatusOK, contrib); err != nil {
		logging.FromCtx(r.Context()).Error().Err(err).Str("slug", contrib.Slug).Msg("encode contributor")
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// GetAll Contributors godoc
// @Summary 	Lists Contributors with pagination, sorting, and filtering
// @Tags 		contributors
// @Produce 	json
// @Param 		page query int false "Page number (default 1)"
// @Param 		pageSize query int false "Items per page (default 10, max 100)"
// @Param 		sort query string false "Sort as field.order, e.g. name.asc"
// @Param 		filter query []string false "Filter as field.op.value, e.g. name.like.knizia; repeatable, AND-combined"
// @Success 	200 {object} ContributorPage
// @Router 		/contributors [get]
func (c *ContributorController) GetAll(w http.ResponseWriter, r *http.Request) {
	q, err := newQueryRequestFromURL(r.URL.Query())
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	c.list(w, r, q)
}

// Query lists contributors with filtering, sorting, and pagination.
//
// It handles HTTP QUERY /api/contributors with a JSON body (pagination, sort,
// filters), for filters too complex to express as GET query parameters. Not
// represented in Swagger because OpenAPI 2.0 has no QUERY method; see GetAll for
// the same envelope.
func (c *ContributorController) Query(w http.ResponseWriter, r *http.Request) {
	var q QueryRequest
	if err := decodeJSONBody(w, r, &q); err != nil {
		switch {
		case errors.Is(err, errBadRequest):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, errRequestTooLarge):
			http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
		default:
			logging.FromCtx(r.Context()).Error().Err(err).Msg("decode contributor query")
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	c.list(w, r, q)
}

// list resolves a validated list request and writes the paginated envelope,
// shared by the GET and QUERY entry points.
func (c *ContributorController) list(w http.ResponseWriter, r *http.Request, q QueryRequest) {
	query, err := q.toQuery(contributor.QueryAllowlist)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	list, total, err := c.service.GetAll(r.Context(), query)
	if err != nil {
		logging.FromCtx(r.Context()).Error().Err(err).Msg("list contributors")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := render.New().JSON(w, http.StatusOK, newPaginatedResponse(list, total, query.Pagination)); err != nil {
		logging.FromCtx(r.Context()).Error().Err(err).Msg("encode contributors")
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Get Contributor godoc
// @Summary 	Fetches a contributor by slug
// @Tags 		contributors
// @Produce 	json
// @Param 		slug path string true "Contributor slug"
// @Success 	200 {object} contributor.Contributor
// @Router 		/contributors/{slug} [get]
func (c *ContributorController) Get(w http.ResponseWriter, r *http.Request) {
	slugStr := getFieldFromURL(r, "slug")
	contrib, err := c.service.Get(r.Context(), slugStr)
	if err != nil {
		switch {
		case errors.Is(err, contributor.ErrNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		default:
			logging.FromCtx(r.Context()).Error().Err(err).Str("slug", slugStr).Msg("get contributor")
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if err := render.New().JSON(w, http.StatusOK, contrib); err != nil {
		logging.FromCtx(r.Context()).Error().Err(err).Str("slug", contrib.Slug).Msg("encode contributor")
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Update Contributor godoc
// @Summary 	Updates a contributor
// @Tags 		contributors
// @Produce 	json
// @Param 		slug path string true "Contributor slug"
// @Param 		data body contributor.UpdateContributorRequest true "Contributor fields"
// @Param 		Authorization header string true "Insert your access token" default(Bearer <Add access token here>)
// @Success 	200 {object} contributor.Contributor
// @Router 		/contributors/{slug} [patch]
func (c *ContributorController) Update(w http.ResponseWriter, r *http.Request) {
	slugStr := getFieldFromURL(r, "slug")
	var req contributor.UpdateContributorRequest
	if err := decodeJSONBody(w, r, &req); err != nil {
		switch {
		case errors.Is(err, errBadRequest):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, errRequestTooLarge):
			http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
		default:
			logging.FromCtx(r.Context()).Error().Err(err).Msg("decode update contributor")
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if err := validateRequest(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	contrib, err := c.service.Update(r.Context(), &req, slugStr)
	if err != nil {
		switch {
		case errors.Is(err, contributor.ErrValidation):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, contributor.ErrNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		default:
			logging.FromCtx(r.Context()).Error().Err(err).Str("slug", slugStr).Msg("update contributor")
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if err := render.New().JSON(w, http.StatusOK, contrib); err != nil {
		logging.FromCtx(r.Context()).Error().Err(err).Str("slug", contrib.Slug).Msg("encode contributor")
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Delete Contributor godoc
// @Summary 	Deletes a contributor
// @Tags 		contributors
// @Produce 	json
// @Param 		slug path string true "Contributor slug"
// @Param 		hard query bool false "Hard delete"
// @Param 		Authorization header string true "Insert your access token" default(Bearer <Add access token here>)
// @Success 	204
// @Router 		/contributors/{slug} [delete]
func (c *ContributorController) Delete(w http.ResponseWriter, r *http.Request) {
	slugStr := getFieldFromURL(r, "slug")
	hard := r.URL.Query().Get("hard") == "true"

	if err := c.service.Delete(r.Context(), slugStr, hard); err != nil {
		switch {
		case errors.Is(err, contributor.ErrNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		case errors.Is(err, contributor.ErrStillReferenced):
			http.Error(w, err.Error(), http.StatusConflict)
		default:
			logging.FromCtx(r.Context()).Error().Err(err).Str("slug", slugStr).Bool("hard", hard).Msg("delete contributor")
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

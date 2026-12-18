package route

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/oauth"

	"github.com/FranciscoBarao/catalog/internal/transport"
)

// AddCategoryRouter registers category routes on the given router.
func AddCategoryRouter(router chi.Router, oauthKey string, categoryController *transport.CategoryController) {
	router.Route("/api/category", func(r chi.Router) {
		r.Get("/", categoryController.GetAll)
		r.Query("/", categoryController.Query)
		r.Get("/{slug}", categoryController.Get)

		r.Group(func(r chi.Router) {
			r.Use(oauth.Authorize(oauthKey, nil))
			r.Post("/", categoryController.Create)
			r.Delete("/{slug}", categoryController.Delete)
			r.Post("/{slug}/images/{imageType}/uploads", categoryController.PresignImage)
			r.Post("/{slug}/images/{imageType}", categoryController.CompleteImage)
			r.Delete("/{slug}/images/{imageType}", categoryController.DeleteImage)
		})
	})
}

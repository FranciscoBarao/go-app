package route

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/oauth"

	"github.com/FranciscoBarao/catalog/internal/transport"
)

// AddContributorRouter registers contributor routes.
func AddContributorRouter(router chi.Router, oauthKey string, controller *transport.ContributorController) {
	router.Route("/api/contributors", func(r chi.Router) {
		r.Get("/", controller.GetAll)
		r.Query("/", controller.Query)
		r.Get("/{slug}", controller.Get)

		r.Group(func(r chi.Router) {
			r.Use(oauth.Authorize(oauthKey, nil))
			r.Post("/", controller.Create)
			r.Patch("/{slug}", controller.Update)
			r.Delete("/{slug}", controller.Delete)
			r.Post("/{slug}/images/{imageType}/uploads", controller.PresignImage)
			r.Post("/{slug}/images/{imageType}", controller.CompleteImage)
			r.Delete("/{slug}/images/{imageType}", controller.DeleteImage)
		})
	})
}

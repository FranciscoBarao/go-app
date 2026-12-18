package route

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/oauth"

	"github.com/FranciscoBarao/catalog/internal/transport"
)

// AddMechanismRouter registers mechanism routes on the given router.
func AddMechanismRouter(router chi.Router, oauthKey string, mechanismController *transport.MechanismController) {
	router.Route("/api/mechanism", func(r chi.Router) {
		r.Get("/", mechanismController.GetAll)
		r.Query("/", mechanismController.Query)
		r.Get("/{slug}", mechanismController.Get)

		r.Group(func(r chi.Router) {
			r.Use(oauth.Authorize(oauthKey, nil))
			r.Post("/", mechanismController.Create)
			r.Delete("/{slug}", mechanismController.Delete)
			r.Post("/{slug}/images/{imageType}/uploads", mechanismController.PresignImage)
			r.Post("/{slug}/images/{imageType}", mechanismController.CompleteImage)
			r.Delete("/{slug}/images/{imageType}", mechanismController.DeleteImage)
		})
	})
}

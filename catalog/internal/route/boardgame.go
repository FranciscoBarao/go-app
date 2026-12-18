package route

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/oauth"

	"github.com/FranciscoBarao/catalog/internal/transport"
)

// AddBoardGameRouter registers boardgame routes on the given router.
func AddBoardGameRouter(router chi.Router, oauthKey string, boardGameControler *transport.BoardgameController) {
	router.Group(func(r chi.Router) {
		r.Use(oauth.Authorize(oauthKey, nil))
		r.Post("/api/boardgame", boardGameControler.Create)
		r.Post("/api/boardgame/{slug}/expansion", boardGameControler.Create)
		r.Patch("/api/boardgame/{slug}", boardGameControler.Update)
		r.Delete("/api/boardgame/{slug}", boardGameControler.Delete)
		r.Post("/api/boardgame/{slug}/rate", boardGameControler.Rate)
		r.Post("/api/boardgame/{slug}/images/{imageType}/uploads", boardGameControler.PresignImage)
		r.Post("/api/boardgame/{slug}/images/{imageType}", boardGameControler.CompleteImage)
		r.Delete("/api/boardgame/{slug}/images/{imageType}", boardGameControler.DeleteImage)
	})

	router.Group(func(r chi.Router) {
		r.Get("/api/boardgame", boardGameControler.GetAll)
		r.Query("/api/boardgame", boardGameControler.Query)
		r.Get("/api/boardgame/by-id/{id}", boardGameControler.GetByID)
		r.Get("/api/boardgame/{slug}", boardGameControler.Get)
	})
}

package handler

import (
	"net/http"

	"mangastream/internal/domain"
	"mangastream/internal/render"
	"mangastream/internal/store"
)

type HomeHandler struct {
	manga    store.MangaStore
	renderer *render.Renderer
}

func NewHomeHandler(manga store.MangaStore, renderer *render.Renderer) *HomeHandler {
	return &HomeHandler{manga: manga, renderer: renderer}
}

func (h *HomeHandler) Browse(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	catalog, err := h.manga.List(r.Context(), domain.MangaFilter{})
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	featured := catalog
	if len(featured) > 3 {
		featured = featured[:3]
	}

	h.renderer.Render(w, r, "home.html", map[string]any{
		"Catalog":  catalog,
		"Featured": featured,
	})
}

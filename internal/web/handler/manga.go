package handler

import (
	"errors"
	"net/http"

	"mangastream/internal/domain"
	"mangastream/internal/render"
	"mangastream/internal/store"
)

type MangaHandler struct {
	manga    store.MangaStore
	renderer *render.Renderer
}

func NewMangaHandler(manga store.MangaStore, renderer *render.Renderer) *MangaHandler {
	return &MangaHandler{manga: manga, renderer: renderer}
}

func (h *MangaHandler) Detail(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	manga, err := h.manga.GetBySlug(r.Context(), slug)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	h.renderer.Render(w, r, "manga.html", map[string]any{
		"Manga": manga,
	})
}

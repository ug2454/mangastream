package handler

import (
	"errors"
	"net/http"

	"mangastream/internal/domain"
	"mangastream/internal/render"
	"mangastream/internal/store"
)

type ReaderHandler struct {
	manga    store.MangaStore
	renderer *render.Renderer
}

func NewReaderHandler(manga store.MangaStore, renderer *render.Renderer) *ReaderHandler {
	return &ReaderHandler{manga: manga, renderer: renderer}
}

func (h *ReaderHandler) Read(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	chapterID := r.PathValue("chapterID")

	manga, chapter, err := h.manga.GetChapter(r.Context(), slug, chapterID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	translationID := r.URL.Query().Get("t")
	translation := findTranslation(chapter, translationID)
	if translation == nil {
		http.NotFound(w, r)
		return
	}

	prevChapter, nextChapter := adjacentChapters(manga, chapterID)

	h.renderer.Render(w, r, "reader.html", map[string]any{
		"Manga":       manga,
		"Chapter":     chapter,
		"Translation": translation,
		"PrevChapter": prevChapter,
		"NextChapter": nextChapter,
	})
}

func findTranslation(chapter *domain.Chapter, id string) *domain.Translation {
	for i := range chapter.Translations {
		if chapter.Translations[i].ID == id {
			return &chapter.Translations[i]
		}
	}
	if len(chapter.Translations) > 0 {
		return &chapter.Translations[0]
	}
	return nil
}

func adjacentChapters(manga *domain.Manga, currentID string) (prev, next *domain.Chapter) {
	for i, ch := range manga.Chapters {
		if ch.ID == currentID {
			if i > 0 {
				prev = &manga.Chapters[i-1]
			}
			if i < len(manga.Chapters)-1 {
				next = &manga.Chapters[i+1]
			}
			return
		}
	}
	return
}

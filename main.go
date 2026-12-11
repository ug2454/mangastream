package main

import (
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strings"

	"mangastream/data"
)

// Each page gets its own template set to avoid define-name collisions.
var tmplHome, tmplManga, tmplReader *template.Template

func main() {
	var err error
	base := filepath.Join("templates", "base.html")

	tmplHome, err = template.ParseFiles(base, filepath.Join("templates", "home.html"))
	if err != nil {
		log.Fatalf("failed to parse home template: %v", err)
	}
	tmplManga, err = template.ParseFiles(base, filepath.Join("templates", "manga.html"))
	if err != nil {
		log.Fatalf("failed to parse manga template: %v", err)
	}
	tmplReader, err = template.ParseFiles(base, filepath.Join("templates", "reader.html"))
	if err != nil {
		log.Fatalf("failed to parse reader template: %v", err)
	}

	mux := http.NewServeMux()

	// Static files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Routes
	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/manga/", mangaRouter)

	log.Println("MangaStream running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	render(w, tmplHome, map[string]any{
		"Catalog":  data.Catalog,
		"Featured": data.Catalog[:min(3, len(data.Catalog))],
	})
}

// /manga/{id}  or  /manga/{id}/{chapterID}?t={translationID}
func mangaRouter(w http.ResponseWriter, r *http.Request) {
	// strip leading /manga/
	path := strings.TrimPrefix(r.URL.Path, "/manga/")
	path = strings.Trim(path, "/")
	parts := strings.SplitN(path, "/", 2)

	mangaID := parts[0]
	manga := data.GetManga(mangaID)
	if manga == nil {
		http.NotFound(w, r)
		return
	}

	if len(parts) == 1 {
		// Manga detail page
		render(w, tmplManga, map[string]any{
			"Manga": manga,
		})
		return
	}

	// Reader page
	chapterID := parts[1]
	chapter := data.GetChapter(manga, chapterID)
	if chapter == nil {
		http.NotFound(w, r)
		return
	}

	translationID := r.URL.Query().Get("t")
	translation := data.GetTranslation(chapter, translationID)

	// Find prev/next chapters
	var prevChapter, nextChapter *data.Chapter
	for i, ch := range manga.Chapters {
		if ch.ID == chapterID {
			if i > 0 {
				prevChapter = &manga.Chapters[i-1]
			}
			if i < len(manga.Chapters)-1 {
				nextChapter = &manga.Chapters[i+1]
			}
			break
		}
	}

	render(w, tmplReader, map[string]any{
		"Manga":       manga,
		"Chapter":     chapter,
		"Translation": translation,
		"PrevChapter": prevChapter,
		"NextChapter": nextChapter,
	})
}

func render(w http.ResponseWriter, t *template.Template, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, "base.html", data); err != nil {
		log.Printf("template error: %v", err)
		http.Error(w, "Internal Server Error", 500)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

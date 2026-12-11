package web

import (
	"io/fs"
	"net/http"

	"mangastream/internal/auth"
	"mangastream/internal/render"
	"mangastream/internal/store"
	"mangastream/internal/web/handler"
	"mangastream/internal/web/middleware"
)

// NewRouter builds and returns the application's HTTP handler.
func NewRouter(
	renderer *render.Renderer,
	mangaStore store.MangaStore,
	userStore store.UserStore,
	sessions *auth.SessionService,
) http.Handler {
	mux := http.NewServeMux()

	// ── Static assets (embedded into binary) ─────────────────────────────────
	staticFS, _ := fs.Sub(FS, "static")
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	// ── Handlers ─────────────────────────────────────────────────────────────
	home := handler.NewHomeHandler(mangaStore, renderer)
	manga := handler.NewMangaHandler(mangaStore, renderer)
	reader := handler.NewReaderHandler(mangaStore, renderer)

	// ── Routes ───────────────────────────────────────────────────────────────
	mux.HandleFunc("GET /", home.Browse)
	mux.HandleFunc("GET /manga/{slug}", manga.Detail)
	mux.HandleFunc("GET /manga/{slug}/{chapterID}", reader.Read)

	// ── Middleware stack (outermost → innermost) ──────────────────────────────
	return middleware.Chain(mux,
		middleware.Recover,
		middleware.RequestID,
		middleware.Logger,
		middleware.SecureHeaders,
		middleware.RateLimit(auth.APILimiter),
		middleware.LoadSession(sessions, userStore),
		middleware.CSRFProtect,
	)
}

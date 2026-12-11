// Package render provides template rendering for the web layer.
package render

import (
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"

	"mangastream/internal/webctx"
)

// Renderer holds pre-parsed template sets.
// Each page is paired with base.html to avoid define-name collisions.
type Renderer struct {
	pages map[string]*template.Template
}

// New parses all page templates from the given FS.
// pages maps a short name ("home.html") to its FS path ("templates/home.html").
func New(fsys fs.FS, pages map[string]string) (*Renderer, error) {
	r := &Renderer{pages: make(map[string]*template.Template)}
	for name, path := range pages {
		t, err := template.New("").Funcs(funcs()).ParseFS(fsys, "templates/base.html", path)
		if err != nil {
			return nil, err
		}
		r.pages[name] = t
	}
	return r, nil
}

// Render executes the named page template, injecting shared context data.
func (r *Renderer) Render(w http.ResponseWriter, req *http.Request, page string, data map[string]any) {
	t, ok := r.pages[page]
	if !ok {
		slog.Error("template not found", "page", page)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	if data == nil {
		data = make(map[string]any)
	}
	data["CurrentUser"] = webctx.UserFromContext(req.Context())
	data["CSRFToken"] = webctx.CSRFTokenFromContext(req.Context())
	data["RequestID"] = webctx.RequestIDFromContext(req.Context())

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, "base.html", data); err != nil {
		slog.Error("render template", "page", page, "err", err)
	}
}

func funcs() template.FuncMap {
	return template.FuncMap{
		"printf": webctx.FmtSprintf,
		"add":    func(a, b int) int { return a + b },
		"sub":    func(a, b int) int { return a - b },
		"gt":     func(a, b int) bool { return a > b },
	}
}

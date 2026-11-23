package ui

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"runtime/debug"
)

// StaticPrefix is where StaticHandler serves the global static files.
const StaticPrefix = "/static/"

// StaticHandler serves the global static files (app.css, htmx, ...).
// The caller mounts it, so ui stays independent of the router:
//
//	mux.Handle("GET "+ui.StaticPrefix, ui.StaticHandler())
func StaticHandler() http.Handler {
	static, err := fs.Sub(files, "static")
	if err != nil {
		panic(err) // only fails if the embed directive is wrong
	}
	return http.StripPrefix(StaticPrefix, http.FileServerFS(static))
}

// errorPage defines the "content" of the error page. It is kept out of base:
// otherwise every feature page would inherit a "content" and the check in
// NewFeature ("page does not define content") could never fail.
const errorPage = "templates/pages/error.html"

// App holds the global templates. Features are built from it (see NewFeature).
// It knows nothing about routing.
type App struct {
	base     *template.Template // global templates, cloned for every page
	errorSet *template.Template // base + error.html, renders the error page into the layout
}

// NewApp parses the global templates.
func NewApp() (*App, error) {
	// "asset" must exist at parse time; each feature replaces it with its own version.
	base := template.New("ui").
		Funcs(funcMap).
		Funcs(template.FuncMap{"asset": assetFunc("")})
	base, err := parseFiles(base, files, findHTML(files, "templates", func(p string) bool { return p != errorPage }))
	if err != nil {
		return nil, fmt.Errorf("ui: global templates: %w", err)
	}

	// error page = global templates + error.html, built like any feature page
	errorSet, err := base.Clone()
	if err != nil {
		return nil, err
	}
	if errorSet, err = errorSet.ParseFS(files, errorPage); err != nil {
		return nil, fmt.Errorf("ui: error page: %w", err)
	}
	if errorSet.Lookup("content") == nil {
		return nil, fmt.Errorf("ui: %s does not define \"content\"", errorPage)
	}
	if base.Lookup(errorFragment) == nil {
		return nil, fmt.Errorf("ui: global templates do not define %q", errorFragment)
	}
	return &App{base: base, errorSet: errorSet}, nil
}

// RenderError renders the global error page with the given status code,
// using the status text as message. Used by Recover and NotFound.
//
// Unlike the handler functions (Page.RenderErrorPage, Partials.RenderError)
// it decides by itself: after a panic nobody knows whether the handler meant
// to answer with a page or a fragment, so the request headers decide.
func (a *App) RenderError(w http.ResponseWriter, r *http.Request, status int) {
	p := PageError{StatusCode: status, Error: http.StatusText(status)}
	if isFragmentRequest(r) {
		writeError(w, r, a.errorSet, errorFragment, p)
		return
	}
	a.renderError(w, r, p)
}

// isFragmentRequest reports whether htmx expects a piece of HTML. Exception:
// when restoring history (back button, no cached snapshot) htmx needs the full page.
func isFragmentRequest(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true" &&
		r.Header.Get("HX-History-Restore-Request") != "true"
}

// NotFound answers every request with the 404 error page. Mount it as the
// catch-all route; the mux only uses it when no other pattern matches:
//
//	mux.Handle("/", app.NotFound())
//
// A home page must then be registered as "GET /{$}" (exactly "/"), not as
// "GET /", or it would catch all unknown paths itself.
func (a *App) NotFound() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.RenderError(w, r, http.StatusNotFound)
	})
}

// renderError renders the full error page (layout + error.html).
func (a *App) renderError(w http.ResponseWriter, r *http.Request, p PageError) {
	writeError(w, r, a.errorSet, "layout", p)
}

// errorFragment is the global template for errors in answers to htmx requests.
const errorFragment = "error-fragment"

// writeError renders the template entry ("layout" or errorFragment) with p
// and writes p.StatusCode (default 500). It always answers: if the template
// fails, it logs and falls back to plain text. Shared by the full error page
// and Partials.RenderError.
func writeError(w http.ResponseWriter, r *http.Request, tmpl *template.Template, entry string, p PageError) {
	if p.StatusCode == 0 {
		p.StatusCode = http.StatusInternalServerError
	}
	if p.Title == "" {
		p.Title = http.StatusText(p.StatusCode)
	}
	if p.Error == "" {
		p.Error = http.StatusText(p.StatusCode)
	}
	if p.Header == nil {
		p.Header = &defaultHeader
	}

	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, entry, p); err != nil {
		slog.ErrorContext(r.Context(), "ui: render error", "template", entry, "err", err)
		http.Error(w, http.StatusText(p.StatusCode), p.StatusCode) // last resort: plain text
		return
	}
	if entry == errorFragment {
		// Swap the error INTO the target instead of over it: with hx-swap="outerHTML"
		// the target (e.g. #rider-details) would otherwise be replaced by the error
		// box, lose its id, and the next request could no longer find it.
		w.Header().Set("HX-Reswap", "innerHTML")
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(p.StatusCode)
	buf.WriteTo(w)
}

// findHTML returns every .html file below root (any depth) for which keep
// returns true (nil keeps all).
func findHTML(fsys fs.FS, root string, keep func(p string) bool) []string {
	var paths []string
	fs.WalkDir(fsys, root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && path.Ext(p) == ".html" && (keep == nil || keep(p)) {
			paths = append(paths, p)
		}
		return nil
	})
	return paths
}

// parseFiles adds the given files to t; no files is not an error.
func parseFiles(t *template.Template, fsys fs.FS, paths []string) (*template.Template, error) {
	if len(paths) == 0 {
		return t, nil
	}
	return t.ParseFS(fsys, paths...)
}

func assetFunc(prefix string) func(string) string {
	return func(file string) string { return path.Join(prefix, file) }
}

func (a *App) Recover(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tw := &trackingWriter{ResponseWriter: w}
		defer func() {
			rec := recover()
			if rec == nil {
				return
			}
			if rec == http.ErrAbortHandler {
				panic(rec)

			}
			slog.ErrorContext(r.Context(), "panic recovered",
				"panic", rec, "path", r.URL.Path, "stack", string(debug.Stack()))
			if tw.wrote {
				return
			}
			a.RenderError(w, r, http.StatusInternalServerError)
		}()
		next.ServeHTTP(tw, r)

	})

}

// trackingWriter merkt sich, ob schon etwas geschrieben wurde.
type trackingWriter struct {
	http.ResponseWriter
	wrote bool
}

func (t *trackingWriter) WriteHeader(code int) { t.wrote = true; t.ResponseWriter.WriteHeader(code) }
func (t *trackingWriter) Write(b []byte) (int, error) {
	t.wrote = true
	return t.ResponseWriter.Write(b)
}

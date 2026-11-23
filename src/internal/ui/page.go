package ui

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"
)

// Page is one full page of a feature, with its own template set.
type Page struct {
	name         string // "<feature>/<page>", for error messages
	defaultTitle string
	tmpl         *template.Template
	app          *App // for RenderErrorPage
}

// Render renders p into the global layout.
//
// Rendering is buffered: on error nothing has been written, and the caller
// decides how to answer (with restify: just return the error).
func (pg *Page) Render(w http.ResponseWriter, r *http.Request, p PageData) error {
	if p.Title == "" {
		p.Title = pg.defaultTitle
	}

	if p.Header == nil {
		p.Header = &defaultHeader
	}

	var buf bytes.Buffer
	if err := pg.tmpl.ExecuteTemplate(&buf, "layout", p); err != nil {
		return fmt.Errorf("ui: render %s: %w", pg.name, err)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, err := buf.WriteTo(w)
	return err
}

// RenderErrorPage renders the global error page (layout + error.html) with
// p.StatusCode (default 500). It always answers, so there is nothing to
// handle for the caller; just return afterwards.
func (pg *Page) RenderErrorPage(w http.ResponseWriter, r *http.Request, p PageError) {
	pg.app.renderError(w, r, p)
}

// Partials renders single {{define}} blocks of a feature by name, without
// the layout - e.g. as the answer to an htmx request.
//
// The same block can be used inside a page via {{template "name" .}}, so the
// HTML exists only once and page and fragment cannot drift apart.
type Partials struct {
	feature string // for error messages
	tmpl    *template.Template
}

// Render renders the {{define name}} block. The name is resolved at request
// time: a typo only shows up when the route is called. Use Check at startup
// to catch that early.
func (ps *Partials) Render(name string, w http.ResponseWriter, r *http.Request, data any) error {

	if ps.tmpl.Lookup(name) == nil {
		return fmt.Errorf("ui: feature %q has no partial %q", ps.feature, name)
	}
	var buf bytes.Buffer
	if err := ps.tmpl.ExecuteTemplate(&buf, name, data); err != nil {
		return fmt.Errorf("ui: render %s/%s: %w", ps.feature, name, err)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, err := buf.WriteTo(w)
	return err
}

// RenderError answers an htmx request with the small error box
// (templates/partials/error-fragment.html) instead of a full page, with
// p.StatusCode (default 500). Use it in handlers that only return fragments;
// for full pages use Page.RenderErrorPage.
//
// The error is swapped into the request's target (HX-Reswap: innerHTML).
// htmx only swaps 4xx/5xx answers because app.js allows it
// (htmx.config.responseHandling). It always answers, so just return afterwards.
func (ps *Partials) RenderError(w http.ResponseWriter, r *http.Request, p PageError) {
	writeError(w, r, ps.tmpl, errorFragment, p)
}

// Check reports an error if any of the names has no {{define}} block.
// Optional: call it in the router with all names the handlers use.
func (ps *Partials) Check(names ...string) error {
	for _, name := range names {
		if ps.tmpl.Lookup(name) == nil {
			return fmt.Errorf("ui: feature %q has no partial %q", ps.feature, name)
		}
	}
	return nil
}

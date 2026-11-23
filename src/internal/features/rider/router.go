package rider

import (
	"bikes/internal/ui"
	"database/sql"
	"net/http"
)

func Register(mux *http.ServeMux, db *sql.DB, app *ui.App) error {

	view, err := app.NewFeature("rider", "Rider", files)
	if err != nil {
		return err
	}

	index, err := view.Page("index")
	if err != nil {
		return err
	}

	// optional, but catches a typo in a partial name at startup
	partials := view.Partials()
	if err := partials.Check(partialRiderDetails); err != nil {
		return err
	}

	h := newHandler(newService(newRepo(db)), partials, index)

	mux.Handle("GET "+view.StaticPrefix(), view.StaticHandler())
	mux.HandleFunc("GET /riders", h.OverviewPage)
	mux.HandleFunc("GET /riders/partials/{id}/details", h.RiderDetails)
	mux.HandleFunc("GET /riders/partials/{id}/bikes", h.RiderBikes)
	return nil

}

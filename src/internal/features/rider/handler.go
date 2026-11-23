package rider

import (
	"bikes/internal/ui"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

// partial names this feature renders on its own (checked at startup in router.go)
const (
	partialRiderDetails = "rider-details"
	partialBikes        = "rider-bikes"
)

type handler struct {
	srv *service
	// register pages
	overviewpage *ui.Page
	// all partials of the feature, rendered by name
	partials *ui.Partials
}

func newHandler(srv *service,
	partials *ui.Partials,
	overviewpage *ui.Page,
) *handler {

	return &handler{overviewpage: overviewpage, partials: partials, srv: srv}
}

func (h *handler) OverviewPage(w http.ResponseWriter, r *http.Request) {

	riders, err := h.srv.GetAllRiders(r.Context())
	if err != nil {
		h.overviewpage.RenderErrorPage(w, r, ui.PageError{StatusCode: 500, Error: err.Error()})
		return
	}

	h.overviewpage.Render(w, r, ui.PageData{Data: riders})
	return
}

func (h *handler) RiderDetails(w http.ResponseWriter, r *http.Request) {

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "rider id is not the correct type", http.StatusBadRequest)
		return
	}
	data, err := h.srv.GetRiderDetails(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "rider not found", http.StatusNotFound)
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "rider details", "id", id, "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	ui.Toast(w, ui.ToastSuccess, fmt.Sprintf("%s %s selected", data.Rider.FirstName, data.Rider.LastName))
	// lets give the ui a little event
	//w.Header().Add("HX-Trigger", fmt.Sprintf(`{"show-toast": {"kind": "success", "msg": "%s %s selected"}}`, rider.FirstName, rider.LastName))
	if err := h.partials.Render(partialRiderDetails, w, r, data); err != nil {
		slog.ErrorContext(r.Context(), "rider details", "id", id, "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	}

}

func (h *handler) RiderBikes(w http.ResponseWriter, r *http.Request) {

	time.Sleep(2 * time.Second)
	//"/riders/partials/{{.Rider.ID}}/bikes"
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "rider id is not the correct type", http.StatusBadRequest)
		return
	}

	reponse := map[string]any{
		"Error": "Failed to load Bikes",
	}

	h.partials.Render(partialBikes, w, r, reponse)
	//h.partials.RenderError(w, r, ui.PageError{Error: "Failed to load Bikes"})
	return

	bikes, err := h.srv.GetBikes(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "rider not found", http.StatusNotFound)
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "rider details", "id", id, "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	// lets give the ui a little event
	//w.Header().Add("HX-Trigger", fmt.Sprintf(`{"show-toast": {"kind": "success", "msg": "%s %s selected"}}`, rider.FirstName, rider.LastName))
	if err := h.partials.Render(partialBikes, w, r, bikes); err != nil {
		slog.ErrorContext(r.Context(), "rider details", "id", id, "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	}

}

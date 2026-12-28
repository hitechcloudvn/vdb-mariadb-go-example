package notes

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

// Handler serves the notes API and /health.
func Handler(store Store, log *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		var version string
		var tlsVersion sql.NullString
		err := store.DB.QueryRowContext(ctx, `SELECT VERSION(),
			(SELECT VARIABLE_VALUE FROM information_schema.SESSION_STATUS WHERE VARIABLE_NAME = 'Ssl_version')`).
			Scan(&version, &tlsVersion)
		if err != nil {
			log.Warn("health check failed", "err", err)
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "error"}) // no driver details
			return
		}
		tlsName := "none"
		if tlsVersion.Valid && tlsVersion.String != "" {
			tlsName = tlsVersion.String
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "version": version, "tls": tlsName,
			"pool": map[string]int{"open": store.DB.Stats().OpenConnections, "in_use": store.DB.Stats().InUse}})
	})

	mux.HandleFunc("GET /notes", func(w http.ResponseWriter, r *http.Request) {
		list, err := store.List(r.Context(), r.URL.Query().Get("q"), 50)
		if err != nil {
			serverError(w, log, err)
			return
		}
		writeJSON(w, http.StatusOK, list)
	})

	mux.HandleFunc("POST /notes", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Title string  `json:"title"`
			Body  *string `json:"body"`
		}
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
			return
		}
		note, err := store.Create(r.Context(), in.Title, in.Body)
		var invalid ValidationError
		switch {
		case errors.As(err, &invalid):
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": invalid.Msg})
		case err != nil:
			serverError(w, log, err)
		default:
			writeJSON(w, http.StatusCreated, note)
		}
	})

	mux.HandleFunc("PATCH /notes/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id <= 0 {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "note not found"})
			return
		}
		var in struct {
			Done *bool `json:"done"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&in); err != nil || in.Done == nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": `expected {"done": true|false}`})
			return
		}
		note, err := store.SetDone(r.Context(), id, *in.Done)
		switch {
		case errors.Is(err, ErrNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "note not found"})
		case err != nil:
			serverError(w, log, err)
		default:
			writeJSON(w, http.StatusOK, note)
		}
	})

	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func serverError(w http.ResponseWriter, log *slog.Logger, err error) {
	log.Error("request failed", "err", err)
	status := http.StatusInternalServerError
	if errors.Is(err, context.DeadlineExceeded) {
		status = http.StatusGatewayTimeout
	}
	writeJSON(w, status, map[string]string{"error": http.StatusText(status)})
}

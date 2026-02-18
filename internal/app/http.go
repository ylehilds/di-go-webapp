package app

import (
	"net/http"

	"log/slog"

	"github.com/byu-oit/golib/runtime/slogx"
)

func NewMux(svc *UserService) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /users", func(w http.ResponseWriter, r *http.Request) {
		if err := svc.Save(r.Context(), User{ID: "demo", Name: "demo"}); err != nil {
			slog.ErrorContext(r.Context(), "users save failed", slogx.Err(err))
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		slog.InfoContext(r.Context(), "users saved", slog.String("user_id", "demo"))
		w.WriteHeader(http.StatusAccepted)
	})

	return mux
}

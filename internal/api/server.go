package api

import (
	"encoding/json"
	"net/http"
)

func Serve() error {
	return http.ListenAndServe("127.0.0.1:8080", newHandler())
}

func newHandler() http.Handler {
	list := []Container{}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /containers", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(list)
	})

	return mux
}

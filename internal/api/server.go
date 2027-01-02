package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"os/exec"
	"time"

	"github.com/Raccoonerd/mini-docker/internal/container"
)

func Serve() error {
	return http.ListenAndServe("127.0.0.1:8080", newHandler())
}

func newHandler() http.Handler {
	s := newStore()
	mux := http.NewServeMux()

	mux.HandleFunc("GET /containers", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(s.list())
	})

	mux.HandleFunc("POST /containers", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var req struct {
			Command []string `json:"command"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, 400, err.Error())
			return
		}

		if len(req.Command) == 0 {
			writeError(w, 400, "no command")
			return
		}

		c, err := container.Start(req.Command[0], req.Command[1:])
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}

		info := Container{ID: c.ID, Command: req.Command, State: "running", CreatedAt: time.Now()}
		s.add(info)

		go func() {
			code := 0
			err := c.Wait()
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				code = exitErr.ExitCode()
			}

			s.markExited(info.ID, code)
		}()

		w.WriteHeader(201)
		json.NewEncoder(w).Encode(info)
	})

	mux.HandleFunc("GET /containers/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		info, ok := s.get(r.PathValue("id"))
		if !ok {
			writeError(w, 404, "container not found")
			return
		}
		json.NewEncoder(w).Encode(info)
	})

	return mux
}

func writeError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

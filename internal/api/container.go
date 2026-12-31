package api

import "time"

type Container struct {
	ID        string    `json:"id"`
	Command   []string  `json:"command"`
	State     string    `json:"state"`
	ExitCode  *int      `json:"exit_code"`
	CreatedAt time.Time `json:"created_at"`
}

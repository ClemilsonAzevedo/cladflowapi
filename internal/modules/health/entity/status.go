package entity

import "time"

type Status struct {
	Status  string         `json:"status"`
	Service string         `json:"service"`
	Env     string         `json:"env"`
	Version string         `json:"version"`
	Time    time.Time      `json:"time"`
	Stack   map[string]any `json:"stack"`
}

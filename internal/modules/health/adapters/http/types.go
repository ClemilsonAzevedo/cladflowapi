package health

type Response struct {
	Status  string         `json:"status"`
	Service string         `json:"service"`
	Env     string         `json:"env"`
	Version string         `json:"version"`
	Time    string         `json:"time"`
	Stack   map[string]any `json:"stack"`
}

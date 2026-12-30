package model

type DataRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
type DataResponse struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
type ErrorResponse struct {
	Error string `json:"error"`
}
type StatsResponse struct {
	Requests      int `json:"requests"`
	Keys          int `json:"keys"`
	UptimeSeconds int `json:"uptime_seconds"`
}

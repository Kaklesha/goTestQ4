package pdf

import "web_health_check/healthcheck"

type Status int

const (
	Processing Status = iota
	Completed
	Failed
)

type PdfState struct {
	ID     int                           `json:"id"`
	Status Status                        `json:"status"`
	Links  map[string]healthcheck.Status `json:"links"`
}

type PdfLinksReq struct {
	IDs []int `json:"links_list"`
}

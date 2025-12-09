package links

import "web_health_check/healthcheck"

type LinkData struct {
	ID    int                           `json:"id"`
	Links map[string]healthcheck.Status `json:"links"`
}

type LinksReq struct {
	Links []string `json:"links"`
}

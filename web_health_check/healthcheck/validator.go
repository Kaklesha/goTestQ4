package healthcheck

import (
	"log/slog"
	"net/http"
	"time"
	"web_health_check/common"
)

type validator struct {
	client *http.Client
	cache  *common.Cache[string, bool]
}

func newValidator() *validator {
	return &validator{
		client: &http.Client{
			Timeout: 2 * time.Second,
		},
		cache: common.NewCache[string, bool](time.Minute),
	}
}

func (v *validator) IsValidLink(link string, result chan bool) {
	cache, isValid := v.cache.GetValidCache(link)
	if isValid {
		result <- cache
		return
	}
	slog.Debug("validating link", slog.String("link", link))
	resp, err := v.client.Get(link)
	if err != nil {
		slog.Debug("not available", slog.String("link", link))
		v.cache.SetCache(link, false)
		result <- false
		return
	}
	if 200 <= resp.StatusCode && resp.StatusCode < 400 {
		slog.Debug("available", slog.String("link", link))
		v.cache.SetCache(link, true)
		result <- true
		return
	}
	slog.Debug("not available", slog.String("link", link))
	v.cache.SetCache(link, false)
	result <- false
}

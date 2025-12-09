package healthcheck

import (
	"fmt"
	"log/slog"
	"regexp"
	"web_health_check/common"
)

type Healthcheck struct {
	linkProtocolRegex *regexp.Regexp
	validator         *validator
	workerPool        *common.WorkerPool[job]
}

type job struct {
	Link        string
	ResultsChan chan healthcheckResult
}

type healthcheckResult struct {
	Link   string
	Result bool
}

func NewHealthcheck() (*Healthcheck, error) {
	linkProtocolRegex, err := regexp.Compile(`https?://`)
	if err != nil {
		return nil, err
	}
	hc := &Healthcheck{
		linkProtocolRegex: linkProtocolRegex,
		validator:         newValidator(),
	}
	hc.workerPool = common.NewWorkerPool(workers, hc.checkLink)
	return hc, nil
}

func (hc *Healthcheck) checkLink(j job) {
	if hc.linkProtocolRegex.MatchString(j.Link) {
		slog.Debug("protocol link check", slog.String("link", j.Link))
		linkResult := make(chan bool, 1)
		go hc.validator.IsValidLink(j.Link, linkResult)
		j.ResultsChan <- healthcheckResult{
			Link:   j.Link,
			Result: <-linkResult,
		}
		slog.Debug("protocol link check finished", slog.String("link", j.Link))
		return
	}

	linkResult := make(chan bool, 2)
	httpLink := fmt.Sprintf("http://%s", j.Link)
	slog.Debug("http link check", slog.String("link", j.Link), slog.String("httpLink", httpLink))
	go hc.validator.IsValidLink(httpLink, linkResult)
	httpsLink := fmt.Sprintf("https://%s", j.Link)
	slog.Debug("https link check", slog.String("link", j.Link), slog.String("httpsLink", httpsLink))
	go hc.validator.IsValidLink(httpsLink, linkResult)

	result1, result2 := <-linkResult

	j.ResultsChan <- healthcheckResult{
		Link:   j.Link,
		Result: result1 || result2,
	}
	slog.Debug("link check finished", slog.String("link", j.Link))
}

func (hc *Healthcheck) CheckLinks(links []string) map[string]Status {
	resultsChan := make(chan healthcheckResult, len(links))
	results := make(map[string]Status)

	for _, link := range links {
		hc.workerPool.Submit(job{
			Link:        link,
			ResultsChan: resultsChan,
		})
	}

	for range links {
		result := <-resultsChan
		if result.Result {
			results[result.Link] = Available
		} else {
			results[result.Link] = NotAvailable
		}
	}

	return results
}

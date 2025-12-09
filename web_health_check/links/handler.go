package links

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
)

type LinksHandler struct {
	service   *LinksService
	linkRegex *regexp.Regexp
}

func NewHandler(ls *LinksService) (*LinksHandler, error) {
	regex, err := regexp.Compile(`.{2,}\..{2,}`)
	if err != nil {
		return nil, err
	}
	return &LinksHandler{
		service:   ls,
		linkRegex: regex,
	}, nil
}

func (lh *LinksHandler) HandleLinks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var data LinksReq
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	for _, v := range data.Links {
		isLink := lh.linkRegex.MatchString(v)
		if !isLink {
			http.Error(w, fmt.Sprintf(`Invalid link: "%s"`, v), http.StatusBadRequest)
			return
		}
	}

	results, err := lh.service.ProcessLinks(data.Links)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(results)
}

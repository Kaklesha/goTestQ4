package pdf

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"web_health_check/links"
)

type PdfHandler struct {
	service *PdfService
}

func NewHandler(linksService *links.LinksService) (*PdfHandler, error) {
	ps, err := newService(linksService)
	if err != nil {
		return nil, err
	}
	return &PdfHandler{
		service: ps,
	}, nil
}

func (ph *PdfHandler) HandlePdfLinks(w http.ResponseWriter, r *http.Request) {
	var data PdfLinksReq
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if len(data.IDs) == 0 {
		http.Error(w, "Invalid body", http.StatusBadRequest)
		return
	}

	for _, v := range data.IDs {
		if v < 1 {
			http.Error(w, fmt.Sprintf(`Invalid ID: "%v"`, v), http.StatusBadRequest)
			return
		}
	}

	file, err := ph.service.LinksToPdf(&data.IDs)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Write(file)
}

func (ph *PdfHandler) HandlePdfById(w http.ResponseWriter, r *http.Request) {
	idString := r.PathValue("id")

	id, err := strconv.Atoi(idString)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	file, err := ph.service.PdfById(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Write(file)
}

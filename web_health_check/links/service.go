package links

import (
	"web_health_check/common"
	"web_health_check/healthcheck"
)

type LinksService struct {
	healthcheck *healthcheck.Healthcheck
	storage     *LinksStorage
	idHandler   *common.IdHandler
}

func NewService() (*LinksService, error) {
	hc, err := healthcheck.NewHealthcheck()
	if err != nil {
		return nil, err
	}
	hs, err := newStorage("storage/links")
	if err != nil {
		return nil, err
	}
	lastId, err := hs.GetLatestId()
	if err != nil {
		return nil, err
	}
	return &LinksService{
		healthcheck: hc,
		storage:     hs,
		idHandler: &common.IdHandler{
			ID: lastId + 1,
		},
	}, nil
}

func (ls *LinksService) ProcessLinks(links []string) (LinkData, error) {
	linksMap := ls.healthcheck.CheckLinks(links)
	ls.idHandler.Mu.Lock()
	defer ls.idHandler.Mu.Unlock()
	id := ls.idHandler.ID
	linkData := LinkData{
		ID:    id,
		Links: linksMap,
	}
	err := ls.storage.Write(linkData)
	if err != nil {
		return linkData, err
	}
	ls.idHandler.ID++
	return linkData, nil
}

func (ls *LinksService) GetLinksByIds(ids *[]int) []*LinkData {
	var links []*LinkData
	for _, id := range *ids {
		linkData, err := ls.storage.Read(id)
		if err == nil {
			links = append(links, linkData)
		}
	}
	return links
}

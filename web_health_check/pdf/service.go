package pdf

import (
	"errors"
	"web_health_check/common"
	"web_health_check/healthcheck"
	"web_health_check/links"
)

type PdfService struct {
	linksService *links.LinksService
	storage      *PdfStorage
	idHandler    *common.IdHandler
	workerPool   *common.WorkerPool[job]
}

type job struct {
	ID          int
	Links       map[string]healthcheck.Status
	ResultsChan chan pdfResult
}

type pdfResult struct {
	file []byte
	err  error
}

func newService(linksService *links.LinksService) (*PdfService, error) {
	ps, err := newStorage("storage/pdf")
	if err != nil {
		return nil, err
	}
	lastId, err := ps.GetLatestStateId()
	if err != nil {
		return nil, err
	}
	service := &PdfService{
		linksService: linksService,
		storage:      ps,
		idHandler: &common.IdHandler{
			ID: lastId + 1,
		},
	}
	service.workerPool = common.NewWorkerPool(workers, service.processFile)
	err = service.reprocessJobs()
	if err != nil {
		return nil, err
	}
	return service, nil
}

func (ps *PdfService) reprocessJobs() error {
	jobsToProcess, err := ps.storage.ReadByStatuses([]Status{Processing, Failed})
	if err != nil {
		return err
	}
	for _, state := range jobsToProcess {
		ps.workerPool.Submit(job{
			ID:    state.ID,
			Links: state.Links,
		})
	}
	return nil
}

func (ps *PdfService) processFile(job job) {
	ps.storage.WriteState(PdfState{
		ID:     job.ID,
		Status: Processing,
		Links:  job.Links,
	})

	file, err := ps.storage.WritePdf(job.ID, job.Links)
	jobStatus := Completed
	if err != nil {
		jobStatus = Failed
	}
	ps.storage.WriteState(PdfState{
		ID:     job.ID,
		Status: jobStatus,
		Links:  job.Links,
	})
	job.ResultsChan <- pdfResult{
		file: file,
		err:  err,
	}
}

func (ps *PdfService) LinksToPdf(ids *[]int) ([]byte, error) {
	ps.idHandler.Mu.Lock()
	id := ps.idHandler.ID
	ps.idHandler.ID++
	ps.idHandler.Mu.Unlock()

	linksMap := make(map[string]healthcheck.Status)
	linksData := ps.linksService.GetLinksByIds(ids)

	for _, linkData := range linksData {
		for link, status := range linkData.Links {
			_, found := linksMap[link]
			if !found {
				linksMap[link] = status
			} else if status == healthcheck.Available {
				linksMap[link] = status
			}
		}
	}

	resultChan := make(chan pdfResult, 1)

	ps.workerPool.Submit(job{
		ID:          id,
		Links:       linksMap,
		ResultsChan: resultChan,
	})

	result := <-resultChan

	return result.file, result.err
}

func (ps *PdfService) PdfById(id int) ([]byte, error) {
	state, err := ps.storage.ReadState(id)
	if err != nil {
		return nil, err
	}

	if state.Status != Completed {
		switch state.Status {
		case Processing:
			return nil, errors.New("file job is processing")
		case Failed:
			return nil, errors.New("file job is failed")
		default:
			return nil, errors.New("file cannot be accessed")
		}
	}

	return ps.storage.ReadPdf(id)
}

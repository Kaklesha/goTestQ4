package pdf

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"web_health_check/healthcheck"

	"codeberg.org/go-pdf/fpdf"
)

type PdfStorage struct {
	stateDir string
	filesDir string
}

func newStorage(dir string) (*PdfStorage, error) {
	stateDir := filepath.Join(dir, "state")
	err := os.MkdirAll(stateDir, 0755)
	if err != nil {
		return nil, err
	}
	filesDir := filepath.Join(dir, "files")
	err = os.MkdirAll(filesDir, 0755)
	if err != nil {
		return nil, err
	}
	return &PdfStorage{
		stateDir: stateDir,
		filesDir: filesDir,
	}, nil
}

func (ls *PdfStorage) getAnyStateFile(id int) (string, error) {
	matches, err := filepath.Glob(filepath.Join(ls.stateDir, fmt.Sprintf("%v_?.json", id)))
	if err != nil {
		return "", err
	}
	if len(matches) == 0 {
		return "", errors.New("file not found")
	}
	return matches[0], nil
}

func (ls *PdfStorage) ReadByStatuses(statuses []Status) ([]*PdfState, error) {
	pdfStates := []*PdfState{}
	if len(statuses) == 0 {
		return nil, errors.New("empty statuses filter")
	}

	for _, status := range statuses {
		matches, err := filepath.Glob(filepath.Join(ls.stateDir, fmt.Sprintf("?_%v.json", status)))
		if err != nil {
			return nil, err
		}

		for _, filename := range matches {
			file, err := os.ReadFile(filename)
			if err != nil {
				return nil, err
			}
			link := &PdfState{}
			err = json.Unmarshal(file, link)
			if err != nil {
				return nil, err
			}
			pdfStates = append(pdfStates, link)
		}
	}

	return pdfStates, nil
}

func (ls *PdfStorage) WriteState(state PdfState) error {
	fileName, err := ls.getAnyStateFile(state.ID)
	if err == nil {
		os.Remove(fileName)
	}

	file, err := os.Create(filepath.Join(ls.stateDir, fmt.Sprintf("%v_%v.json", state.ID, state.Status)))
	if err != nil {
		return err
	}
	defer file.Close()
	e := json.NewEncoder(file)
	return e.Encode(state)
}

func (ls *PdfStorage) ReadState(id int) (*PdfState, error) {
	fileName, err := ls.getAnyStateFile(id)
	if err != nil {
		return nil, err
	}
	file, err := os.ReadFile(fileName)
	if err != nil {
		return nil, err
	}
	link := &PdfState{}
	err = json.Unmarshal(file, link)
	if err != nil {
		return nil, err
	}
	return link, nil
}

func (ls *PdfStorage) GetLatestStateId() (int, error) {
	files, err := os.ReadDir(ls.stateDir)
	if err != nil {
		return 0, err
	}
	if len(files) == 0 {
		return 0, nil
	}
	lastFile := files[len(files)-1].Name()
	fileName := strings.Split(lastFile, ".")[0]
	fileId := strings.Split(fileName, "_")[0]
	return strconv.Atoi(fileId)
}

func (ls *PdfStorage) WritePdf(id int, linksMap map[string]healthcheck.Status) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(0, 0, fmt.Sprintf("Links result #%v", id))
	pdf.SetFont("Arial", "", 10)

	pdf.SetAutoPageBreak(true, 20) 
	
	linkIdx := 0
	for link, status := range linksMap {
		pdf.Ln(4)
		pdf.Cell(0, 20, fmt.Sprintf("%s: %s", link, status))
		linkIdx++
	}
	pdfFilepath := filepath.Join(ls.filesDir, fmt.Sprintf("%v.pdf", id))
	err := pdf.OutputFileAndClose(pdfFilepath)
	if err != nil {
		return nil, err
	}

	return os.ReadFile(pdfFilepath)
}

func (ls *PdfStorage) ReadPdf(id int) ([]byte, error) {
	return os.ReadFile(filepath.Join(ls.filesDir, fmt.Sprintf("%v.pdf", id)))
}

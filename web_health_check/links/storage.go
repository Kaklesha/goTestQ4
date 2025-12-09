package links

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type LinksStorage struct {
	dir string
}

func newStorage(dir string) (*LinksStorage, error) {
	err := os.MkdirAll(dir, 0755)
	if err != nil {
		return nil, err
	}
	return &LinksStorage{
		dir: dir,
	}, nil
}

func (ls *LinksStorage) Write(link LinkData) error {
	file, err := os.Create(filepath.Join(ls.dir, fmt.Sprintf("%v.json", link.ID)))
	if err != nil {
		return err
	}
	defer file.Close()
	e := json.NewEncoder(file)
	return e.Encode(link)
}

func (ls *LinksStorage) Read(id int) (*LinkData, error) {
	file, err := os.ReadFile(filepath.Join(ls.dir, fmt.Sprintf("%v.json", id)))
	if err != nil {
		return nil, err
	}
	link := &LinkData{}
	err = json.Unmarshal(file, link)
	if err != nil {
		return nil, err
	}
	return link, nil
}

func (ls *LinksStorage) GetLatestId() (int, error) {
	files, err := os.ReadDir(ls.dir)
	if err != nil {
		return 0, err
	}
	if len(files) == 0 {
		return 0, nil
	}
	lastFile := files[len(files)-1].Name()
	fileId := strings.Split(lastFile, ".")[0]
	return strconv.Atoi(fileId)
}

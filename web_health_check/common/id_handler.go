package common

import "sync"

type IdHandler struct {
	Mu sync.Mutex
	ID int
}

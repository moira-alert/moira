package index

import (
	"fmt"
	"time"

	"github.com/moira-alert/moira"
)

const (
	indexWaitTimeout = time.Second * 3
)

// SearchTriggers search for triggers in index and returns slice of trigger IDs.
func (index *Index) SearchTriggers(options moira.SearchOptions) (searchResults []*moira.SearchResult, total int64, err error) {
	if !index.checkIfIndexIsReady() {
		return make([]*moira.SearchResult, 0), 0, fmt.Errorf("index is not ready, please try later")
	}

	return index.triggerIndex.Search(options)
}

func (index *Index) checkIfIndexIsReady() bool {
	if index.IsReady() {
		return true
	}

	timeout := time.NewTimer(indexWaitTimeout)
	defer timeout.Stop()

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if index.IsReady() {
				return true
			}
		case <-timeout.C:
			return index.IsReady()
		}
	}
}

package bleve

import (
	"os"
	"sync"

	"github.com/blevesearch/bleve/v2"
	"github.com/blevesearch/bleve/v2/index/scorch"
	"github.com/blevesearch/bleve/v2/mapping"
)

// TriggerIndex is implementation of index.TriggerIndex interface.
type TriggerIndex struct {
	index     bleve.Index
	path      string
	closeOnce sync.Once
}

// CreateTriggerIndex returns TriggerIndex by provided mapping.
//
// Scorch only starts its persister and merger loops when a non-empty path is
// given. With an in-memory index (empty path) every Write creates a new segment
// and deleted documents stay as tombstones forever, so memory grows with every
// actualization. A fresh temporary directory keeps the index scratch data on
// disk and lets scorch compact segments in the background.
func CreateTriggerIndex(mapping mapping.IndexMapping) (*TriggerIndex, error) {
	indexPath, err := os.MkdirTemp("", "moira-trigger-index-")
	if err != nil {
		return nil, err
	}

	bleveIdx, err := bleve.NewUsing(indexPath, mapping, scorch.Name, scorch.Name, map[string]interface{}{})
	if err != nil {
		_ = os.RemoveAll(indexPath)

		return nil, err
	}

	newIndex := &TriggerIndex{
		index: bleveIdx,
		path:  indexPath,
	}

	return newIndex, nil
}

// Close releases the index and removes its temporary files.
// It is safe to call multiple times.
func (index *TriggerIndex) Close() error {
	var err error

	index.closeOnce.Do(func() {
		err = index.index.Close()

		if removeErr := os.RemoveAll(index.path); err == nil {
			err = removeErr
		}
	})

	return err
}

// GetCount returns number of documents in TriggerIndex.
func (index *TriggerIndex) GetCount() (int64, error) {
	documents, err := index.index.DocCount()
	if err != nil {
		return 0, err
	}

	return int64(documents), nil
}

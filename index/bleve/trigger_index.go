package bleve

import (
	"github.com/blevesearch/bleve/v2"
	"github.com/blevesearch/bleve/v2/index/scorch"
	"github.com/blevesearch/bleve/v2/mapping"
)

// TriggerIndex is implementation of index.TriggerIndex interface.
type TriggerIndex struct {
	index bleve.Index
}

// CreateTriggerIndex returns TriggerIndex by provided mapping.
func CreateTriggerIndex(mapping mapping.IndexMapping) (*TriggerIndex, error) {
	bleveIdx, err := bleve.NewUsing("", mapping, scorch.Name, scorch.Name, map[string]interface{}{
		"syncFreq":                  0,
		"segmentMergeThresholdFreq": 100,
	})
	if err != nil {
		return nil, err
	}

	newIndex := &TriggerIndex{
		index: bleveIdx,
	}

	return newIndex, nil
}

// Close closes the underlying bleve index.
func (index *TriggerIndex) Close() error {
	return index.index.Close()
}

// GetCount returns number of documents in TriggerIndex.
func (index *TriggerIndex) GetCount() (int64, error) {
	documents, err := index.index.DocCount()
	if err != nil {
		return 0, err
	}

	return int64(documents), nil
}

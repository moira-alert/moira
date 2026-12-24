package index

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/moira-alert/moira"
)

func (index *Index) writeByBatches(triggerIDs []string, batchSize int) error {
	triggerIDsBatches := moira.ChunkSlice(triggerIDs, batchSize)

	return index.handleTriggerBatches(triggerIDsBatches, len(triggerIDs))
}

func (index *Index) getTriggerChecksBatches(
	ctx context.Context,
	triggerIDsBatches [][]string,
) (triggerChecksChan chan []*moira.TriggerCheck, errorsChan chan error) {
	wg := sync.WaitGroup{}

	triggerChecksChan = make(chan []*moira.TriggerCheck, len(triggerIDsBatches))
	errorsChan = make(chan error, len(triggerIDsBatches))

	for _, triggerIDsBatch := range triggerIDsBatches {
		wg.Add(1)

		go func(batch []string) {
			defer wg.Done()

			if ctx.Err() != nil {
				return
			}

			newBatch, err := index.getTriggerChecksWithRetries(ctx, batch)
			if err != nil {
				if !errors.Is(err, context.Canceled) {
					errorsChan <- err
				}

				return
			}

			index.logger.Debug().
				Int("triggers_count", len(newBatch)).
				Msg("Get some trigger checks from DB")

			triggerChecksChan <- newBatch
		}(triggerIDsBatch)
	}

	go func() {
		wg.Wait()
		close(triggerChecksChan)
		close(errorsChan)
	}()

	return triggerChecksChan, errorsChan
}

func (index *Index) getTriggerChecksWithRetries(
	ctx context.Context,
	batch []string,
) ([]*moira.TriggerCheck, error) {
	var err error

	triesCount := 3
	for i := 1; i <= triesCount; i++ {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		var newBatch []*moira.TriggerCheck

		newBatch, err = index.database.GetTriggerChecks(batch)
		if err == nil {
			return newBatch, nil
		}

		index.logger.Warning().
			String("try_count", fmt.Sprintf("%d/%d", i, triesCount)).
			Error(err).
			Msg("Cannot get trigger checks from DB")
	}

	return nil, fmt.Errorf("cannot get trigger checks from DB after %d tries, last error: %w", triesCount, err)
}

func (index *Index) handleTriggerBatches(triggerIDsBatches [][]string, triggersTotal int) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	triggerChecksChan, getTriggersErrors := index.getTriggerChecksBatches(ctx, triggerIDsBatches)

	var firstErr error

	var once sync.Once

	recordError := func(err error) {
		once.Do(func() {
			firstErr = err

			cancel()
		})
	}

	wg := sync.WaitGroup{}

	// Watch DB errors concurrently so the first failure cancels all remaining work.
	wg.Add(1)

	go func() {
		defer wg.Done()

		for err := range getTriggersErrors {
			index.logger.Error().
				Error(err).
				Msg("Cannot get trigger checks from DB")

			recordError(err)
		}
	}()

	var count int64

	for batch := range triggerChecksChan {
		if ctx.Err() != nil {
			continue
		}

		wg.Add(1)

		go func(b []*moira.TriggerCheck) {
			defer wg.Done()

			if ctx.Err() != nil {
				return
			}

			if err := index.triggerIndex.Write(b); err != nil {
				index.logger.Error().
					Error(err).
					Msg("Cannot index trigger checks")

				recordError(err)

				return
			}

			atomic.AddInt64(&count, int64(len(b)))
			index.logger.Debug().
				Int("batch_size", len(b)).
				Int64("count", atomic.LoadInt64(&count)).
				Int("triggers_total", triggersTotal).
				Msg("Batch of triggers added to index")
		}(batch)
	}

	wg.Wait()

	return firstErr
}

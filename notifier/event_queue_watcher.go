package notifier

import (
	"context"
	"time"

	"github.com/moira-alert/moira"
	"github.com/moira-alert/moira/metrics"
)

// EventQueueWatcher is responsible for checking notifier state and marking notifier event queue metrics.
type EventQueueWatcher struct {
	logger   moira.Logger
	database moira.Database
	size     metrics.Meter
}

// NewEventQueueWatcher creates a watcher for the incoming event queue.
func NewEventQueueWatcher(logger moira.Logger, database moira.Database, size metrics.Meter) *EventQueueWatcher {
	return &EventQueueWatcher{database: database, size: size, logger: logger}
}

// Start starts queue in separate goroutine until ctx is cancelled.
// Use context.WithCancel, context.WithTimeout etc. to terminate check loop.
func (watcher *EventQueueWatcher) Start(ctx context.Context) {
	go watcher.watch(ctx)
}

func (watcher *EventQueueWatcher) watch(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	watcher.logger.Info().Msg("Moira Notifier event queue watcher started")

	for {
		select {
		case <-ctx.Done():
			watcher.logger.Info().Msg("Moira Notifier event queue watcher stopped")
			return
		case <-ticker.C:
			count, err := watcher.database.GetPendingEventCount()
			if err != nil {
				watcher.logger.Warning().Error(err).Msg("Failed to get queue size")
				continue
			}

			watcher.size.Mark(count)
		}
	}
}

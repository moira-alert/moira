package redis

import (
	"errors"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/moira-alert/moira"
	logging "github.com/moira-alert/moira/logging/zerolog_adapter"
	mock_clock "github.com/moira-alert/moira/mock/clock"
	"github.com/patrickmn/go-cache"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"gopkg.in/tomb.v2"
)

const (
	toInf   = "+inf"
	fromInf = "-inf"
)

func TestMetricsStoring(t *testing.T) {
	logger, _ := logging.GetLogger("dataBase")
	dataBase := NewTestDatabase(logger)
	dataBase.Flush()
	metric1 := "my.test.super.metric" //nolint
	metric2 := "my.test.super.metric2"
	pattern := "my.test.*.metric*" //nolint

	t.Run("GetPatterns works only if you add new trigger with this pattern", func(t *testing.T) {
		trigger := moira.Trigger{
			ID:       "id",
			Patterns: []string{pattern},
		}
		actual, err := dataBase.GetPatterns()
		require.NoError(t, err)
		require.Empty(t, actual)

		// But you still can add new metrics by this pattern
		err = dataBase.AddPatternMetric(pattern, metric1)
		require.NoError(t, err)

		actualMetric, err := dataBase.GetPatternMetrics(pattern)
		require.NoError(t, err)
		require.Len(t, actualMetric, 1)

		err = dataBase.AddPatternMetric(pattern, metric2)
		require.NoError(t, err)

		actualMetric, err = dataBase.GetPatternMetrics(pattern)
		require.NoError(t, err)
		require.Len(t, actualMetric, 2)

		// And nothing to remove
		err = dataBase.RemovePattern(pattern)
		require.NoError(t, err)

		actual, err = dataBase.GetPatterns()
		require.NoError(t, err)
		require.Empty(t, actual)

		// Now save trigger with this pattern
		dataBase.SaveTrigger(trigger.ID, &trigger) //nolint

		actual, err = dataBase.GetPatterns()
		require.NoError(t, err)
		require.Equal(t, trigger.Patterns, actual)

		// And you still can get metrics by this pattern
		actualMetric, err = dataBase.GetPatternMetrics(pattern)
		require.NoError(t, err)
		require.Len(t, actualMetric, 2)

		t.Run("You can remove pattern and metric separately", func(t *testing.T) {
			err = dataBase.RemovePattern(pattern)
			require.NoError(t, err)

			// But you still can get metrics by this pattern
			actualMetric, err = dataBase.GetPatternMetrics(pattern)
			require.NoError(t, err)
			require.Len(t, actualMetric, 2)

			err = dataBase.RemovePatternsMetrics([]string{pattern})
			require.NoError(t, err)
		})

		t.Run("You can remove pattern with metrics in one request", func(t *testing.T) {
			err = dataBase.RemovePatternWithMetrics(pattern)
			require.NoError(t, err)
		})

		// Now it have not patterns and metrics for this
		actual, err = dataBase.GetPatterns()
		require.NoError(t, err)
		require.Empty(t, actual)

		// And you still can get metrics by this pattern
		actualMetric, err = dataBase.GetPatternMetrics(pattern)
		require.NoError(t, err)
		require.Empty(t, actualMetric)
	})

	t.Run("Metrics values and retentions manipulation", func(t *testing.T) {
		val1 := &moira.MatchedMetric{
			Patterns:           []string{pattern},
			Metric:             metric1,
			Retention:          10,
			RetentionTimestamp: 10,
			Timestamp:          15,
			Value:              1,
		}
		val2 := &moira.MatchedMetric{
			Patterns:           []string{pattern},
			Metric:             metric1,
			Retention:          10,
			RetentionTimestamp: 20,
			Timestamp:          22,
			Value:              2,
		}
		val3 := &moira.MatchedMetric{
			Patterns:           []string{pattern},
			Metric:             metric1,
			Retention:          60,
			RetentionTimestamp: 60,
			Timestamp:          66,
			Value:              3,
		}

		actualRet, err := dataBase.GetMetricRetention(metric1)
		require.NoError(t, err)
		require.Equal(t, int64(60), actualRet)

		err = dataBase.SaveMetrics([]*moira.MatchedMetric{val1})
		require.NoError(t, err)

		actualRet, err = dataBase.GetMetricRetention(metric1)
		require.NoError(t, err)
		require.Equal(t, int64(10), actualRet)

		actualValues, err := dataBase.GetMetricsValues([]string{metric1}, 0, 9)
		require.NoError(t, err)
		require.Equal(t, map[string][]*moira.MetricValue{metric1: {}}, actualValues)

		actualValues, err = dataBase.GetMetricsValues([]string{metric1}, 0, 10)
		require.NoError(t, err)
		require.Equal(t, map[string][]*moira.MetricValue{metric1: {{Timestamp: 15, RetentionTimestamp: 10, Value: 1}}}, actualValues)

		actualValues, err = dataBase.GetMetricsValues([]string{metric1}, 10, 99)
		require.NoError(t, err)
		require.Equal(t, map[string][]*moira.MetricValue{metric1: {{Timestamp: 15, RetentionTimestamp: 10, Value: 1}}}, actualValues)

		actualValues, err = dataBase.GetMetricsValues([]string{metric1}, 11, 99)
		require.NoError(t, err)
		require.Equal(t, map[string][]*moira.MetricValue{metric1: {}}, actualValues)

		err = dataBase.SaveMetrics([]*moira.MatchedMetric{val2})
		require.NoError(t, err)

		actualValues, err = dataBase.GetMetricsValues([]string{metric1}, 0, 9)
		require.NoError(t, err)
		require.Equal(t, map[string][]*moira.MetricValue{metric1: {}}, actualValues)

		actualValues, err = dataBase.GetMetricsValues([]string{metric1}, 0, 10)
		require.NoError(t, err)
		require.Equal(t, map[string][]*moira.MetricValue{metric1: {{Timestamp: 15, RetentionTimestamp: 10, Value: 1}}}, actualValues)

		actualValues, err = dataBase.GetMetricsValues([]string{metric1}, 0, 19)
		require.NoError(t, err)
		require.Equal(t, map[string][]*moira.MetricValue{metric1: {{Timestamp: 15, RetentionTimestamp: 10, Value: 1}}}, actualValues)

		actualValues, err = dataBase.GetMetricsValues([]string{metric1}, 10, 99)
		require.NoError(t, err)
		require.Equal(t, map[string][]*moira.MetricValue{metric1: {{Timestamp: 15, RetentionTimestamp: 10, Value: 1}, {Timestamp: 22, RetentionTimestamp: 20, Value: 2}}}, actualValues)

		actualValues, err = dataBase.GetMetricsValues([]string{metric1}, 11, 99)
		require.NoError(t, err)
		require.Equal(t, map[string][]*moira.MetricValue{metric1: {{Timestamp: 22, RetentionTimestamp: 20, Value: 2}}}, actualValues)

		actualValues, err = dataBase.GetMetricsValues([]string{metric1}, 21, 99)
		require.NoError(t, err)
		require.Equal(t, map[string][]*moira.MetricValue{metric1: {}}, actualValues)

		// Save metric with changed retention
		err = dataBase.SaveMetrics([]*moira.MatchedMetric{val3})
		require.NoError(t, err)

		// But retention still old, because cache
		actualRet, err = dataBase.GetMetricRetention(metric1)
		require.NoError(t, err)
		require.Equal(t, int64(10), actualRet)
	})
}

func TestRemoveMetricRetention(t *testing.T) {
	logger, _ := logging.ConfigureLog("stdout", "warn", "test", true)
	dataBase := NewTestDatabase(logger)
	dataBase.Flush()

	defer dataBase.Flush()

	t.Run("Given metric", func(t *testing.T) {
		const metric = "my.test.super.metric"

		tsOlder := time.Now().UTC().Add(-80 * time.Second).Unix()
		tsNow := time.Now().UTC().Unix()
		metric1Value := &moira.MatchedMetric{
			Metric:             metric,
			Retention:          10,
			RetentionTimestamp: tsOlder,
			Timestamp:          tsOlder,
		}

		err := dataBase.SaveMetrics([]*moira.MatchedMetric{metric1Value})
		require.NoError(t, err)

		actualValues, err := dataBase.GetMetricsValues([]string{metric}, 0, tsNow)
		require.NoError(t, err)
		require.Equal(t, map[string][]*moira.MetricValue{
			metric: {
				&moira.MetricValue{
					RetentionTimestamp: tsOlder,
					Timestamp:          tsOlder,
				},
			},
		}, actualValues)

		t.Run("When remove metric retention", func(t *testing.T) {
			client := *dataBase.client

			err = dataBase.RemoveMetricRetention(metric)
			require.NoError(t, err)

			t.Run("metric retention key shouldn't be in database", func(t *testing.T) {
				isMetricRetentionExists := client.Exists(dataBase.context, metricRetentionKey(metric)).Val() == 1
				require.False(t, isMetricRetentionExists)
			})
		})
	})
}

func TestRemoveMetricValues(t *testing.T) {
	logger, _ := logging.GetLogger("dataBase")
	dataBase := NewTestDatabase(logger)
	dataBase.metricsCache = cache.New(time.Second*2, time.Minute*60)
	dataBase.Flush()

	defer dataBase.Flush()

	t.Run("Test that old metrics will be deleted", func(t *testing.T) {
		metric1 := "my.test.super.metric"
		pattern := "my.test.*.metric*"
		met1 := &moira.MatchedMetric{
			Patterns:           []string{pattern},
			Metric:             metric1,
			Retention:          10,
			RetentionTimestamp: 10,
			Timestamp:          15,
			Value:              1,
		}
		met2 := &moira.MatchedMetric{
			Patterns:           []string{pattern},
			Metric:             metric1,
			Retention:          10,
			RetentionTimestamp: 20,
			Timestamp:          24,
			Value:              2,
		}
		met3 := &moira.MatchedMetric{
			Patterns:           []string{pattern},
			Metric:             metric1,
			Retention:          10,
			RetentionTimestamp: 30,
			Timestamp:          34,
			Value:              3,
		}
		met4 := &moira.MatchedMetric{
			Patterns:           []string{pattern},
			Metric:             metric1,
			Retention:          10,
			RetentionTimestamp: 40,
			Timestamp:          46,
			Value:              4,
		}

		from := fromInf

		err := dataBase.SaveMetrics([]*moira.MatchedMetric{met1})
		require.NoError(t, err) // Save metric with changed retention
		err = dataBase.SaveMetrics([]*moira.MatchedMetric{met2})
		require.NoError(t, err) // Save metric with changed retention
		err = dataBase.SaveMetrics([]*moira.MatchedMetric{met3})
		require.NoError(t, err) // Save metric with changed retention
		err = dataBase.SaveMetrics([]*moira.MatchedMetric{met4})
		require.NoError(t, err)

		actualValues, err := dataBase.GetMetricsValues([]string{metric1}, 1, 99)
		require.NoError(t, err)
		require.Equal(t, map[string][]*moira.MetricValue{
			metric1: {
				&moira.MetricValue{Timestamp: 15, RetentionTimestamp: 10, Value: 1},
				&moira.MetricValue{Timestamp: 24, RetentionTimestamp: 20, Value: 2},
				&moira.MetricValue{Timestamp: 34, RetentionTimestamp: 30, Value: 3},
				&moira.MetricValue{Timestamp: 46, RetentionTimestamp: 40, Value: 4},
			},
		}, actualValues)

		var toTs int64 = 11

		to := strconv.FormatInt(toTs, 10)
		deletedCount, err := dataBase.RemoveMetricValues(metric1, from, to)
		require.NoError(t, err)
		require.Equal(t, int64(1), deletedCount)

		actualValues, err = dataBase.GetMetricsValues([]string{metric1}, 1, 99)
		require.NoError(t, err)
		require.Equal(t, map[string][]*moira.MetricValue{
			metric1: {
				&moira.MetricValue{Timestamp: 24, RetentionTimestamp: 20, Value: 2},
				&moira.MetricValue{Timestamp: 34, RetentionTimestamp: 30, Value: 3},
				&moira.MetricValue{Timestamp: 46, RetentionTimestamp: 40, Value: 4},
			},
		}, actualValues)

		toTs = 22
		to = strconv.FormatInt(toTs, 10)
		deletedCount, err = dataBase.RemoveMetricValues(metric1, from, to)
		require.NoError(t, err)
		require.Equal(t, int64(0), deletedCount)

		actualValues, err = dataBase.GetMetricsValues([]string{metric1}, 1, 99)
		require.NoError(t, err)
		require.Equal(t, map[string][]*moira.MetricValue{
			metric1: {
				&moira.MetricValue{Timestamp: 24, RetentionTimestamp: 20, Value: 2},
				&moira.MetricValue{Timestamp: 34, RetentionTimestamp: 30, Value: 3},
				&moira.MetricValue{Timestamp: 46, RetentionTimestamp: 40, Value: 4},
			},
		}, actualValues)

		err = dataBase.RemoveMetricsValues([]string{metric1}, 22)
		require.NoError(t, err)

		actualValues, err = dataBase.GetMetricsValues([]string{metric1}, 1, 99)
		require.NoError(t, err)
		require.Equal(t, map[string][]*moira.MetricValue{
			metric1: {
				&moira.MetricValue{Timestamp: 24, RetentionTimestamp: 20, Value: 2},
				&moira.MetricValue{Timestamp: 34, RetentionTimestamp: 30, Value: 3},
				&moira.MetricValue{Timestamp: 46, RetentionTimestamp: 40, Value: 4},
			},
		}, actualValues)

		dataBase.metricsCache.Flush()

		err = dataBase.RemoveMetricsValues([]string{metric1}, 22)
		require.NoError(t, err)

		actualValues, err = dataBase.GetMetricsValues([]string{metric1}, 1, 99)
		require.NoError(t, err)
		require.Equal(t, map[string][]*moira.MetricValue{
			metric1: {
				&moira.MetricValue{Timestamp: 34, RetentionTimestamp: 30, Value: 3},
				&moira.MetricValue{Timestamp: 46, RetentionTimestamp: 40, Value: 4},
			},
		}, actualValues)

		dataBase.metricsCache.Flush()

		toTs = 30
		to = strconv.FormatInt(toTs, 10)
		deletedCount, err = dataBase.RemoveMetricValues(metric1, from, to)
		require.NoError(t, err)
		require.Equal(t, int64(1), deletedCount)

		actualValues, err = dataBase.GetMetricsValues([]string{metric1}, 1, 99)
		require.NoError(t, err)
		require.Equal(t, map[string][]*moira.MetricValue{
			metric1: {
				&moira.MetricValue{Timestamp: 46, RetentionTimestamp: 40, Value: 4},
			},
		}, actualValues)

		dataBase.metricsCache.Flush()

		toTs = 39
		to = strconv.FormatInt(toTs, 10)
		deletedCount, err = dataBase.RemoveMetricValues(metric1, from, to)
		require.NoError(t, err)
		require.Equal(t, int64(0), deletedCount)

		actualValues, err = dataBase.GetMetricsValues([]string{metric1}, 1, 99)
		require.NoError(t, err)
		require.Equal(t, map[string][]*moira.MetricValue{
			metric1: {
				&moira.MetricValue{Timestamp: 46, RetentionTimestamp: 40, Value: 4},
			},
		}, actualValues)

		dataBase.metricsCache.Flush()

		toTs = 49
		to = strconv.FormatInt(toTs, 10)
		deletedCount, err = dataBase.RemoveMetricValues(metric1, from, to)
		require.NoError(t, err)
		require.Equal(t, int64(1), deletedCount)

		actualValues, err = dataBase.GetMetricsValues([]string{metric1}, 1, 99)
		require.NoError(t, err)
		require.Equal(t, map[string][]*moira.MetricValue{metric1: {}}, actualValues)
	})

	t.Run("Test remove metric values", func(t *testing.T) {
		metric := "metric1"

		metric1 := &moira.MatchedMetric{
			Metric:             metric,
			RetentionTimestamp: 10,
			Timestamp:          10,
			Retention:          10,
			Value:              1,
		}

		metric2 := &moira.MatchedMetric{
			Metric:             metric,
			RetentionTimestamp: 20,
			Timestamp:          20,
			Retention:          10,
			Value:              2,
		}

		metric3 := &moira.MatchedMetric{
			Metric:             metric,
			RetentionTimestamp: 30,
			Timestamp:          30,
			Retention:          10,
			Value:              3,
		}

		metric4 := &moira.MatchedMetric{
			Metric:             metric,
			RetentionTimestamp: 40,
			Timestamp:          40,
			Retention:          10,
			Value:              4,
		}

		metric5 := &moira.MatchedMetric{
			Metric:             metric,
			RetentionTimestamp: 50,
			Timestamp:          50,
			Retention:          10,
			Value:              5,
		}

		t.Run("Deleting metrics over the entire interval (from -inf to +inf)", func(t *testing.T) {
			defer func() {
				dataBase.metricsCache.Flush()
			}()

			from := fromInf
			to := toInf

			err := dataBase.SaveMetrics([]*moira.MatchedMetric{metric1})
			require.NoError(t, err)
			err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric2})
			require.NoError(t, err)
			err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric3})
			require.NoError(t, err)
			err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric4})
			require.NoError(t, err)
			err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric5})
			require.NoError(t, err)

			dataBase.metricsCache.Flush()

			actualValues, err := dataBase.GetMetricsValues([]string{metric}, 1, 99)
			require.NoError(t, err)
			require.Equal(t, map[string][]*moira.MetricValue{
				metric: {
					&moira.MetricValue{Timestamp: 10, RetentionTimestamp: 10, Value: 1},
					&moira.MetricValue{Timestamp: 20, RetentionTimestamp: 20, Value: 2},
					&moira.MetricValue{Timestamp: 30, RetentionTimestamp: 30, Value: 3},
					&moira.MetricValue{Timestamp: 40, RetentionTimestamp: 40, Value: 4},
					&moira.MetricValue{Timestamp: 50, RetentionTimestamp: 50, Value: 5},
				},
			}, actualValues)

			deletedMetrics, err := dataBase.RemoveMetricValues(metric, from, to)
			require.NoError(t, err)
			require.Equal(t, int64(5), deletedMetrics)

			actualValues, err = dataBase.GetMetricsValues([]string{metric}, 1, 99)
			require.NoError(t, err)
			require.Equal(t, map[string][]*moira.MetricValue{metric: {}}, actualValues)
		})

		t.Run("Deletion of metrics on the interval up to the first metric (from -inf to 5)", func(t *testing.T) {
			defer func() {
				dataBase.metricsCache.Flush()

				deletedMetrics, err := dataBase.RemoveMetricValues(metric, fromInf, toInf)
				require.NoError(t, err)
				require.Equal(t, int64(5), deletedMetrics)
			}()

			from := fromInf
			to := "5"

			err := dataBase.SaveMetrics([]*moira.MatchedMetric{metric1})
			require.NoError(t, err)
			err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric2})
			require.NoError(t, err)
			err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric3})
			require.NoError(t, err)
			err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric4})
			require.NoError(t, err)
			err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric5})
			require.NoError(t, err)

			dataBase.metricsCache.Flush()

			deletedMetrics, err := dataBase.RemoveMetricValues(metric, from, to)
			require.NoError(t, err)
			require.Equal(t, int64(0), deletedMetrics)

			actualValues, err := dataBase.GetMetricsValues([]string{metric}, 1, 99)
			require.NoError(t, err)
			require.Equal(t, map[string][]*moira.MetricValue{
				metric: {
					&moira.MetricValue{Timestamp: 10, RetentionTimestamp: 10, Value: 1},
					&moira.MetricValue{Timestamp: 20, RetentionTimestamp: 20, Value: 2},
					&moira.MetricValue{Timestamp: 30, RetentionTimestamp: 30, Value: 3},
					&moira.MetricValue{Timestamp: 40, RetentionTimestamp: 40, Value: 4},
					&moira.MetricValue{Timestamp: 50, RetentionTimestamp: 50, Value: 5},
				},
			}, actualValues)
		})

		t.Run("Deleting metrics on the interval after the last metric (from 60 to +inf)", func(t *testing.T) {
			defer func() {
				dataBase.metricsCache.Flush()

				deletedMetrics, err := dataBase.RemoveMetricValues(metric, fromInf, toInf)
				require.NoError(t, err)
				require.Equal(t, int64(5), deletedMetrics)
			}()

			from := "60"
			to := toInf

			err := dataBase.SaveMetrics([]*moira.MatchedMetric{metric1})
			require.NoError(t, err)
			err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric2})
			require.NoError(t, err)
			err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric3})
			require.NoError(t, err)
			err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric4})
			require.NoError(t, err)
			err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric5})
			require.NoError(t, err)

			dataBase.metricsCache.Flush()

			deletedMetrics, err := dataBase.RemoveMetricValues(metric, from, to)
			require.NoError(t, err)
			require.Equal(t, int64(0), deletedMetrics)

			actualValues, err := dataBase.GetMetricsValues([]string{metric}, 1, 99)
			require.NoError(t, err)
			require.Equal(t, map[string][]*moira.MetricValue{
				metric: {
					&moira.MetricValue{Timestamp: 10, RetentionTimestamp: 10, Value: 1},
					&moira.MetricValue{Timestamp: 20, RetentionTimestamp: 20, Value: 2},
					&moira.MetricValue{Timestamp: 30, RetentionTimestamp: 30, Value: 3},
					&moira.MetricValue{Timestamp: 40, RetentionTimestamp: 40, Value: 4},
					&moira.MetricValue{Timestamp: 50, RetentionTimestamp: 50, Value: 5},
				},
			}, actualValues)
		})

		t.Run("Deleting metrics inside the metric interval (from 20 to 40)", func(t *testing.T) {
			defer func() {
				dataBase.metricsCache.Flush()

				deletedMetrics, err := dataBase.RemoveMetricValues(metric, fromInf, toInf)
				require.NoError(t, err)
				require.Equal(t, int64(2), deletedMetrics)
			}()

			from := "20"
			to := "40"

			err := dataBase.SaveMetrics([]*moira.MatchedMetric{metric1})
			require.NoError(t, err)
			err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric2})
			require.NoError(t, err)
			err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric3})
			require.NoError(t, err)
			err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric4})
			require.NoError(t, err)
			err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric5})
			require.NoError(t, err)

			dataBase.metricsCache.Flush()

			deletedMetrics, err := dataBase.RemoveMetricValues(metric, from, to)
			require.NoError(t, err)
			require.Equal(t, int64(3), deletedMetrics)

			actualValues, err := dataBase.GetMetricsValues([]string{metric}, 1, 99)
			require.NoError(t, err)
			require.Equal(t, map[string][]*moira.MetricValue{
				metric: {
					&moira.MetricValue{Timestamp: 10, RetentionTimestamp: 10, Value: 1},
					&moira.MetricValue{Timestamp: 50, RetentionTimestamp: 50, Value: 5},
				},
			}, actualValues)
		})
	})
}

func TestMetricSubscription(t *testing.T) {
	logger, _ := logging.GetLogger("dataBase")
	dataBase := NewTestDatabase(logger)

	dataBase.Flush()
	defer dataBase.Flush()

	metric1 := "my.test.super.metric"
	metric2 := "my.test.super.metric2"
	pattern := "my.test.*.metric*"

	t.Run("Subscription manipulation", func(t *testing.T) {
		var tomb1 tomb.Tomb

		ch, err := dataBase.SubscribeMetricEvents(&tomb1,
			&moira.SubscribeMetricEventsParams{BatchSize: 100, Delay: time.Duration(0)})
		require.NoError(t, err)
		require.NotNil(t, ch)

		met1 := &moira.MatchedMetric{
			Patterns:           []string{pattern},
			Metric:             metric1,
			Retention:          10,
			RetentionTimestamp: 10,
			Timestamp:          15,
			Value:              1,
		}

		met2 := &moira.MatchedMetric{
			Patterns:           []string{pattern},
			Metric:             metric2,
			Retention:          20,
			RetentionTimestamp: 20,
			Timestamp:          25,
			Value:              2,
		}
		numberOfChecks := 0

		tomb1.Go(func() error {
			for {
				metricEvent, ok := <-ch
				if !ok {
					numberOfChecks++

					logger.Info().Msg("Channel closed, end test")

					return nil
				}

				if metricEvent.Metric == metric1 {
					numberOfChecks++

					require.Equal(t, &moira.MetricEvent{Pattern: pattern, Metric: metric1}, metricEvent)
				}

				if metricEvent.Metric == metric2 {
					numberOfChecks++

					require.Equal(t, &moira.MetricEvent{Pattern: pattern, Metric: metric2}, metricEvent)
				}
			}
		})

		err = dataBase.SaveMetrics([]*moira.MatchedMetric{met1})
		require.NoError(t, err)
		err = dataBase.SaveMetrics([]*moira.MatchedMetric{met2})
		require.NoError(t, err)
		time.Sleep(time.Second * 6)
		tomb1.Kill(nil)
		err = tomb1.Wait()
		require.NoError(t, err)

		require.Equal(t, int(3), numberOfChecks)
	})
}

func TestMetricsStoringErrorConnection(t *testing.T) {
	logger, _ := logging.GetLogger("dataBase")
	dataBase := NewTestDatabaseWithIncorrectConfig(logger)
	dataBase.Flush()

	defer dataBase.Flush()

	t.Run("Should throw error when no connection", func(t *testing.T) {
		actual, err := dataBase.GetPatterns()
		require.Empty(t, actual)
		require.Error(t, err)

		actual1, err := dataBase.GetMetricsValues([]string{"123"}, 0, 1)
		require.Empty(t, actual1)
		require.Error(t, err)

		err = dataBase.SaveMetrics([]*moira.MatchedMetric{
			{Value: 1, RetentionTimestamp: 1, Timestamp: 1, Retention: 60, Patterns: []string{"12"}, Metric: "123"},
		})
		require.Error(t, err)

		actual2, err := dataBase.GetMetricRetention("123")
		require.Equal(t, int64(0), actual2)
		require.Error(t, err)

		err = dataBase.AddPatternMetric("123", "123234")
		require.Error(t, err)

		actual, err = dataBase.GetPatternMetrics("123")
		require.Empty(t, actual)
		require.Error(t, err)

		err = dataBase.RemovePattern("123")
		require.Error(t, err)

		err = dataBase.RemovePatternsMetrics([]string{"123"})
		require.Error(t, err)

		err = dataBase.RemovePatternWithMetrics("123")
		require.Error(t, err)

		from := fromInf

		var toTs int64 = 1

		to := strconv.FormatInt(toTs, 10)
		deletedCount, err := dataBase.RemoveMetricValues("123", from, to)
		require.Error(t, err)
		require.Equal(t, int64(0), deletedCount)

		var tomb1 tomb.Tomb

		ch, err := dataBase.SubscribeMetricEvents(&tomb1,
			&moira.SubscribeMetricEventsParams{BatchSize: 100, Delay: time.Duration(0)})
		require.Error(t, err)
		require.Empty(t, ch)
	})
}

func TestCleanupOutdatedMetrics(t *testing.T) {
	logger, _ := logging.ConfigureLog("stdout", "warn", "test", true)
	dataBase := NewTestDatabase(logger)
	dataBase.Flush()

	defer dataBase.Flush()

	t.Run("Given 2 metrics with 2 values older then 1 minute and 2 values younger then 1 minute", func(t *testing.T) {
		const (
			metric1 = "my.test.super.metric"
			metric2 = "my.test.super.metric2"
			pattern = "my.test.*.metric*"
		)

		tsOlder1 := time.Now().UTC().Add(-80 * time.Second).Unix()
		tsOlder2 := time.Now().UTC().Add(-70 * time.Second).Unix()
		tsYounger1 := time.Now().UTC().Add(-50 * time.Second).Unix()
		tsYounger2 := time.Now().UTC().Add(-40 * time.Second).Unix()
		tsNow := time.Now().UTC().Unix()
		metric1Value1 := &moira.MatchedMetric{
			Patterns:           []string{pattern},
			Metric:             metric1,
			Retention:          10,
			RetentionTimestamp: tsOlder1,
			Timestamp:          tsOlder1 + 5,
			Value:              1,
		}
		metric1Value2 := &moira.MatchedMetric{
			Patterns:           []string{pattern},
			Metric:             metric1,
			Retention:          10,
			RetentionTimestamp: tsOlder2,
			Timestamp:          tsOlder2 + 5,
			Value:              2,
		}
		metric1Value3 := &moira.MatchedMetric{
			Patterns:           []string{pattern},
			Metric:             metric1,
			Retention:          10,
			RetentionTimestamp: tsYounger1,
			Timestamp:          tsYounger1 + 5,
			Value:              3,
		}
		metric1Value4 := &moira.MatchedMetric{
			Patterns:           []string{pattern},
			Metric:             metric1,
			Retention:          10,
			RetentionTimestamp: tsYounger2,
			Timestamp:          tsYounger2 + 5,
			Value:              4,
		}

		metric2Value1 := &moira.MatchedMetric{
			Patterns:           []string{pattern},
			Metric:             metric2,
			Retention:          10,
			RetentionTimestamp: tsOlder1,
			Timestamp:          tsOlder1 + 5,
			Value:              1,
		}
		metric2Value2 := &moira.MatchedMetric{
			Patterns:           []string{pattern},
			Metric:             metric2,
			Retention:          10,
			RetentionTimestamp: tsOlder2,
			Timestamp:          tsOlder2 + 5,
			Value:              2,
		}
		metric2Value3 := &moira.MatchedMetric{
			Patterns:           []string{pattern},
			Metric:             metric2,
			Retention:          10,
			RetentionTimestamp: tsYounger1,
			Timestamp:          tsYounger1 + 5,
			Value:              3,
		}
		metric2Value4 := &moira.MatchedMetric{
			Patterns:           []string{pattern},
			Metric:             metric2,
			Retention:          10,
			RetentionTimestamp: tsYounger2,
			Timestamp:          tsYounger2 + 5,
			Value:              4,
		}

		err := dataBase.SaveMetrics([]*moira.MatchedMetric{metric1Value1})
		require.NoError(t, err)
		err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric1Value2})
		require.NoError(t, err)
		err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric1Value3})
		require.NoError(t, err)
		err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric1Value4})
		require.NoError(t, err)

		err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric2Value1})
		require.NoError(t, err)
		err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric2Value2})
		require.NoError(t, err)
		err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric2Value3})
		require.NoError(t, err)
		err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric2Value4})
		require.NoError(t, err)

		actualValues, err := dataBase.GetMetricsValues([]string{metric1, metric2}, 0, tsNow)
		require.NoError(t, err)
		require.Equal(t, map[string][]*moira.MetricValue{
			metric1: {
				&moira.MetricValue{Timestamp: tsOlder1 + 5, RetentionTimestamp: tsOlder1, Value: 1},
				&moira.MetricValue{Timestamp: tsOlder2 + 5, RetentionTimestamp: tsOlder2, Value: 2},
				&moira.MetricValue{Timestamp: tsYounger1 + 5, RetentionTimestamp: tsYounger1, Value: 3},
				&moira.MetricValue{Timestamp: tsYounger2 + 5, RetentionTimestamp: tsYounger2, Value: 4},
			},
			metric2: {
				&moira.MetricValue{Timestamp: tsOlder1 + 5, RetentionTimestamp: tsOlder1, Value: 1},
				&moira.MetricValue{Timestamp: tsOlder2 + 5, RetentionTimestamp: tsOlder2, Value: 2},
				&moira.MetricValue{Timestamp: tsYounger1 + 5, RetentionTimestamp: tsYounger1, Value: 3},
				&moira.MetricValue{Timestamp: tsYounger2 + 5, RetentionTimestamp: tsYounger2, Value: 4},
			},
		}, actualValues)

		t.Run("When clean up metrics with wrong value of duration was called (positive number)", func(t *testing.T) {
			err = dataBase.CleanUpOutdatedMetrics(time.Hour)
			require.Equal(
				t,
				errors.New("clean up duration value must be less than zero, otherwise all metrics will be removed"),
				err,
			)
		})

		t.Run("When clean up metrics older then 1 minute was called", func(t *testing.T) {
			err = dataBase.CleanUpOutdatedMetrics(-time.Minute)
			require.NoError(t, err)

			t.Run("No metrics older then 1 minute should be in database", func(t *testing.T) {
				actualValues, err = dataBase.GetMetricsValues([]string{metric1, metric2}, 0, tsNow)
				require.NoError(t, err)
				require.Equal(t, map[string][]*moira.MetricValue{
					metric1: {
						&moira.MetricValue{Timestamp: tsYounger1 + 5, RetentionTimestamp: tsYounger1, Value: 3},
						&moira.MetricValue{Timestamp: tsYounger2 + 5, RetentionTimestamp: tsYounger2, Value: 4},
					},
					metric2: {
						&moira.MetricValue{Timestamp: tsYounger1 + 5, RetentionTimestamp: tsYounger1, Value: 3},
						&moira.MetricValue{Timestamp: tsYounger2 + 5, RetentionTimestamp: tsYounger2, Value: 4},
					},
				}, actualValues)
			})
		})
	})
}

func TestCleanupFutureMetrics(t *testing.T) {
	logger, _ := logging.ConfigureLog("stdout", "warn", "test", true)
	dataBase := NewTestDatabase(logger)
	dataBase.Flush()

	defer dataBase.Flush()

	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()

	mockClock := mock_clock.NewMockClock(mockCtrl)

	dataBase.Clock = mockClock

	testTime := time.Date(2022, time.June, 6, 10, 0, 0, 0, time.UTC)
	testTimeUnix := testTime.Unix()

	retention := 10

	t.Run("Test clean up future metrics", func(t *testing.T) {
		const (
			metric1 = "metric1"
			metric2 = "metric2"
			metric3 = "metric3"
		)

		matchedMetric1 := &moira.MatchedMetric{
			Metric:             metric1,
			Value:              1,
			Timestamp:          testTimeUnix,
			RetentionTimestamp: testTimeUnix,
			Retention:          retention,
		}

		matchedMetric2 := &moira.MatchedMetric{
			Metric:             metric1,
			Value:              2,
			Timestamp:          testTimeUnix + int64(retention),
			RetentionTimestamp: testTimeUnix + int64(retention),
			Retention:          retention,
		}

		matchedMetric3 := &moira.MatchedMetric{
			Metric:             metric2,
			Value:              3,
			Timestamp:          testTimeUnix,
			RetentionTimestamp: testTimeUnix,
			Retention:          retention,
		}

		matchedMetric4 := &moira.MatchedMetric{
			Metric:             metric2,
			Value:              4,
			Timestamp:          testTimeUnix + int64(retention),
			RetentionTimestamp: testTimeUnix + int64(retention),
			Retention:          retention,
		}

		matchedMetric5 := &moira.MatchedMetric{
			Metric:             metric3,
			Value:              5,
			Timestamp:          testTimeUnix,
			RetentionTimestamp: testTimeUnix,
			Retention:          retention,
		}

		t.Run("Without future metrics", func(t *testing.T) {
			defer func() {
				dataBase.metricsCache.Flush()
			}()

			err := dataBase.SaveMetrics([]*moira.MatchedMetric{
				matchedMetric1,
				matchedMetric3,
				matchedMetric5,
			})
			require.NoError(t, err)

			err = dataBase.SaveMetrics([]*moira.MatchedMetric{
				matchedMetric2,
				matchedMetric4,
			})
			require.NoError(t, err)

			mockClock.EXPECT().NowUTC().Return(testTime).Times(1)

			err = dataBase.CleanUpFutureMetrics(time.Hour)
			require.NoError(t, err)

			actualMetrics, err := dataBase.GetMetricsValues([]string{metric1, metric2, metric3}, testTimeUnix, testTimeUnix+int64(retention))
			require.Equal(t, map[string][]*moira.MetricValue{
				metric1: {
					{
						RetentionTimestamp: testTimeUnix,
						Timestamp:          testTimeUnix,
						Value:              1,
					},
					{
						RetentionTimestamp: testTimeUnix + int64(retention),
						Timestamp:          testTimeUnix + int64(retention),
						Value:              2,
					},
				},
				metric2: {
					{
						RetentionTimestamp: testTimeUnix,
						Timestamp:          testTimeUnix,
						Value:              3,
					},
					{
						RetentionTimestamp: testTimeUnix + int64(retention),
						Timestamp:          testTimeUnix + int64(retention),
						Value:              4,
					},
				},
				metric3: {
					{
						RetentionTimestamp: testTimeUnix,
						Timestamp:          testTimeUnix,
						Value:              5,
					},
				},
			}, actualMetrics)
			require.NoError(t, err)
		})

		t.Run("With future metrics", func(t *testing.T) {
			defer func() {
				dataBase.metricsCache.Flush()
			}()

			err := dataBase.SaveMetrics([]*moira.MatchedMetric{
				matchedMetric1,
				matchedMetric3,
				matchedMetric5,
			})
			require.NoError(t, err)

			err = dataBase.SaveMetrics([]*moira.MatchedMetric{
				matchedMetric2,
				matchedMetric4,
			})
			require.NoError(t, err)

			mockClock.EXPECT().NowUTC().Return(testTime).Times(1)

			err = dataBase.CleanUpFutureMetrics(5 * time.Second)
			require.NoError(t, err)

			actualMetrics, err := dataBase.GetMetricsValues([]string{metric1, metric2, metric3}, testTimeUnix, testTimeUnix+int64(retention))
			require.Equal(t, map[string][]*moira.MetricValue{
				metric1: {
					{
						RetentionTimestamp: testTimeUnix,
						Timestamp:          testTimeUnix,
						Value:              1,
					},
				},
				metric2: {
					{
						RetentionTimestamp: testTimeUnix,
						Timestamp:          testTimeUnix,
						Value:              3,
					},
				},
				metric3: {
					{
						RetentionTimestamp: testTimeUnix,
						Timestamp:          testTimeUnix,
						Value:              5,
					},
				},
			}, actualMetrics)
			require.NoError(t, err)
		})
	})
}

func TestCleanupOutdatedPatternMetrics(t *testing.T) {
	logger, _ := logging.ConfigureLog("stdout", "warn", "test", true)
	dataBase := NewTestDatabase(logger)
	dataBase.Flush()

	defer dataBase.Flush()

	const (
		pattern1 = "pattern1"
		pattern2 = "pattern2"
		pattern3 = "pattern3"

		metric1 = "metric1"
		metric2 = "metric2"
		metric3 = "metric3"
		metric4 = "metric4"
		metric5 = "metric5"
	)

	t.Run("Test clean up outdated pattern metrics", func(t *testing.T) {
		t.Run("Without outdated metrics", func(t *testing.T) {
			defer func() {
				err := dataBase.RemovePatternWithMetrics(pattern1)
				require.NoError(t, err)

				err = dataBase.RemovePatternWithMetrics(pattern2)
				require.NoError(t, err)

				err = dataBase.RemovePatternWithMetrics(pattern3)
				require.NoError(t, err)
			}()

			matchedMetric1 := &moira.MatchedMetric{
				Patterns: []string{pattern1},
				Metric:   metric1,
			}
			matchedMetric2 := &moira.MatchedMetric{
				Patterns: []string{pattern1},
				Metric:   metric2,
			}
			matchedMetric3 := &moira.MatchedMetric{
				Patterns: []string{pattern2},
				Metric:   metric3,
			}
			matchedMetric4 := &moira.MatchedMetric{
				Patterns: []string{pattern2},
				Metric:   metric4,
			}
			matchedMetric5 := &moira.MatchedMetric{
				Patterns: []string{pattern3},
				Metric:   metric5,
			}

			err := dataBase.addPatterns(pattern1, pattern2, pattern3)
			require.NoError(t, err)

			err = dataBase.SaveMetrics([]*moira.MatchedMetric{
				matchedMetric1,
				matchedMetric2,
				matchedMetric3,
				matchedMetric4,
				matchedMetric5,
			})
			require.NoError(t, err)

			count, err := dataBase.CleanupOutdatedPatternMetrics()
			require.NoError(t, err)
			require.Equal(t, int64(0), count)

			pattern1Metrics, err := dataBase.GetPatternMetrics(pattern1)
			require.NoError(t, err)
			require.ElementsMatch(t, pattern1Metrics, []string{metric1, metric2})

			pattern2Metrics, err := dataBase.GetPatternMetrics(pattern2)
			require.NoError(t, err)
			require.ElementsMatch(t, pattern2Metrics, []string{metric3, metric4})

			pattern3Metrics, err := dataBase.GetPatternMetrics(pattern3)
			require.NoError(t, err)
			require.ElementsMatch(t, pattern3Metrics, []string{metric5})
		})

		t.Run("With outdated metrics", func(t *testing.T) {
			defer func() {
				err := dataBase.RemovePatternWithMetrics(pattern1)
				require.NoError(t, err)

				err = dataBase.RemovePatternWithMetrics(pattern2)
				require.NoError(t, err)

				err = dataBase.RemovePatternWithMetrics(pattern3)
				require.NoError(t, err)
			}()

			matchedMetric1 := &moira.MatchedMetric{
				Patterns: []string{pattern1},
				Metric:   metric1,
			}
			matchedMetric3 := &moira.MatchedMetric{
				Patterns: []string{pattern2},
				Metric:   metric3,
			}

			err := dataBase.addPatterns(pattern1, pattern2, pattern3)
			require.NoError(t, err)

			err = dataBase.SaveMetrics([]*moira.MatchedMetric{
				matchedMetric1,
				matchedMetric3,
			})
			require.NoError(t, err)

			err = dataBase.AddPatternMetric(pattern1, metric2)
			require.NoError(t, err)

			err = dataBase.AddPatternMetric(pattern2, metric4)
			require.NoError(t, err)

			err = dataBase.AddPatternMetric(pattern3, metric5)
			require.NoError(t, err)

			count, err := dataBase.CleanupOutdatedPatternMetrics()
			require.NoError(t, err)
			require.Equal(t, int64(3), count)

			pattern1Metrics, err := dataBase.GetPatternMetrics(pattern1)
			require.NoError(t, err)
			require.ElementsMatch(t, pattern1Metrics, []string{metric1})

			pattern2Metrics, err := dataBase.GetPatternMetrics(pattern2)
			require.NoError(t, err)
			require.ElementsMatch(t, pattern2Metrics, []string{metric3})

			pattern3Metrics, err := dataBase.GetPatternMetrics(pattern3)
			require.NoError(t, err)
			require.ElementsMatch(t, pattern3Metrics, []string{})
		})
	})
}

func TestGetNonExistentPatternMetrics(t *testing.T) {
	logger, _ := logging.ConfigureLog("stdout", "warn", "test", true)
	dataBase := NewTestDatabase(logger)
	dataBase.Flush()

	defer dataBase.Flush()

	const (
		pattern1 = "pattern1"
		pattern2 = "pattern2"
		pattern3 = "pattern3"

		metric1 = "metric1"
		metric2 = "metric2"
		metric3 = "metric3"
		metric4 = "metric4"
		metric5 = "metric5"
	)

	t.Run("Test get non existent pattern metrics", func(t *testing.T) {
		t.Run("Without non existent metrics", func(t *testing.T) {
			defer func() {
				err := dataBase.RemovePatternWithMetrics(pattern1)
				require.NoError(t, err)

				err = dataBase.RemovePatternWithMetrics(pattern2)
				require.NoError(t, err)

				err = dataBase.RemovePatternWithMetrics(pattern3)
				require.NoError(t, err)
			}()

			matchedMetric1 := &moira.MatchedMetric{
				Patterns: []string{pattern1},
				Metric:   metric1,
			}
			matchedMetric2 := &moira.MatchedMetric{
				Patterns: []string{pattern1},
				Metric:   metric2,
			}
			matchedMetric3 := &moira.MatchedMetric{
				Patterns: []string{pattern2},
				Metric:   metric3,
			}
			matchedMetric4 := &moira.MatchedMetric{
				Patterns: []string{pattern2},
				Metric:   metric4,
			}
			matchedMetric5 := &moira.MatchedMetric{
				Patterns: []string{pattern3},
				Metric:   metric5,
			}

			err := dataBase.addPatterns(pattern1, pattern2, pattern3)
			require.NoError(t, err)

			err = dataBase.SaveMetrics([]*moira.MatchedMetric{
				matchedMetric1,
				matchedMetric2,
				matchedMetric3,
				matchedMetric4,
				matchedMetric5,
			})
			require.NoError(t, err)

			pattern1Metrics, err := dataBase.getNonExistentPatternMetrics(pattern1)
			require.NoError(t, err)
			require.ElementsMatch(t, pattern1Metrics, []string{})

			pattern2Metrics, err := dataBase.getNonExistentPatternMetrics(pattern2)
			require.NoError(t, err)
			require.ElementsMatch(t, pattern2Metrics, []string{})

			pattern3Metrics, err := dataBase.getNonExistentPatternMetrics(pattern3)
			require.NoError(t, err)
			require.ElementsMatch(t, pattern3Metrics, []string{})
		})

		t.Run("With outdated metrics", func(t *testing.T) {
			defer func() {
				err := dataBase.RemovePatternWithMetrics(pattern1)
				require.NoError(t, err)

				err = dataBase.RemovePatternWithMetrics(pattern2)
				require.NoError(t, err)

				err = dataBase.RemovePatternWithMetrics(pattern3)
				require.NoError(t, err)
			}()

			matchedMetric1 := &moira.MatchedMetric{
				Patterns: []string{pattern1},
				Metric:   metric1,
			}
			matchedMetric3 := &moira.MatchedMetric{
				Patterns: []string{pattern2},
				Metric:   metric3,
			}

			err := dataBase.addPatterns(pattern1, pattern2, pattern3)
			require.NoError(t, err)

			err = dataBase.SaveMetrics([]*moira.MatchedMetric{
				matchedMetric1,
				matchedMetric3,
			})
			require.NoError(t, err)

			err = dataBase.AddPatternMetric(pattern1, metric2)
			require.NoError(t, err)

			err = dataBase.AddPatternMetric(pattern2, metric4)
			require.NoError(t, err)

			err = dataBase.AddPatternMetric(pattern3, metric5)
			require.NoError(t, err)

			pattern1Metrics, err := dataBase.getNonExistentPatternMetrics(pattern1)
			require.NoError(t, err)
			require.ElementsMatch(t, pattern1Metrics, []string{metric2})

			pattern2Metrics, err := dataBase.getNonExistentPatternMetrics(pattern2)
			require.NoError(t, err)
			require.ElementsMatch(t, pattern2Metrics, []string{metric4})

			pattern3Metrics, err := dataBase.getNonExistentPatternMetrics(pattern3)
			require.NoError(t, err)
			require.ElementsMatch(t, pattern3Metrics, []string{metric5})
		})
	})
}

func TestCleanupAbandonedRetention(t *testing.T) {
	logger, _ := logging.ConfigureLog("stdout", "warn", "test", true)
	dataBase := NewTestDatabase(logger)
	dataBase.Flush()

	defer dataBase.Flush()

	t.Run("Given 2 metrics", func(t *testing.T) {
		const (
			metric1 = "my.test.super.metric"
			metric2 = "my.test.super.metric2"
		)

		tsOlder := time.Now().UTC().Add(-80 * time.Second).Unix()
		tsNow := time.Now().UTC().Unix()
		metric1Value := &moira.MatchedMetric{
			Metric:             metric1,
			Retention:          10,
			RetentionTimestamp: tsOlder,
			Timestamp:          tsOlder,
		}
		metric2Value := &moira.MatchedMetric{
			Metric:             metric2,
			Retention:          10,
			RetentionTimestamp: tsOlder,
			Timestamp:          tsOlder,
		}

		err := dataBase.SaveMetrics([]*moira.MatchedMetric{metric1Value})
		require.NoError(t, err)

		err = dataBase.SaveMetrics([]*moira.MatchedMetric{metric2Value})
		require.NoError(t, err)

		actualValues, err := dataBase.GetMetricsValues([]string{metric1, metric2}, 0, tsNow)
		require.NoError(t, err)
		require.Equal(t, map[string][]*moira.MetricValue{
			metric1: {
				&moira.MetricValue{
					RetentionTimestamp: tsOlder,
					Timestamp:          tsOlder,
				},
			},
			metric2: {
				&moira.MetricValue{
					RetentionTimestamp: tsOlder,
					Timestamp:          tsOlder,
				},
			},
		}, actualValues)

		t.Run("When clean up retentions was called with existent retention and non-existent metric-data in database", func(t *testing.T) {
			client := *dataBase.client

			client.Del(dataBase.context, metricDataKey(metric1))

			actualValues, err = dataBase.GetMetricsValues([]string{metric1, metric2}, 0, tsNow)
			require.NoError(t, err)
			require.Equal(t, map[string][]*moira.MetricValue{
				metric1: {},
				metric2: {
					&moira.MetricValue{
						RetentionTimestamp: tsOlder,
						Timestamp:          tsOlder,
					},
				},
			}, actualValues)

			err = dataBase.CleanUpAbandonedRetentions()
			require.NoError(t, err)

			t.Run("metric1 retention key shouldn't be and metric2 retention key should be in database", func(t *testing.T) {
				isMetric1RetentionExists := client.Exists(dataBase.context, metricRetentionKey(metric1)).Val() == 1
				require.False(t, isMetric1RetentionExists)

				isMetric2RetentionExists := client.Exists(dataBase.context, metricRetentionKey(metric2)).Val() == 1
				require.True(t, isMetric2RetentionExists)
			})
		})
	})
}

func TestRemoveMetricsByPrefix(t *testing.T) {
	logger, _ := logging.ConfigureLog("stdout", "info", "test", true)
	dataBase := NewTestDatabase(logger)
	dataBase.Flush()

	defer dataBase.Flush()

	client := *dataBase.client

	const pattern = "my.test.*.metric*"

	t.Run("Given metrics with pattern my.test.*", func(t *testing.T) {
		for i := 1; i <= 10; i++ {
			err := dataBase.SaveMetrics(
				[]*moira.MatchedMetric{
					{
						Patterns:           []string{pattern},
						Metric:             fmt.Sprintf("my.test.super.metric%d", i),
						Retention:          10,
						RetentionTimestamp: 10,
						Timestamp:          5,
						Value:              1,
					},
				})
			require.NoError(t, err)
		}

		for i := 1; i <= 10; i++ {
			err := dataBase.SaveMetrics(
				[]*moira.MatchedMetric{
					{
						Patterns:           []string{pattern},
						Metric:             fmt.Sprintf("my.test.mega.metric%d", i),
						Retention:          10,
						RetentionTimestamp: 10,
						Timestamp:          5,
						Value:              1,
					},
				})
			require.NoError(t, err)
		}

		result := client.Keys(dataBase.context, "moira-metric-data:my.test*").Val()
		require.Len(t, result, 20)
		result = client.Keys(dataBase.context, "moira-metric-retention:my.test*").Val()
		require.Len(t, result, 20)

		patternMetricsCount := client.SCard(dataBase.context, "moira-pattern-metrics:my.test.*.metric*").Val()
		require.Equal(t, int64(20), patternMetricsCount)

		t.Run("When remove metrics by prefix my.test.super. was called", func(t *testing.T) {
			err := dataBase.RemoveMetricsByPrefix("my.test.super.")
			require.NoError(t, err)

			t.Run("No metric data for metrics with this prefix should not exist", func(t *testing.T) {
				result = client.Keys(dataBase.context, "moira-metric-data:my.test*").Val()
				require.Len(t, result, 10)
				result = client.Keys(dataBase.context, "moira-metric-retention:my.test*").Val()
				require.Len(t, result, 10)
				result = client.Keys(dataBase.context, "moira-metric-data:my.test.mega.*").Val()
				require.Len(t, result, 10)
				result = client.Keys(dataBase.context, "moira-metric-retention:my.test.mega.*").Val()
				require.Len(t, result, 10)

				patternMetricsCount := client.SCard(dataBase.context, "moira-pattern-metrics:my.test.*.metric*").Val()
				require.Equal(t, int64(10), patternMetricsCount)
			})
		})
	})
}

func TestRemoveAllMetrics(t *testing.T) {
	logger, _ := logging.ConfigureLog("stdout", "info", "test", true)
	dataBase := NewTestDatabase(logger)
	dataBase.Flush()

	defer dataBase.Flush()

	client := *dataBase.client

	const pattern = "my.test.*.metric*"

	t.Run("Given metrics with pattern my.test.*", func(t *testing.T) {
		for i := 1; i <= 10; i++ {
			err := dataBase.SaveMetrics(
				[]*moira.MatchedMetric{
					{
						Patterns:           []string{pattern},
						Metric:             fmt.Sprintf("my.test.super.metric%d", i),
						Retention:          10,
						RetentionTimestamp: 10,
						Timestamp:          5,
						Value:              1,
					},
				})
			require.NoError(t, err)
		}

		for i := 1; i <= 10; i++ {
			err := dataBase.SaveMetrics(
				[]*moira.MatchedMetric{
					{
						Patterns:           []string{pattern},
						Metric:             fmt.Sprintf("my.test.mega.metric%d", i),
						Retention:          10,
						RetentionTimestamp: 10,
						Timestamp:          5,
						Value:              1,
					},
				})
			require.NoError(t, err)
		}

		result := client.Keys(dataBase.context, "moira-metric-data:my.test*").Val()
		require.Len(t, result, 20)
		result = client.Keys(dataBase.context, "moira-metric-retention:my.test*").Val()
		require.Len(t, result, 20)

		patternMetricsCount := client.SCard(dataBase.context, "moira-pattern-metrics:my.test.*.metric*").Val()
		require.Equal(t, int64(20), patternMetricsCount)

		t.Run("When remove all metrics was called", func(t *testing.T) {
			err := dataBase.RemoveAllMetrics()
			require.NoError(t, err)

			t.Run("No metric data should not exist", func(t *testing.T) {
				result = client.Keys(dataBase.context, "moira-metric-data:*").Val()
				require.Empty(t, result)
				result = client.Keys(dataBase.context, "moira-metric-retention:*").Val()
				require.Empty(t, result)
				result = client.Keys(dataBase.context, "moira-pattern-metrics*").Val()
				require.Empty(t, result)
			})
		})
	})
}

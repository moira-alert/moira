package notifier

import (
	"errors"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/gofrs/uuid"
	"github.com/moira-alert/moira"
	logging "github.com/moira-alert/moira/logging/zerolog_adapter"
	metricSource "github.com/moira-alert/moira/metric_source"
	"github.com/moira-alert/moira/metric_source/local"
	mockMetricSource "github.com/moira-alert/moira/mock/metric_source"
	"github.com/moira-alert/moira/plotting"
	. "github.com/smartystreets/goconvey/convey"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// generateTestMetricsData generates metricsData map for tests.
func generateTestMetricsData() map[string][]metricSource.MetricData {
	metricData1 := metricSource.MetricData{
		Name:      "MetricName",
		StartTime: 0,
		StepTime:  10,
		StopTime:  100,
		Values:    []float64{12, 34, 23, 45, 76, 64, 32, 13, 34, 130, 70},
	}
	metricData2 := metricSource.MetricData{
		Name:      "CategoryCounterType.MetricName",
		StartTime: 0,
		StepTime:  10,
		StopTime:  100,
		Values:    []float64{math.NaN(), 15, 32, math.NaN(), 54, 20, 43, 56, 2, 79, 76},
	}
	metricData3 := metricSource.MetricData{
		Name:      "CategoryCounterName.CategoryCounterType.MetricName",
		StartTime: 0,
		StepTime:  10,
		StopTime:  100,
		Values:    []float64{11, 23, 45, math.NaN(), 45, math.NaN(), 32, 65, 78, 76, 74},
	}
	metricData4 := metricSource.MetricData{
		Name:      "CategoryName.CategoryCounterName.CategoryCounterType.MetricName",
		StartTime: 0,
		StepTime:  10,
		StopTime:  100,
		Values:    []float64{11, 23, 10, 9, 17, 10, 25, 12, 10, 15, 30},
	}

	result := make(map[string][]metricSource.MetricData)

	result["t1"] = []metricSource.MetricData{metricData1}
	result["t2"] = []metricSource.MetricData{metricData2}
	result["t3"] = []metricSource.MetricData{metricData3}
	result["t4"] = []metricSource.MetricData{metricData4}

	return result
}

func TestResolveMetricsWindow(t *testing.T) {
	testLaunchTime := time.Now().UTC()
	logger, _ := logging.GetLogger("Notifier")
	emptyEventsPackage := NotificationPackage{}
	triggerJustCreatedEvents := NotificationPackage{
		Events: []moira.NotificationEvent{
			{Timestamp: testLaunchTime.Unix()},
		},
	}
	realtimeTriggerEvents := NotificationPackage{
		Events: []moira.NotificationEvent{
			{Timestamp: testLaunchTime.Add(-time.Minute).Unix()},
			{Timestamp: testLaunchTime.Unix()},
		},
	}
	oldTriggerEvents := NotificationPackage{
		Events: []moira.NotificationEvent{
			{Timestamp: testLaunchTime.Add(-720 * time.Hour).Unix()},
			{Timestamp: testLaunchTime.Add(-360 * time.Hour).Unix()},
		},
	}
	localTrigger := moira.TriggerData{ID: "redisTrigger", IsRemote: false}
	remoteTrigger := moira.TriggerData{ID: "remoteTrigger", IsRemote: true}
	timeRange := time.Unix(int64(defaultTimeRange.Seconds()), 0).Unix()
	timeShift := time.Unix(int64(defaultTimeShift.Seconds()), 0).Unix()

	var pkg NotificationPackage

	var pkgs []NotificationPackage

	var trigger moira.TriggerData

	Convey("LOCAL TRIGGER | Resolve trigger metrics window", t, func() {
		trigger = localTrigger

		Convey("Window is realtime: use shifted window to fetch actual data from redis", func() {
			pkgs = []NotificationPackage{triggerJustCreatedEvents, realtimeTriggerEvents}
			for _, pkg := range pkgs {
				_, expectedTo, err := pkg.GetWindow()
				expectedTo = roundToRetention(expectedTo)

				So(err, ShouldBeNil)

				from, to := resolveMetricsWindow(logger, trigger, pkg)
				So(from, ShouldEqual, expectedTo-timeRange+timeShift)
				So(to, ShouldEqual, expectedTo+timeShift)
			}
		})
		Convey("Window is not realtime: force realtime window", func() {
			pkg = oldTriggerEvents
			_, _, err := pkg.GetWindow()
			So(err, ShouldBeNil)

			from, to := resolveMetricsWindow(logger, trigger, pkg)
			So(from, ShouldEqual, roundToRetention(testLaunchTime.Add(-defaultTimeRange).UTC().Unix()))
			So(to, ShouldEqual, roundToRetention(testLaunchTime.UTC().Unix()))
		})
	})
	Convey("REMOTE TRIGGER | Resolve remote trigger metrics window", t, func() {
		trigger = remoteTrigger

		Convey("Window is wide: use package window to fetch limited historical data from graphite", func() {
			pkg = oldTriggerEvents
			expectedFrom, expectedTo, err := pkg.GetWindow()
			expectedFrom = roundToRetention(expectedFrom)
			expectedTo = roundToRetention(expectedTo)

			So(err, ShouldBeNil)

			from, to := resolveMetricsWindow(logger, trigger, pkg)
			So(from, ShouldEqual, expectedFrom)
			So(to, ShouldEqual, expectedTo)
		})
		Convey("Window is not wide: use shifted window to fetch extended historical data from graphite", func() {
			pkgs = []NotificationPackage{triggerJustCreatedEvents, realtimeTriggerEvents}
			for _, pkg := range pkgs {
				_, expectedTo, err := pkg.GetWindow()
				expectedTo = roundToRetention(expectedTo)

				So(err, ShouldBeNil)

				from, to := resolveMetricsWindow(logger, trigger, pkg)
				So(from, ShouldEqual, expectedTo-timeRange+timeShift)
				So(to, ShouldEqual, expectedTo+timeShift)
			}
		})
	})
	Convey("ANY TRIGGER | Zero time range, force default time range", t, func() {
		allTriggers := []moira.TriggerData{localTrigger, remoteTrigger}
		for _, trigger := range allTriggers {
			pkg := emptyEventsPackage
			from, to := resolveMetricsWindow(logger, trigger, pkg)
			expectedFrom := roundToRetention(testLaunchTime.Add(-defaultTimeRange).Unix())
			expectedTo := roundToRetention(testLaunchTime.Unix())
			_, _, err := pkg.GetWindow()
			So(err, ShouldResemble, fmt.Errorf("not enough data to resolve package window"))
			So(from, ShouldEqual, expectedFrom)
			So(to, ShouldEqual, expectedTo)
		}
	})
}

// TestGetMetricDataToShow tests to limited metricsData returns only necessary metricsData.
func TestGetMetricDataToShow(t *testing.T) {
	givenSeries := map[string][]metricSource.MetricData{
		"t1": {
			*metricSource.MakeMetricData("metricPrefix.metricName1", []float64{1}, 1, 1),
			*metricSource.MakeMetricData("metricPrefix.metricName2", []float64{2}, 2, 2),
			*metricSource.MakeMetricData("metricPrefix.metricName3", []float64{3}, 3, 3),
		},
	}

	Convey("Limit series by non-empty whitelist", t, func() {
		Convey("MetricsData has necessary series", func() {
			metricsWhiteList := []string{"metricPrefix.metricName1", "metricPrefix.metricName2"}
			metricsData := getMetricDataToShow(givenSeries, metricsWhiteList)
			So(len(metricsData["t1"]), ShouldEqual, len(metricsWhiteList))
			So(metricsData["t1"][0].Name, ShouldEqual, metricsWhiteList[0])
			So(metricsData["t1"][1].Name, ShouldEqual, metricsWhiteList[1])
		})
		Convey("MetricsData has no necessary series", func() {
			metricsWhiteList := []string{"metricPrefix.metricName4"}
			metricsData := getMetricDataToShow(givenSeries, metricsWhiteList)
			So(len(metricsData["t1"]), ShouldEqual, 0)
		})
		Convey("MetricsData has necessary series and alone metrics target", func() {
			metricsWhiteList := []string{"metricPrefix.metricName1", "metricPrefix.metricName2"}
			givenSeries["t2"] = []metricSource.MetricData{
				*metricSource.MakeMetricData("metricPrefix.metricName4", []float64{1}, 1, 1),
			}
			metricsData := getMetricDataToShow(givenSeries, metricsWhiteList)
			So(len(metricsData["t1"]), ShouldEqual, 2)
			So(len(metricsData["t2"]), ShouldEqual, 1)
		})
	})
	Convey("Limit series by an empty whitelist", t, func() {
		metricsWhiteList := make([]string, 0)

		metricsData := getMetricDataToShow(givenSeries, metricsWhiteList)
		for metricDataInd := range metricsData["t1"] {
			So(metricsData["t1"][metricDataInd].Name, ShouldEqual, givenSeries["t1"][metricDataInd].Name)
		}

		So(len(metricsData), ShouldEqual, len(givenSeries))
	})
}

func TestFetchAvailableSeries(t *testing.T) {
	const (
		target = "testTarget"
		from   = 17
		to     = 67
	)

	Convey("Run fetchAvailableSeries", t, func() {
		mockController := gomock.NewController(t)
		defer mockController.Finish()

		source := mockMetricSource.NewMockMetricSource(mockController)
		result := mockMetricSource.NewMockFetchResult(mockController)

		Convey("without errors", func() {
			gomock.InOrder(
				source.EXPECT().Fetch("testTarget", int64(17), int64(67), true).Return(result, nil).Times(1),
				result.EXPECT().GetMetricsData().Return(nil).Times(1),
			)

			_, err := fetchAvailableSeries(source, target, from, to)
			So(err, ShouldBeNil)
		})

		Convey("with error ErrEvaluateTargetFailedWithPanic", func() {
			var err error = local.ErrEvaluateTargetFailedWithPanic{}

			gomock.InOrder(
				source.EXPECT().Fetch("testTarget", int64(17), int64(67), true).Return(nil, err).Times(1),
				source.EXPECT().Fetch("testTarget", int64(17), int64(67), false).Return(result, nil).Times(1),
				result.EXPECT().GetMetricsData().Return(nil).Times(1),
			)

			_, err = fetchAvailableSeries(source, target, from, to)
			So(err, ShouldBeNil)
		})

		Convey("with error ErrEvaluateTargetFailedWithPanic and error again", func() {
			var err error = local.ErrEvaluateTargetFailedWithPanic{}

			secondErr := errors.New("test error")
			gomock.InOrder(
				source.EXPECT().Fetch("testTarget", int64(17), int64(67), true).Return(nil, err).Times(1),
				source.EXPECT().Fetch("testTarget", int64(17), int64(67), false).Return(nil, secondErr).Times(1),
			)

			_, err = fetchAvailableSeries(source, target, from, to)
			So(err, ShouldNotBeNil)
		})

		Convey("with unknown error", func() {
			err := errors.New("test error")
			gomock.InOrder(
				source.EXPECT().Fetch("testTarget", int64(17), int64(67), true).Return(nil, err).Times(1),
			)

			_, err = fetchAvailableSeries(source, target, from, to)
			So(err, ShouldNotBeNil)
		})
	})
}

func TestResolvePlottingPalette(t *testing.T) {
	tests := []struct {
		name                string
		subscriptionPalette []string
		instancePalette     []string
		expected            []string
	}{
		{
			name:                "subscription palette overrides instance config",
			subscriptionPalette: []string{"ff0000"},
			instancePalette:     []string{"00ff00"},
			expected:            []string{"ff0000"},
		},
		{
			name:            "empty subscription palette falls back to global palette",
			instancePalette: []string{"00ff00"},
			expected:        []string{"00ff00"},
		},
		{
			name:     "empty palettes fall back to theme default",
			expected: nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(
				t,
				test.expected,
				resolvePlottingPalette(test.subscriptionPalette, test.instancePalette),
			)
		})
	}
}

func TestBuildTriggerPlots(t *testing.T) {
	Convey("Run buildTriggerPlots", t, func() {
		triggerID := uuid.Must(uuid.NewV4()).String()
		trigger := moira.Trigger{ID: triggerID}
		plotTemplate, _ := plotting.GetPlotTemplate("", location)

		Convey("without errors", func() {
			testMetricsData := generateTestMetricsData()
			result, err := buildTriggerPlots(&trigger, testMetricsData, plotTemplate)
			So(len(result), ShouldResemble, 4)
			So(err, ShouldBeNil)
		})
	})
}

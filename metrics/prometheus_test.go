package metrics

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/model"
	"github.com/stretchr/testify/require"
)

func TestGetPrometheusMetricName(t *testing.T) {
	tests := []struct {
		name string
		path []string
		want string
	}{
		{
			name: "valid segments remain unchanged",
			path: []string{"notifier", "Contact_123", "sends_ok"},
			want: "notifier_Contact_123_sends_ok",
		},
		{
			name: "colon remains unchanged",
			path: []string{"a:b"},
			want: "a:b",
		},
		{
			name: "hyphens",
			path: []string{"notifier", "dc3-oss-fe-01", "sends_ok"},
			want: "notifier_dc3_oss_fe_01_sends_ok",
		},
		{
			name: "dots and spaces",
			path: []string{"notifier.test", "contact type", "sends_ok"},
			want: "notifier_test_contact_type_sends_ok",
		},
		{
			name: "unicode",
			path: []string{"notifier", "café", "世界"},
			want: "notifier_caf____",
		},
		{
			name: "consecutive invalid characters",
			path: []string{"a-./ b"},
			want: "a____b",
		},
		{
			name: "leading digit remains unchanged",
			path: []string{"123", "sends_ok"},
			want: "123_sends_ok",
		},
		{
			name: "empty segment",
			path: []string{"notifier", "", "sends_ok"},
			want: "notifier__sends_ok",
		},
		{
			name: "empty path",
			path: []string{},
			want: "",
		},
		{
			name: "nil path",
			path: nil,
			want: "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.want, getPrometheusMetricName(test.path))
		})
	}
}

func TestPrometheusRegistryAdapterSanitizesMetricNames(t *testing.T) {
	// Strict validation rejects names accepted by the UTF-8 default.
	// The global is deprecated, but client_golang still reads it when it validates names.
	validationScheme := model.NameValidationScheme      //nolint:staticcheck
	model.NameValidationScheme = model.LegacyValidation //nolint:staticcheck

	t.Cleanup(func() {
		model.NameValidationScheme = validationScheme //nolint:staticcheck
	})

	tests := []struct {
		name      string
		newMetric func(*PrometheusRegistryAdapter, ...string)
	}{
		{
			name: "meter",
			newMetric: func(adapter *PrometheusRegistryAdapter, path ...string) {
				adapter.NewMeter(path...)
			},
		},
		{
			name: "timer",
			newMetric: func(adapter *PrometheusRegistryAdapter, path ...string) {
				adapter.NewTimer(path...)
			},
		},
		{
			name: "counter",
			newMetric: func(adapter *PrometheusRegistryAdapter, path ...string) {
				adapter.NewCounter(path...)
			},
		},
		{
			name: "histogram",
			newMetric: func(adapter *PrometheusRegistryAdapter, path ...string) {
				adapter.NewHistogram(path...)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			registry := prometheus.NewRegistry()
			adapter := NewPrometheusRegistryAdapter(registry, "notifier")

			require.NotPanics(t, func() {
				test.newMetric(adapter, "dc3-oss-fe-01", "sends_ok")
			})

			metricFamilies, err := registry.Gather()
			require.NoError(t, err)
			require.Len(t, metricFamilies, 1)
			require.Equal(t, "moira_notifier_dc3_oss_fe_01_sends_ok", metricFamilies[0].GetName())
		})
	}
}

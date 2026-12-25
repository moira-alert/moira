package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"

	"github.com/moira-alert/moira"
	"github.com/moira-alert/moira/cmd"

	"github.com/moira-alert/moira/api"

	. "github.com/smartystreets/goconvey/convey"
)

func TestGrafanaSourceSettings(t *testing.T) {
	var conf config

	err := yaml.Unmarshal([]byte(`
local:
  grafana_url: https://grafana.example.com/local
  grafana_datasource_id: graphite-local
graphite_remote:
  - cluster_id: default
    grafana_url: https://grafana.example.com/graphite
    grafana_datasource_id: "42"
prometheus_remote:
  - cluster_id: default
    grafana_url: https://grafana.example.com/prometheus
    grafana_datasource_id: prometheus-prod
  - cluster_id: staging
`), &conf)
	require.NoError(t, err)

	settings := conf.Web.getSettings(true, conf.Remotes, conf.Redis, conf.Local, conf.HolidayCalendar.Enabled)
	clustersByKey := make(map[moira.ClusterKey]api.MetricSourceCluster, len(settings.MetricSourceClusters))

	for _, cluster := range settings.MetricSourceClusters {
		key := moira.MakeClusterKey(cluster.TriggerSource, cluster.ClusterId)
		clustersByKey[key] = cluster
	}

	expected := []api.MetricSourceCluster{
		{
			TriggerSource:       moira.GraphiteLocal,
			ClusterId:           moira.DefaultCluster,
			GrafanaUrl:          "https://grafana.example.com/local",
			GrafanaDatasourceId: "graphite-local",
		},
		{
			TriggerSource:       moira.GraphiteRemote,
			ClusterId:           moira.DefaultCluster,
			GrafanaUrl:          "https://grafana.example.com/graphite",
			GrafanaDatasourceId: "42",
		},
		{
			TriggerSource:       moira.PrometheusRemote,
			ClusterId:           moira.DefaultCluster,
			GrafanaUrl:          "https://grafana.example.com/prometheus",
			GrafanaDatasourceId: "prometheus-prod",
		},
		{
			TriggerSource: moira.PrometheusRemote,
			ClusterId:     "staging",
		},
	}
	require.Len(t, settings.MetricSourceClusters, len(expected))

	for _, cluster := range expected {
		key := moira.MakeClusterKey(cluster.TriggerSource, cluster.ClusterId)

		t.Run(key.String(), func(t *testing.T) {
			require.Contains(t, clustersByKey, key)
			actual := clustersByKey[key]
			require.Equal(t, cluster.GrafanaUrl, actual.GrafanaUrl)
			require.Equal(t, cluster.GrafanaDatasourceId, actual.GrafanaDatasourceId)
		})
	}
}

func Test_apiConfig_getSettings(t *testing.T) {
	t.Run("Settings successfully filled", func(t *testing.T) {
		metricTTLs := map[moira.ClusterKey]time.Duration{
			moira.MakeClusterKey(moira.GraphiteLocal, moira.DefaultCluster): time.Hour,
			moira.DefaultGraphiteRemoteCluster:                              24 * time.Hour,
		}

		webConfig := &webConfig{
			AllowedExtraAdminContactTypes: []string{"selfstate"},
			ContactsTemplate: []webContact{
				{
					ContactType: "test",
				},
			},
		}

		apiConf := apiConfig{
			Listen:     "0000",
			EnableCORS: true,
		}

		expectedResult := &api.Config{
			EnableCORS: true,
			Listen:     "0000",
			MetricsTTL: metricTTLs,
			Flags:      api.FeatureFlags{IsReadonlyEnabled: true},
			Authorization: api.Authorization{
				AdminList: make(map[string]struct{}),
				AllowedContactTypes: map[string]struct{}{
					"test": {},
				},
				AllowedExtraAdminContactTypes: map[string]struct{}{
					"selfstate": {},
				},
				LimitedChangeTriggerOwners: make(map[string]struct{}),
			},
			Limits: api.LimitsConfig{
				Team: api.TeamLimits{
					MaxNameSize:        api.DefaultTeamNameMaxSize,
					MaxDescriptionSize: api.DefaultTeamDescriptionMaxSize,
					MaxMetadataSize:    api.DefaultTeamMetadataMaxSize,
				},
			},
		}

		plottingPalette := []string{"ff0000", "00ff00"}
		expectedResult.PlottingPalette = plottingPalette

		result := apiConf.getSettings(
			metricTTLs,
			api.FeatureFlags{IsReadonlyEnabled: true},
			webConfig,
			plottingPalette,
		)
		require.Equal(t, expectedResult, result)
	})
}

func Test_webConfig_getFeatureFlags(t *testing.T) {
	Convey("Flags successfully filled", t, func() {
		webConf := webConfig{
			FeatureFlags: featureFlags{
				IsPlottingDefaultOn:              true,
				IsPlottingAvailable:              true,
				IsSubscriptionToAllTagsAvailable: true,
			},
		}

		expectedResult := api.FeatureFlags{
			IsPlottingDefaultOn:              true,
			IsPlottingAvailable:              true,
			IsSubscriptionToAllTagsAvailable: true,
		}

		result := webConf.getFeatureFlags(false)
		So(result, ShouldResemble, expectedResult)
	})
}

func Test_webConfig_getDefault(t *testing.T) {
	Convey("Flags successfully filled", t, func() {
		expectedResult := config{
			Redis: cmd.RedisConfig{
				Addrs:           "localhost:6379",
				MetricsTTL:      "1h",
				MaxRetries:      3,
				MaxRedirects:    3,
				DialTimeout:     "500ms",
				ReadTimeout:     "3s",
				WriteTimeout:    "3s",
				PoolTimeout:     "4s",
				PoolSize:        0,
				PoolSizePerProc: 5,
			},
			Logger: cmd.LoggerConfig{
				LogFile:         "stdout",
				LogLevel:        "info",
				LogPrettyFormat: false,
			},
			API: apiConfig{
				Listen:     ":8081",
				EnableCORS: false,
				Limits: LimitsConfig{
					Pager: PagerLimits{
						TTL: api.DefaultTriggerPagerTTL,
					},
					Trigger: TriggerLimitsConfig{
						MaxNameSize: api.DefaultTriggerNameMaxSize,
					},
					Team: TeamLimitsConfig{
						MaxNameSize:        api.DefaultTeamNameMaxSize,
						MaxDescriptionSize: api.DefaultTeamDescriptionMaxSize,
					},
					Contact: ContactLimits{
						TestNotificationWaitTime: 10 * time.Second,
					},
				},
			},
			Web: webConfig{
				RemoteAllowed: false,
				FeatureFlags: featureFlags{
					IsPlottingDefaultOn:              true,
					IsPlottingAvailable:              true,
					IsSubscriptionToAllTagsAvailable: true,
				},
			},
			Telemetry: cmd.TelemetryConfig{
				Listen: ":8091",
				Graphite: cmd.GraphiteConfig{
					Enabled:      false,
					RuntimeStats: false,
					URI:          "localhost:2003",
					Prefix:       "DevOps.Moira",
					Interval:     "60s",
				},
				Pprof: cmd.ProfilerConfig{Enabled: false},
			},
			Remotes: cmd.RemotesConfig{},
			NotificationHistory: cmd.NotificationHistoryConfig{
				NotificationHistoryTTL: "48h",
			},
		}

		result := getDefault()
		So(result, ShouldResemble, expectedResult)
	})
}

func Test_webConfig_getSettings(t *testing.T) {
	metricSourceClustersDefault := []api.MetricSourceCluster{{
		TriggerSource: moira.GraphiteLocal,
		ClusterId:     moira.DefaultCluster,
		ClusterName:   "Graphite Local",
	}}
	localDefault := cmd.LocalConfig{}
	remotesDefault := cmd.RemotesConfig{}
	redisDefault := cmd.RedisConfig{}

	Convey("Empty config, fill it", t, func() {
		config := webConfig{}

		settings := config.getSettings(true, remotesDefault, redisDefault, localDefault, false)
		So(settings, ShouldResemble, &api.WebConfig{
			RemoteAllowed:        true,
			Contacts:             []api.WebContact{},
			MetricSourceClusters: metricSourceClustersDefault,
		})
	})

	Convey("Default config, fill it", t, func() {
		config := getDefault()

		settings := config.Web.getSettings(true, remotesDefault, redisDefault, config.Local, config.HolidayCalendar.Enabled)
		So(settings, ShouldResemble, &api.WebConfig{
			RemoteAllowed: true,
			Contacts:      []api.WebContact{},
			FeatureFlags: api.FeatureFlags{
				IsPlottingDefaultOn:              true,
				IsPlottingAvailable:              true,
				IsSubscriptionToAllTagsAvailable: true,
			},
			MetricSourceClusters: metricSourceClustersDefault,
		})
	})

	Convey("Not empty config, fill it", t, func() {
		config := webConfig{
			SupportEmail:  "lalal@mail.la",
			RemoteAllowed: false,
			ContactsTemplate: []webContact{
				{
					ContactType:     "slack",
					ContactLabel:    "label",
					LogoURI:         "/test/test.svg",
					ValidationRegex: "t(\\d+)",
					Placeholder:     "",
					Help:            "help",
				},
			},
			FeatureFlags: featureFlags{
				IsPlottingDefaultOn:              true,
				IsPlottingAvailable:              true,
				IsSubscriptionToAllTagsAvailable: true,
				IsReadonlyEnabled:                false,
			},
			Sentry: sentryConfig{
				DSN:      "test dsn",
				Platform: "dev",
			},
		}

		settings := config.getSettings(true, remotesDefault, redisDefault, localDefault, false)
		So(settings, ShouldResemble, &api.WebConfig{
			SupportEmail:  "lalal@mail.la",
			RemoteAllowed: true,
			Contacts: []api.WebContact{
				{
					ContactType:     "slack",
					ContactLabel:    "label",
					LogoURI:         "/test/test.svg",
					ValidationRegex: "t(\\d+)",
					Help:            "help",
				},
			},
			FeatureFlags: api.FeatureFlags{
				IsPlottingDefaultOn:              true,
				IsPlottingAvailable:              true,
				IsSubscriptionToAllTagsAvailable: true,
				IsReadonlyEnabled:                false,
			},
			Sentry: api.Sentry{
				DSN:      "test dsn",
				Platform: "dev",
			},
			MetricSourceClusters: metricSourceClustersDefault,
		})
	})

	Convey("Empty config, non default cluster list", t, func() {
		config := webConfig{}
		remotes := cmd.RemotesConfig{
			Graphite: []cmd.GraphiteRemoteConfig{{
				RemoteCommonConfig: cmd.RemoteCommonConfig{
					ClusterId:   "default",
					ClusterName: "Graphite Remote 123",
				},
			}},
			Prometheus: []cmd.PrometheusRemoteConfig{{
				RemoteCommonConfig: cmd.RemoteCommonConfig{
					ClusterId:   "default",
					ClusterName: "Prometheus Remote 888",
				},
			}},
		}

		settings := config.getSettings(true, remotes, redisDefault, localDefault, false)
		So(settings, ShouldResemble, &api.WebConfig{
			RemoteAllowed: true,
			Contacts:      []api.WebContact{},
			MetricSourceClusters: []api.MetricSourceCluster{
				{
					TriggerSource: moira.GraphiteLocal,
					ClusterId:     moira.DefaultCluster,
					ClusterName:   "Graphite Local",
				},
				{
					TriggerSource: moira.GraphiteRemote,
					ClusterId:     moira.DefaultCluster,
					ClusterName:   "Graphite Remote 123",
				},
				{
					TriggerSource: moira.PrometheusRemote,
					ClusterId:     moira.DefaultCluster,
					ClusterName:   "Prometheus Remote 888",
				},
			},
		})
	})
}

func Test_webConfig_getCelebrationMode(t *testing.T) {
	Convey("Available celebration mode, should return mode", t, func() {
		celebrationMode := getCelebrationMode("new_year")
		So(celebrationMode, ShouldEqual, api.CelebrationMode("new_year"))
	})

	Convey("Not available celebration mode, should return empty string", t, func() {
		celebrationMode := getCelebrationMode("blablabla")
		So(celebrationMode, ShouldEqual, "")
	})
}

func Test_webConfig_validate(t *testing.T) {
	Convey("With empty web config", t, func() {
		config := webConfig{}

		err := config.validate()
		So(err, ShouldBeNil)
	})

	Convey("With invalid contact template pattern", t, func() {
		config := webConfig{
			ContactsTemplate: []webContact{
				{
					ValidationRegex: "**",
				},
			},
		}

		err := config.validate()
		So(err, ShouldNotBeNil)
	})

	Convey("With valid contact template pattern", t, func() {
		config := webConfig{
			ContactsTemplate: []webContact{
				{
					ValidationRegex: ".*",
				},
			},
		}

		err := config.validate()
		So(err, ShouldBeNil)
	})
}

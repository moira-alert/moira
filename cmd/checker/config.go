package main

import (
	"runtime"
	"strings"
	"time"

	"github.com/moira-alert/moira"
	"github.com/moira-alert/moira/checker"
	"github.com/moira-alert/moira/cmd"
	"github.com/xiam/to"
)

type config struct {
	HolidayCalendar cmd.HolidayCalendarConfig `yaml:"holiday_calendar,omitempty"`
	Redis           cmd.RedisConfig           `yaml:"redis"`
	Logger          cmd.LoggerConfig          `yaml:"log"`
	Checker         checkerConfig             `yaml:"checker"`
	Telemetry       cmd.TelemetryConfig       `yaml:"telemetry"`
	Local           localCheckConfig          `yaml:"local"`
	Remotes         cmd.RemotesConfig         `yaml:",inline"`
}

type triggerLogConfig struct {
	ID    string `yaml:"id"`
	Level string `yaml:"level"`
}

type triggersLogConfig struct {
	TriggersToLevel []triggerLogConfig `yaml:"triggers"`
}

type localCheckConfig struct {
	CheckInterval     string `yaml:"check_interval"`
	MaxParallelChecks int    `yaml:"max_parallel_checks"`
}

type checkerConfig struct {
	// Delay between trigger checks, scheduled due to metric events
	MetricEventTriggerCheckInterval string `yaml:"metric_event_trigger_check_interval"`
	// Period for every trigger to cancel forced check (earlier than 'NoDataCheckInterval') if no metrics were received
	StopCheckingInterval string `yaml:"stop_checking_interval"`
	// Max period to perform lazy triggers re-check. Note: lazy triggers are triggers which has no subscription for it. Moira will check its state less frequently.
	// Delay for check lazy trigger is random between LazyTriggersCheckInterval/2 and LazyTriggersCheckInterval.
	LazyTriggersCheckInterval string `yaml:"lazy_triggers_check_interval"`
	// Specify log level by entities
	SetLogLevel triggersLogConfig `yaml:"set_log_level"`
	// Metric event pop operation batch size
	MetricEventPopBatchSize int `yaml:"metric_event_pop_batch_size"`
	// Metric event pop operation delay
	MetricEventPopDelay string `yaml:"metric_event_pop_delay"`
	// Duration of check that is considered critical and must be logged
	CriticalTimeOfCheck string `yaml:"critical_time_of_check"`
	// Number of triggers to substitute from local to remote source
	SourceSubstitutionCount int `yaml:"source_substitution_count"`
	// Source cluster key for substitution (e.g. "graphite_local.default")
	SourceSubstitutionClusterKey string `yaml:"source_substitution_cluster_key"`
	// Target cluster key for substitution (e.g. "graphite_remote.prod")
	SourceSubstitutionTargetClusterKey string `yaml:"source_substitution_target_cluster_key"`
}

func handleParallelChecks(parallelChecks *int) bool {
	if parallelChecks != nil && *parallelChecks == 0 {
		*parallelChecks = runtime.NumCPU()
		return true
	}

	return false
}

func (config *config) getSettings(logger moira.Logger) *checker.Config {
	logTriggersToLevel := make(map[string]string)
	for _, v := range config.Checker.SetLogLevel.TriggersToLevel {
		logTriggersToLevel[v.ID] = v.Level
	}

	logger.Info().
		Int("number_of_triggers", len(logTriggersToLevel)).
		Msg("Found dynamic log rules in config for some triggers")

	sourceCheckConfigs := make(map[moira.ClusterKey]checker.SourceCheckConfig)

	localCheckConfig := checker.SourceCheckConfig{
		CheckInterval:     to.Duration(config.Local.CheckInterval),
		MaxParallelChecks: config.Local.MaxParallelChecks,
	}
	if handleParallelChecks(&localCheckConfig.MaxParallelChecks) {
		logger.Info().
			Int("number_of_cpu", localCheckConfig.MaxParallelChecks).
			String("trigger_source", moira.GraphiteLocal.String()).
			String("cluster_id", "default").
			Msg("MaxParallelChecks is not configured, set it to the number of CPU")
	}

	sourceCheckConfigs[moira.DefaultLocalCluster] = localCheckConfig

	for _, remote := range config.Remotes.Graphite {
		checkConfig := checker.SourceCheckConfig{
			CheckInterval:     to.Duration(remote.CheckInterval),
			MaxParallelChecks: remote.MaxParallelChecks,
		}
		if handleParallelChecks(&checkConfig.MaxParallelChecks) {
			logger.Info().
				Int("number_of_cpu", checkConfig.MaxParallelChecks).
				String("trigger_source", moira.GraphiteRemote.String()).
				String("cluster_id", remote.ClusterId.String()).
				Msg("MaxParallelChecks is not configured, set it to the number of CPU")
		}

		sourceCheckConfigs[moira.MakeClusterKey(moira.GraphiteRemote, remote.ClusterId)] = checkConfig
	}

	for _, remote := range config.Remotes.Prometheus {
		checkConfig := checker.SourceCheckConfig{
			CheckInterval:     to.Duration(remote.CheckInterval),
			MaxParallelChecks: remote.MaxParallelChecks,
		}
		if handleParallelChecks(&checkConfig.MaxParallelChecks) {
			logger.Info().
				Int("number_of_cpu", checkConfig.MaxParallelChecks).
				String("trigger_source", moira.PrometheusRemote.String()).
				String("cluster_id", remote.ClusterId.String()).
				Msg("MaxParallelChecks is not configured, set it to the number of CPU")
		}

		sourceCheckConfigs[moira.MakeClusterKey(moira.PrometheusRemote, remote.ClusterId)] = checkConfig
	}

	var substitutionConfig *checker.SourceSubstitutionConfig

	if config.Checker.SourceSubstitutionCount > 0 && config.Checker.SourceSubstitutionTargetClusterKey != "" && config.Checker.SourceSubstitutionClusterKey != "" {
		sourceParts := strings.SplitN(config.Checker.SourceSubstitutionClusterKey, ".", 2)
		targetParts := strings.SplitN(config.Checker.SourceSubstitutionTargetClusterKey, ".", 2)

		if len(sourceParts) == 2 && len(targetParts) == 2 {
			substitutionConfig = &checker.SourceSubstitutionConfig{
				Count:            config.Checker.SourceSubstitutionCount,
				ClusterKey:       moira.MakeClusterKey(moira.TriggerSource(sourceParts[0]), moira.ClusterId(sourceParts[1])),
				TargetClusterKey: moira.MakeClusterKey(moira.TriggerSource(targetParts[0]), moira.ClusterId(targetParts[1])),
			}
		}
	}

	return &checker.Config{
		SourceCheckConfigs:              sourceCheckConfigs,
		LazyTriggersCheckInterval:       to.Duration(config.Checker.LazyTriggersCheckInterval),
		StopCheckingIntervalSeconds:     int64(to.Duration(config.Checker.StopCheckingInterval).Seconds()),
		LogTriggersToLevel:              logTriggersToLevel,
		MetricEventPopBatchSize:         int64(config.Checker.MetricEventPopBatchSize),
		MetricEventPopDelay:             to.Duration(config.Checker.MetricEventPopDelay),
		CriticalTimeOfCheck:             to.Duration(config.Checker.CriticalTimeOfCheck),
		MetricEventTriggerCheckInterval: to.Duration(config.Checker.MetricEventTriggerCheckInterval),
		SourceSubstitution:              substitutionConfig,
	}
}

func getDefault() config {
	return config{
		Redis: cmd.DefaultRedisConfig(),
		Logger: cmd.LoggerConfig{
			LogFile:         "stdout",
			LogLevel:        "info",
			LogPrettyFormat: false,
		},
		Checker: checkerConfig{
			LazyTriggersCheckInterval:       "10m",
			StopCheckingInterval:            "30s",
			CriticalTimeOfCheck:             "1h",
			MetricEventTriggerCheckInterval: "30s",
		},
		Telemetry: cmd.TelemetryConfig{
			Listen: ":8092",
			Graphite: cmd.GraphiteConfig{
				Enabled:      false,
				RuntimeStats: false,
				URI:          "localhost:2003",
				Prefix:       "DevOps.Moira",
				Interval:     "60s",
			},
			Otel: cmd.OtelConfig{
				Enabled:      false,
				Insecure:     true,
				PushInterval: time.Minute,
			},
			Prometheus: cmd.PrometheusConfig{
				Enabled: false,
			},
			Pprof: cmd.ProfilerConfig{Enabled: false},
		},
		Local: localCheckConfig{
			CheckInterval: "60s",
		},
		Remotes: cmd.RemotesConfig{},
	}
}

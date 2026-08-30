package observability

import (
	"github.com/prometheus/client_golang/prometheus"
)

// Metrics holds every collector the platform exports.
type Metrics struct {
	registry *prometheus.Registry

	HTTPRequestsTotal      *prometheus.CounterVec
	HTTPRequestDuration    *prometheus.HistogramVec
	ReadingsAcceptedTotal  *prometheus.CounterVec
	ReadingsRejectedTotal  *prometheus.CounterVec
	RawUploadBytes         prometheus.Histogram
	CompactionRunsTotal    *prometheus.CounterVec
	CompactionDuration     prometheus.Histogram
	ShardBytesWritten      prometheus.Counter
	ShardReadingsWritten   prometheus.Counter
	RawObjectsCompacted    prometheus.Counter
	PartitionFreshnessSecs *prometheus.GaugeVec
	ScoresServedTotal      *prometheus.CounterVec
	ModelVersionInfo       *prometheus.GaugeVec
}

// NewMetrics registers every collector against a fresh registry.
func NewMetrics() *Metrics {
	registry := prometheus.NewRegistry()

	metrics := &Metrics{
		registry: registry,
		HTTPRequestsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "pitstop",
			Name:      "http_requests_total",
			Help:      "Total HTTP requests handled, by route and status class.",
		}, []string{"route", "method", "status"}),
		HTTPRequestDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "pitstop",
			Name:      "http_request_duration_seconds",
			Help:      "How long each HTTP request took.",
			Buckets:   prometheus.DefBuckets,
		}, []string{"route", "method"}),
		ReadingsAcceptedTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "pitstop",
			Name:      "readings_accepted_total",
			Help:      "Readings written to the raw landing zone, by device.",
		}, []string{"device"}),
		ReadingsRejectedTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "pitstop",
			Name:      "readings_rejected_total",
			Help:      "Readings refused at ingest, by reason.",
		}, []string{"reason"}),
		RawUploadBytes: prometheus.NewHistogram(prometheus.HistogramOpts{
			Namespace: "pitstop",
			Name:      "raw_upload_bytes",
			Help:      "Compressed size of each raw upload written to the lake.",
			Buckets:   prometheus.ExponentialBuckets(1024, 4, 10),
		}),
		CompactionRunsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "pitstop",
			Name:      "compaction_runs_total",
			Help:      "Compaction passes, by outcome.",
		}, []string{"outcome"}),
		CompactionDuration: prometheus.NewHistogram(prometheus.HistogramOpts{
			Namespace: "pitstop",
			Name:      "compaction_duration_seconds",
			Help:      "How long a full compaction pass took.",
			Buckets:   prometheus.ExponentialBuckets(0.1, 3, 10),
		}),
		ShardBytesWritten: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "pitstop",
			Name:      "shard_bytes_written_total",
			Help:      "Bytes written as compacted Parquet shards.",
		}),
		ShardReadingsWritten: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "pitstop",
			Name:      "shard_readings_written_total",
			Help:      "Readings written into compacted shards.",
		}),
		RawObjectsCompacted: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "pitstop",
			Name:      "raw_objects_compacted_total",
			Help:      "Raw uploads folded into shards and removed.",
		}),
		PartitionFreshnessSecs: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: "pitstop",
			Name:      "partition_freshness_seconds",
			Help:      "Age of the newest shard in a partition, the metric the freshness objective is set on.",
		}, []string{"partition"}),
		ScoresServedTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "pitstop",
			Name:      "scores_served_total",
			Help:      "Health scores served, by component.",
		}, []string{"component"}),
		ModelVersionInfo: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: "pitstop",
			Name:      "model_version_info",
			Help:      "Set to one for the model version the scorer currently serves.",
		}, []string{"version"}),
	}

	registry.MustRegister(
		metrics.HTTPRequestsTotal,
		metrics.HTTPRequestDuration,
		metrics.ReadingsAcceptedTotal,
		metrics.ReadingsRejectedTotal,
		metrics.RawUploadBytes,
		metrics.CompactionRunsTotal,
		metrics.CompactionDuration,
		metrics.ShardBytesWritten,
		metrics.ShardReadingsWritten,
		metrics.RawObjectsCompacted,
		metrics.PartitionFreshnessSecs,
		metrics.ScoresServedTotal,
		metrics.ModelVersionInfo,
	)

	return metrics
}

// Registry exposes the registry so a service can mount the scrape endpoint.
func (metrics *Metrics) Registry() *prometheus.Registry {
	return metrics.registry
}

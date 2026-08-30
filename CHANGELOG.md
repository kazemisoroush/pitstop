# Changelog

Every notable change to this platform, newest first. Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Added

- Ingest gateway accepting telemetry batches and maintenance events, with API key authentication, a body size cap, structured request logging and Prometheus metrics.
- Compactor folding raw uploads into content addressed Parquet shards, idempotent across retries and safe against in-flight uploads.
- Model registry with lineage, publication and promotion, and validation that refuses an unservable model.
- Scorer serving remaining useful life per component from the promoted model, looking features up by name and refusing a model that asks for one it cannot compute.
- Fleet simulator with per component wear, failure events and reproducible seeding.
- `ecguard`, a CI gate that refuses a Ceph pool the declared cluster could not place or recover from.
- Capacity planner sizing the lake, the host count and the rebuild time for a fleet.
- Training job in Python producing a portable model Go evaluates with no inference library on either side.
- Shared feature contract fixture, asserted from both languages.
- Terraform for the storage cluster, Ansible for node preparation, Rook manifests with local and production overlays.
- Prometheus objectives and alerts, a Grafana dashboard, and a runbook every alert points into.
- End to end and durability suites that run against a real Ceph.

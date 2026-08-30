# Pitstop

A fleet telemetry lake that tells you which vehicle to bring in, and when, before it breaks on the road.

Sensors on a vehicle report ten times a second. Those readings land in Ceph as object storage, get folded into columnar shards, and a nightly job reads the whole history to learn what a part looks like in the weeks before it fails. The result is one sentence an operator can act on.

```
  unit fleet-0187   bearing    service_now   118 hours left
  unit fleet-0042   injector   watch         291 hours left
  unit fleet-0006   battery    healthy      1840 hours left
```

## What it actually does

```
  ┌──────────────┐
  │  vehicles    │  GPS, CAN, engine, vibration, 10 Hz
  └──────┬───────┘  simulated here, real devices behind the same API
         │  POST /v1/telemetry
         ▼
  ┌──────────────┐
  │   gateway    │  validates, compresses, lands one object per upload
  └──────┬───────┘
         │  raw/date=2026-08-30/device=fleet-0001/…ndjson.gz
         ▼
  ┌──────────────────────────────────────────────┐
  │  Ceph, through the S3 gateway                │
  │                                              │
  │   raw zone      millions of small objects    │
  │   shard zone    few large Parquet objects    │
  │   event zone    what was replaced, and why   │
  │   models        the portable artefact        │
  └──────┬───────────────────────────────────────┘
         │
    ┌────┴─────┐
    │compactor │  folds thousands of uploads into one shard
    └────┬─────┘  because a lake of small objects is a lake you cannot read
         │  shards/date=…/device=…/part-…parquet
         ▼
  ┌──────────────┐
  │  training    │  reads every shard, joins the maintenance history,
  │  (nightly)   │  learns hours-to-failure per component
  └──────┬───────┘
         │  models/<version>/model.json  +  models/current.json
         ▼
  ┌──────────────┐
  │   scorer     │  POST /v1/score → which parts, how long, act now or not
  └──────────────┘
```

## The point of the whole thing

Everything above exists so the nightly job can read the entire history quickly. That is the only reason the storage design matters, and it is where all the interesting decisions are.

```
  a naive lake                        this lake
  ─────────────────────────────       ────────────────────────────────
  one object per upload, forever      uploads folded into 128 MB shards
  100M objects in a bucket            80k objects in a bucket
  gzipped JSON                        Parquet with zstd, columnar
  training reads 40 TB                training reads 4 TB
  three copies of everything          replicas for hot, k=4 m=2 for cold
  a full table scan takes hours       it takes minutes
```

## Quick start

Needs Docker and Go. The stack runs a real single node Ceph, not an S3 stand-in.

```
make up          # ceph, gateway, compactor, scorer, simulator, prometheus, grafana
make logs        # watch it fill
make train       # train on what the simulator has produced, and promote the model
```

Then ask it something.

```
curl -s localhost:8083/v1/score \
  -H 'Authorization: Bearer local-development-key' \
  -H 'Content-Type: application/json' \
  -d @- <<'JSON' | jq
{"readings": [ ... 60 readings for one device ... ]}
JSON
```

Grafana is on `localhost:3000`, Prometheus on `localhost:9090`, the Ceph object gateway on `localhost:8000`.

```
make check       # lint, unit tests, and the placement guardrail
make e2e         # a batch becomes a shard becomes a score, on real Ceph
make chaos       # restart the storage layer under load, prove nothing accepted was lost
make down        # tear it all down
```

## The guardrail worth stealing

`cmd/ecguard` is a CI gate that refuses a Ceph pool the cluster cannot actually place.

Ceph validates an erasure code profile's arithmetic when you declare it, and validates whether the hardware can satisfy it only much later, when it tries to place real data. So `k=8 m=4` on eight hosts is accepted without complaint, and then every placement group sits in `creating+incomplete` forever with nothing in the logs saying you need four more machines.

```
$ make guard
=== production ===
topology: 8 hosts, 32 osds, 0 racks, 0 zones, 2 pools declared

POOL                SCHEME      DOMAIN  NEEDS  SURVIVES  RAW PER USABLE
telemetry/metadata  replica x3  host    3      2         3.00x
telemetry/data      ec k=4 m=2  host    6      2         1.50x

every declared pool can be placed and can recover from a loss
```

It refuses three things: a pool that cannot be placed at all, a pool with exactly enough domains and therefore nowhere to recover onto after one dies, and a two way replicated pool that cannot tell which copy is right. It warns about a pool with no room for maintenance, and about stripes wide enough to make recovery expensive on a shared fabric.

It earned its place immediately: the first time it ran it caught a bug in this repository's own local overlay, where a kustomize merge patch had left `erasureCoded` sitting beside `replicated` on the same pool.

## Repository shape

```
cmd/
  gateway/     ingest API for telemetry and maintenance events
  compactor/   small objects into large shards, on a loop
  scorer/      serves predictions from the promoted model
  simulator/   a fleet of vehicles that wear out and fail
  ecguard/     the CI gate above

internal/
  telemetry/     the domain: readings, batches, components, events
  objectstore/   the only place S3 is spoken, plus an in-memory twin
  lake/          the lake layout, and the raw and Parquet codecs
  ingest/        landing an upload
  compaction/    folding uploads into shards
  registry/      model versions, lineage, promotion
  scoring/       features and predictions
  fleet/         the simulator's physics and wear
  ecpolicy/      the placement validator and the manifest scanner
  httpapi/       router, middleware, server
  observability/ logging and metrics
  config/        every environment variable, read in one place

tools/
  training/    reads the lake, fits the model, publishes it
  planning/    sizes the lake and says what one dead disk costs

deploy/
  terraform/   the machines, the disks, the network
  ansible/     kernel, limits, jumbo frames, NVMe scheduler
  k8s/         Rook and the services, base plus local and production

observability/ Prometheus rules and objectives, Grafana dashboard
test/          end to end and durability suites, behind build tags
```

## Sizing a real fleet

```
$ make plan ARGS="--devices 50000 --retention-days 730 --data-chunks 4 --coding-chunks 2"

readings per day        43,200,000,000
compacted per day       1.8 TB
raw per day             2.7 TB  (k=4 m=2, 1.50x)

compacted retained      1,324.5 TB
raw retained            1,986.8 TB

disks needed            130
hosts, minimum          6
hosts, with headroom    8

one dead disk rebuilds  61.4 TB across the fabric
rebuild time            328 minutes at the given recovery bandwidth
```

That last pair is the number that matters. Recovery and the training job share the same network, so how fast the cluster heals is a decision about how long the expensive job stalls, not a setting you leave on its default.

## Honest limits

- The vehicles are simulated. Real devices speak the same API, and `internal/fleet` is the only thing that would be replaced.
- Prediction is a standardised ridge regression per component, exported as coefficients so Go can score without any Python at serving time. It is deliberately simple, and the interesting engineering is in the lake underneath it, not the model on top.
- The Terraform is validated in CI but has never been applied. Treat it as a description of the target, not a proven deployment.
- API keys are a shared secret, not a per device identity. See [SECURITY.md](SECURITY.md).

## Further reading

- [ARCHITECTURE.md](ARCHITECTURE.md), the decisions and why they went that way
- [RUNBOOK.md](RUNBOOK.md), what to do when an alert fires
- [CONTRIBUTING.md](CONTRIBUTING.md), how to work in this repository

# Runbook

Every alert in `observability/prometheus/rules.yaml` points at a heading here.

## Ingest is rejecting uploads

**Alert:** `IngestAvailabilityBelowObjective`

Devices buffer for a while and then drop readings. Dropped readings never come back, so this is the one worth being woken for.

```
1. which failure?
   sum by (status) (rate(pitstop_http_requests_total{route="POST /v1/telemetry"}[5m]))

   502   the object gateway is refusing writes    → step 2
   401   a device is using a key you rotated      → step 4
   422   devices are sending invalid readings     → step 5
   429   you are being rate limited upstream      → capacity, not correctness

2. is Ceph healthy?
   kubectl -n rook-ceph exec deploy/rook-ceph-tools -- ceph -s

   HEALTH_ERR with "full osd"        → step 3
   HEALTH_WARN with "pgs inactive"   → a pool cannot place. run: make guard
   HEALTH_WARN with "slow ops"       → a disk is dying. find it:
                                        ceph osd perf | sort -k2 -n | tail

3. a full OSD stops all writes to every pool that touches it
   ceph osd df | sort -k17 -n | tail
   raise the ratio only to buy time, never as the fix:
   ceph osd set-full-ratio 0.96
   then delete or expire, or add capacity

4. keys are in the gateway-api-keys secret. rotating means adding the new
   key first, moving devices, then removing the old one. never both at once.

5. 422 means the batch failed validation. the response body names the reason.
   a fleet wide spike is usually a firmware change, not a platform fault.
```

## Compaction has fallen behind

**Alerts:** `ShardFreshnessBehind`, `RawObjectBacklogGrowing`, `CompactionFailing`

Ingest is fine. Training is reading stale history, and the raw zone is growing without bound.

```
1. how far behind, and is it growing?
   sum(rate(pitstop_readings_accepted_total[30m]))        arriving
   sum(rate(pitstop_shard_readings_written_total[30m]))   being folded

   arriving > folded, sustained → the compactor cannot keep up

2. is it failing or just slow?
   increase(pitstop_compaction_runs_total{outcome="failed"}[1h])

   failing → kubectl -n pitstop logs deploy/compactor --tail 100
             usually a permission problem on the bucket, or a raw object
             that will not decode. the failing key is in the log line.

   slow    → each pass reads every eligible raw object. shorten the window:
             PITSTOP_COMPACTOR_LOOKBACK=6h
             and let it catch up before putting it back.

3. still behind after that
   the single compactor instance is the ceiling. partitions are independent,
   so the fix is to shard by device hash across replicas. that is not built,
   and this alert is what would justify building it.

4. never do this
   do not delete raw objects by hand to make the backlog go away. they have
   not been folded into a shard yet, so deleting them loses the readings.
```

## The scorer has no model

**Alert:** `NoModelPromoted`

Every scoring request is returning 503. Ingest and storage are unaffected, so this is a ticket, not a page.

```
1. is there a promoted version at all?
   curl -s localhost:8083/v1/model
   aws s3 cp s3://pitstop/models/current.json -    (or the rook toolbox)

   no pointer  → training has never succeeded. step 2
   a pointer   → the model failed validation on load. step 3

2. why did training not produce one?
   kubectl -n pitstop logs job/training-<id>

   "training skipped: only N labelled windows"
      the lake has telemetry but not enough maintenance events. a window
      is only labelled if a failure was recorded after it. no failures
      recorded means no labels means nothing to learn from.

3. the pointer names a version the scorer will not serve
   the scorer refuses a model that is ragged, omits a component, has a
   zero standard deviation, or asks for a feature it cannot compute.
   the reason is in the log line. roll back:

   promote the previous version rather than debugging in production:
   python tools/training/train.py  is not the tool for this. write the
   pointer directly to the last known good version.

4. the scorer keeps serving the old model when a refresh fails, on purpose.
   a failed refresh is never worse than the version already loaded.
```

## Recovery is starving the training job

No alert fires for this. It shows up as the training job missing its window while Ceph reports itself healthy.

```
1. is the cluster recovering?
   ceph -s | grep -E "recovery|backfill"

2. what is it costing?
   compare the training job's read throughput before and during.
   a k=4 m=2 pool reads four chunks to rebuild one, so a single dead
   8 TB disk moves roughly 32 TB across the fabric.

3. the lever
   ceph config set osd osd_mclock_profile high_client_ops

   heals slower, leaves bandwidth for clients. the trade is real: a pool
   sitting degraded for six hours instead of forty minutes is a pool that
   spends six hours one failure away from data loss. make that choice
   deliberately, and put it back afterwards:

   ceph config set osd osd_mclock_profile balanced

4. the structural fix, if this keeps happening
   separate the cluster network from the public network so recovery and
   client reads stop sharing a wire. deploy/k8s sets network.provider to
   host for exactly this reason, but the two networks still need to be
   different physical interfaces to help.
```

## A pool will not go active

Not an alert. This is what you hit the day you change a pool.

```
   ceph -s
   pgs: 100.000% pgs not active
        128 creating+incomplete

   ceph pg <id> query | grep -A3 '"up"'

   count the entries. fewer than k+m means CRUSH could not find enough
   distinct failure domains. the cluster has fewer hosts than the profile
   needs, and no log line anywhere says so.

   make guard  would have caught this before the merge.
```

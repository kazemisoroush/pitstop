# Architecture

## The shape of the problem

A fleet of vehicles produces a small amount of data very often. A training job consumes a very large amount of data all at once. Those two access patterns want opposite things from storage, and every decision below comes from holding them apart.

```
  ingest                              training
  ──────────────────────────────      ──────────────────────────────
  50,000 writers                      1 reader
  small writes, constant              enormous sequential reads
  latency matters                     bandwidth matters
  must never lose an accepted byte    can retry the whole thing
  arrives forever                     runs once a night
```

## The zones

```
  raw/date=YYYY-MM-DD/device=<id>/<timestamp>-<token>.ndjson.gz
      one object per upload. gzipped newline delimited JSON.
      lives for hours. replicated pool, because writes are small
      and latency is what devices feel.

  shards/date=YYYY-MM-DD/device=<id>/part-<timestamp>-<digest>.parquet
      one object per compaction group. Parquet with zstd.
      lives for years. erasure coded, because this is where the
      petabytes are and reads are large and sequential.

  events/date=YYYY-MM-DD/device=<id>/<timestamp>-<token>.ndjson.gz
      what was replaced and why. tiny, and it is the only source
      of labels, so it is the most valuable data in the lake.

  models/<version>/model.json
  models/current.json
      the portable artefact and the pointer to the live one.
```

Partitioning by date then device means a training job that wants one month reads exactly one month, and a job that wants one vehicle's history reads exactly that vehicle.

## Decisions

### 1. Two zones with a compactor between them, not one zone

A lake with one object per upload reaches a hundred million objects in weeks. Ceph does not fall over at that count, but the bucket index does get slow, a full listing becomes a job in itself, and a training run that opens a hundred million objects spends all its time on request overhead rather than on bytes.

The compactor folds thousands of uploads into one shard of a hundred and twenty eight megabytes. It runs on a loop, it never touches an upload younger than a minute, and it deletes the sources only after the shard is durable.

**Rejected:** writing Parquet directly at ingest. A device uploads a few hundred readings at a time, which makes a Parquet file with no compression advantage and a lot of footer overhead. Columnar formats pay off across many rows, not few.

### 2. Shard keys are content addressed, so a retried pass overwrites

A compaction pass that writes a shard and then crashes before deleting its sources would, on the next pass, fold the same readings into a second shard. The lake would quietly hold every reading twice, and the model would train on duplicates.

The shard key contains a digest of the sorted list of raw keys folded into it. Re-running the same pass computes the same key and overwrites the same object. Idempotency without a manifest, a database, or a lock.

**Rejected:** a transaction log or a manifest object. Both need their own consistency story, and the digest gets the same property for free.

### 3. The model is coefficients in JSON, not a pickle

Training happens in Python because that is where the tooling is. Serving happens in Go because that is where the request path is. Passing a pickled scikit-learn object between them would mean running Python in the serving path and pinning library versions across two languages forever.

So training exports a standardised linear model: feature names, means, standard deviations, coefficients, an intercept, and a ceiling. Go reads that and evaluates it with arithmetic. There is no inference library on either side.

The scorer looks features up **by name**, not by position, and refuses a model that asks for a feature it cannot compute. A reordered feature list cannot silently produce wrong predictions.

**Rejected:** ONNX. It solves this properly and would be right for a model with real depth. For a linear model it is a large dependency and a serialisation format standing between two things that could just agree on a number.

### 4. One shared feature contract, tested from both sides

The one thing that can silently break a two language machine learning system is the training features and the serving features drifting apart. Nothing errors. The predictions just get worse.

`testdata/feature_contract.json` holds a window of readings and the exact features they produce. The Go test asserts its extractor reproduces the file. The Python test asserts the same. Either side drifting fails its own test, in its own language, on the pull request that caused it.

### 5. Erasure coding for shards, replication for everything else

```
                    scheme        raw per usable   why
  raw zone          replica x3    3.00x            small writes, low latency,
                                                   short lived, small total
  shard zone        ec k=4 m=2    1.50x            where the petabytes are,
                                                   reads are large, writes
                                                   happen once
  metadata pools    replica x3    3.00x            tiny, latency critical
```

At three petabytes usable the difference between those two schemes is four and a half petabytes of NVMe.

`k=4 m=2` and not something wider: a wider stripe saves more space but reads `k` chunks to rebuild one, so `k=8 m=4` puts twice the recovery traffic on the same fabric the training job is using. The saving stops being worth it long before the recovery cost does.

### 6. Placement is validated in CI, not discovered in production

See `internal/ecpolicy` and `cmd/ecguard`. Ceph accepts a profile it cannot place and fails silently at placement time. The gate reads the rendered manifests, counts the failure domains the cluster actually declares, and refuses the pull request.

The rule is `k + m + 1` domains at a minimum, not `k + m`, because a pool with exactly enough hosts has nowhere to recover onto when one dies.

### 7. Object storage is an interface with two implementations

`objectstore.Store` is the only place the S3 API is spoken. `S3Store` talks to the Ceph object gateway. `MemoryStore` is a working in-process twin, so every test of ingest, compaction and the registry runs against real behaviour with no container, in milliseconds. The generated mock exists for the cases that need to assert on calls rather than on outcomes.

### 8. Every environment variable is read in one place

`internal/config` reads and parses everything at startup, collects every failure, and reports them together. A service with three bad settings tells you about all three on the first run, rather than one per restart.

## Known ceilings

- **Objects are held in memory.** `Put` takes a byte slice and a shard is built entirely in memory before it is written. At a hundred and twenty eight megabytes per shard that is fine. It would need to become a streaming multipart upload before shards got much larger.
- **The compactor is a single instance.** Partitions are independent, so it would shard by device hash across replicas without any coordination, but that is not built.
- **Training reads the whole lookback window on one machine.** That is the honest limit of a single process, and it is the point where this would become a distributed job.
- **The gateway trusts the timestamp a device reports.** A device with a broken clock writes into the wrong partition. Real fleets need clock validation at the edge.

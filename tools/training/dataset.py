"""Turns shards and maintenance history into supervised training windows."""

from __future__ import annotations

import gzip
import io
import json
from dataclasses import dataclass, field
from datetime import UTC, datetime, timedelta

import numpy
import pyarrow.parquet
from features import FEATURE_NAMES, extract_features
from object_store import ObjectStore

SIGNAL_COLUMNS: tuple[str, ...] = (
    "vibration_rms",
    "coolant_celsius",
    "oil_pressure_kpa",
    "battery_voltage",
    "fuel_rate_lph",
    "engine_rpm",
    "speed_kph",
    "ambient_celsius",
    "odometer_km",
)

SHARD_PREFIX = "shards/"
EVENT_PREFIX = "events/"


class NotEnoughDataError(RuntimeError):
    """Raised when the lake holds too little labelled history to train on."""


@dataclass
class TrainingSet:
    """Feature rows and remaining life labels, grouped by component."""

    features: numpy.ndarray
    labels: dict[str, numpy.ndarray]
    shard_keys: list[str] = field(default_factory=list)
    device_identifiers: list[str] = field(default_factory=list)
    reading_count: int = 0


def _read_shard(store: ObjectStore, key: str) -> dict[str, numpy.ndarray]:
    table = pyarrow.parquet.read_table(io.BytesIO(store.read_object(key)))
    columns = {name: table.column(name).to_numpy(zero_copy_only=False) for name in SIGNAL_COLUMNS}
    columns["recorded_at"] = table.column("recorded_at").to_numpy(zero_copy_only=False)
    columns["device_identifier"] = table.column("device_identifier").to_numpy(zero_copy_only=False)
    return columns


def _read_events(store: ObjectStore, key: str) -> list[dict[str, object]]:
    with gzip.open(io.BytesIO(store.read_object(key)), "rt", encoding="utf-8") as handle:
        return [json.loads(line) for line in handle if line.strip()]


def _failure_times(store: ObjectStore) -> dict[tuple[str, str], list[datetime]]:
    failures: dict[tuple[str, str], list[datetime]] = {}

    for stored in store.list_objects(EVENT_PREFIX):
        for event in _read_events(store, stored.key):
            key = (str(event["device_identifier"]), str(event["component"]))
            occurred_at = datetime.fromisoformat(str(event["occurred_at"]).replace("Z", "+00:00"))
            failures.setdefault(key, []).append(occurred_at)

    for times in failures.values():
        times.sort()

    return failures


def _next_failure_hours(failures: list[datetime], moment: datetime) -> float | None:
    for occurred_at in failures:
        if occurred_at > moment:
            return (occurred_at - moment).total_seconds() / 3600.0
    return None


def build_training_set(
    store: ObjectStore,
    components: tuple[str, ...],
    window_size: int,
    window_stride: int,
    lookback_days: int,
) -> TrainingSet:
    """Build feature rows and remaining life labels from the lake."""
    cutoff = datetime.now(UTC) - timedelta(days=lookback_days)
    failures = _failure_times(store)

    feature_rows: list[dict[str, float]] = []
    labels: dict[str, list[float]] = {component: [] for component in components}
    shard_keys: list[str] = []
    devices: set[str] = set()
    reading_count = 0

    for stored in store.list_objects(SHARD_PREFIX):
        columns = _read_shard(store, stored.key)
        recorded_at = columns["recorded_at"]
        if recorded_at.shape[0] < window_size:
            continue

        device_identifier = str(columns["device_identifier"][0])
        shard_keys.append(stored.key)
        devices.add(device_identifier)
        reading_count += int(recorded_at.shape[0])

        for start in range(0, recorded_at.shape[0] - window_size + 1, window_stride):
            end = start + window_size
            window_end_time = _as_datetime(recorded_at[end - 1])
            if window_end_time < cutoff:
                continue

            window = {name: columns[name][start:end] for name in SIGNAL_COLUMNS}
            row = extract_features(window)

            remaining = _remaining_life(failures, device_identifier, components, window_end_time)
            if remaining is None:
                continue

            feature_rows.append(row)
            for component in components:
                labels[component].append(remaining[component])

    if len(feature_rows) == 0:
        raise NotEnoughDataError("the lake holds no windows that are followed by a recorded failure")

    return TrainingSet(
        features=numpy.array([[row[name] for name in FEATURE_NAMES] for row in feature_rows], dtype=numpy.float64),
        labels={component: numpy.array(values, dtype=numpy.float64) for component, values in labels.items()},
        shard_keys=sorted(shard_keys),
        device_identifiers=sorted(devices),
        reading_count=reading_count,
    )


def _remaining_life(
    failures: dict[tuple[str, str], list[datetime]],
    device_identifier: str,
    components: tuple[str, ...],
    window_end_time: datetime,
) -> dict[str, float] | None:
    """Return hours to the next failure of every component, or None when any is unlabelled."""
    remaining: dict[str, float] = {}

    for component in components:
        hours = _next_failure_hours(failures.get((device_identifier, component), []), window_end_time)
        if hours is None:
            return None
        remaining[component] = hours

    return remaining


def _as_datetime(value: object) -> datetime:
    """Read one recorded timestamp back as a timezone aware datetime."""
    if isinstance(value, datetime):
        return value if value.tzinfo else value.replace(tzinfo=UTC)

    if isinstance(value, numpy.datetime64):
        milliseconds = int(value.astype("datetime64[ms]").astype(numpy.int64))
        return datetime.fromtimestamp(milliseconds / 1000, tz=UTC)

    raise TypeError(f"cannot read {type(value).__name__} as a timestamp")

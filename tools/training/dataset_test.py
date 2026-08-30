"""Tests for building supervised training windows out of the lake."""

from __future__ import annotations

import gzip
import io
import json
from datetime import UTC, datetime, timedelta

import numpy
import pyarrow
import pyarrow.parquet
import pytest
from dataset import NotEnoughDataError, build_training_set
from object_store import InMemoryObjectStore

COMPONENTS = ("bearing", "injector", "battery")


def _shard_bytes(device_identifier: str, start: datetime, reading_count: int) -> bytes:
    progress = numpy.linspace(0.0, 1.0, reading_count)
    table = pyarrow.table(
        {
            "device_identifier": [device_identifier] * reading_count,
            "recorded_at": [start + timedelta(seconds=index) for index in range(reading_count)],
            "engine_rpm": 1450 + progress * 150,
            "coolant_celsius": 86 + progress * 5,
            "oil_pressure_kpa": 410 - progress * 40,
            "vibration_rms": 0.3 + progress * 0.5,
            "battery_voltage": 13.9 - progress * 0.4,
            "fuel_rate_lph": 29 + progress * 3,
            "speed_kph": 88 + progress,
            "odometer_km": 418_233 + progress * 40,
            "ambient_celsius": 22 + progress,
        }
    )

    buffer = io.BytesIO()
    pyarrow.parquet.write_table(table, buffer)
    return buffer.getvalue()


def _event_bytes(device_identifier: str, component: str, occurred_at: datetime) -> bytes:
    payload = json.dumps(
        {
            "device_identifier": device_identifier,
            "component": component,
            "kind": "failure",
            "occurred_at": occurred_at.isoformat().replace("+00:00", "Z"),
            "odometer_km": 418_300.0,
        }
    )
    buffer = io.BytesIO()
    with gzip.open(buffer, "wt", encoding="utf-8") as handle:
        handle.write(payload + "\n")
    return buffer.getvalue()


def _lake_with_one_device(reading_count: int = 400) -> InMemoryObjectStore:
    store = InMemoryObjectStore()
    start = datetime.now(UTC) - timedelta(hours=2)

    store.write_object(
        "shards/date=2026-08-30/device=fleet-0001/part-a.parquet",
        _shard_bytes("fleet-0001", start, reading_count),
        "application/vnd.apache.parquet",
    )

    for component in COMPONENTS:
        store.write_object(
            f"events/date=2026-08-31/device=fleet-0001/{component}.ndjson.gz",
            _event_bytes("fleet-0001", component, start + timedelta(days=5)),
            "application/x-ndjson+gzip",
        )

    return store


def test_build_training_set_labels_every_window_with_hours_to_the_next_failure() -> None:
    # Arrange
    store = _lake_with_one_device()

    # Act
    training_set = build_training_set(store, COMPONENTS, window_size=60, window_stride=30, lookback_days=30)

    # Assert
    assert training_set.features.shape[0] > 0
    assert set(training_set.labels) == set(COMPONENTS)
    for component in COMPONENTS:
        assert training_set.labels[component].shape[0] == training_set.features.shape[0]
        assert numpy.all(training_set.labels[component] > 0)
    assert training_set.device_identifiers == ["fleet-0001"]
    assert training_set.reading_count == 400


def test_build_training_set_labels_shrink_as_the_failure_approaches() -> None:
    # Arrange
    store = _lake_with_one_device()

    # Act
    training_set = build_training_set(store, COMPONENTS, window_size=60, window_stride=30, lookback_days=30)
    bearing_labels = training_set.labels["bearing"]

    # Assert
    assert bearing_labels[-1] < bearing_labels[0]


def test_build_training_set_drops_windows_with_no_recorded_failure_after_them() -> None:
    # Arrange
    store = InMemoryObjectStore()
    start = datetime.now(UTC) - timedelta(hours=2)
    store.write_object(
        "shards/date=2026-08-30/device=fleet-0002/part-a.parquet",
        _shard_bytes("fleet-0002", start, 200),
        "application/vnd.apache.parquet",
    )

    # Act / Assert
    with pytest.raises(NotEnoughDataError):
        build_training_set(store, COMPONENTS, window_size=60, window_stride=30, lookback_days=30)


def test_build_training_set_ignores_shards_shorter_than_one_window() -> None:
    # Arrange
    store = _lake_with_one_device(reading_count=400)
    start = datetime.now(UTC) - timedelta(hours=1)
    store.write_object(
        "shards/date=2026-08-30/device=fleet-0001/part-tiny.parquet",
        _shard_bytes("fleet-0001", start, 10),
        "application/vnd.apache.parquet",
    )

    # Act
    training_set = build_training_set(store, COMPONENTS, window_size=60, window_stride=30, lookback_days=30)

    # Assert
    assert "shards/date=2026-08-30/device=fleet-0001/part-tiny.parquet" not in training_set.shard_keys
    assert training_set.reading_count == 400

"""Tests for the portable model and the ridge fit that produces it."""

from __future__ import annotations

import json
from datetime import UTC, datetime

import numpy
import pytest
from features import FEATURE_NAMES
from model import DegenerateFeatureError, fit_component_model, model_key, shard_digest, version_from_time


def _training_matrix(rows: int) -> tuple[numpy.ndarray, numpy.ndarray]:
    random = numpy.random.default_rng(20260830)
    features = random.normal(size=(rows, len(FEATURE_NAMES)))
    labels = 2000 - 900 * features[:, 0] + random.normal(scale=5, size=rows)
    return features, labels


def test_fit_component_model_recovers_the_signal_it_was_given() -> None:
    # Arrange
    features, labels = _training_matrix(600)

    # Act
    fitted, mean_absolute_error = fit_component_model("bearing", features, labels, ridge_penalty=1.0)

    # Assert
    assert fitted.component == "bearing"
    assert fitted.feature_names == list(FEATURE_NAMES)
    assert fitted.coefficients[0] < -500
    assert mean_absolute_error < 50


def test_fit_component_model_exports_arrays_of_equal_length() -> None:
    # Arrange
    features, labels = _training_matrix(300)

    # Act
    fitted, _ = fit_component_model("battery", features, labels, ridge_penalty=1.0)

    # Assert
    widths = {
        len(fitted.feature_names),
        len(fitted.feature_means),
        len(fitted.feature_standard_deviations),
        len(fitted.coefficients),
    }
    assert widths == {len(FEATURE_NAMES)}
    assert fitted.maximum_life_hours > 0


def test_fit_component_model_refuses_a_feature_that_never_varies() -> None:
    # Arrange
    features, labels = _training_matrix(200)
    features[:, 3] = 1.0

    # Act / Assert
    with pytest.raises(DegenerateFeatureError, match=FEATURE_NAMES[3]):
        fit_component_model("injector", features, labels, ridge_penalty=1.0)


def test_shard_digest_ignores_the_order_of_the_shards() -> None:
    # Arrange
    ascending = ["shards/a.parquet", "shards/b.parquet"]
    descending = list(reversed(ascending))

    # Act
    first = shard_digest(ascending)
    second = shard_digest(descending)

    # Assert
    assert first == second
    assert first != shard_digest(ascending[:1])


def test_version_and_key_name_the_model_after_the_moment_it_was_trained() -> None:
    # Arrange
    trained_at = datetime(2026, 8, 30, 3, 15, 0, tzinfo=UTC)

    # Act
    version = version_from_time(trained_at)

    # Assert
    assert version == "2026-08-30T03-15-00Z"
    assert model_key(version) == "models/2026-08-30T03-15-00Z/model.json"


def test_portable_model_serialises_the_keys_the_go_scorer_reads() -> None:
    # Arrange
    features, labels = _training_matrix(200)
    fitted, _ = fit_component_model("bearing", features, labels, ridge_penalty=1.0)

    # Act
    payload = json.loads(json.dumps(fitted.__dict__))

    # Assert
    assert set(payload) == {
        "component",
        "feature_names",
        "feature_means",
        "feature_standard_deviations",
        "coefficients",
        "intercept",
        "maximum_life_hours",
    }

"""Tests for feature extraction, including the contract shared with the Go scorer."""

from __future__ import annotations

import json
import pathlib

import numpy
import pytest
from features import FEATURE_NAMES, EmptyWindowError, extract_features

FEATURE_CONTRACT_PATH = pathlib.Path(__file__).resolve().parents[2] / "testdata" / "feature_contract.json"

SIGNAL_BY_COLUMN = {
    "vibration_rms": "vibration_rms",
    "coolant_celsius": "coolant_celsius",
    "oil_pressure_kpa": "oil_pressure_kpa",
    "battery_voltage": "battery_voltage",
    "fuel_rate_lph": "fuel_rate_lph",
    "engine_rpm": "engine_rpm",
    "speed_kph": "speed_kph",
    "ambient_celsius": "ambient_celsius",
    "odometer_km": "odometer_km",
}


def _window_from_readings(readings: list[dict[str, float]]) -> dict[str, numpy.ndarray]:
    return {
        column: numpy.array([float(reading[source]) for reading in readings], dtype=numpy.float64)
        for column, source in SIGNAL_BY_COLUMN.items()
    }


def test_extract_features_matches_the_go_scorer_exactly() -> None:
    # Arrange
    contract = json.loads(FEATURE_CONTRACT_PATH.read_text(encoding="utf-8"))
    window = _window_from_readings(contract["window"])

    # Act
    features = extract_features(window)

    # Assert
    assert set(features) == set(contract["features"])
    for name, expected in contract["features"].items():
        assert features[name] == pytest.approx(expected, abs=1e-9), name


def test_every_declared_feature_name_is_produced() -> None:
    # Arrange
    contract = json.loads(FEATURE_CONTRACT_PATH.read_text(encoding="utf-8"))
    window = _window_from_readings(contract["window"])

    # Act
    features = extract_features(window)

    # Assert
    assert set(FEATURE_NAMES) == set(features)


def test_extract_features_rejects_an_empty_window() -> None:
    # Arrange
    window = {column: numpy.array([], dtype=numpy.float64) for column in SIGNAL_BY_COLUMN}

    # Act / Assert
    with pytest.raises(EmptyWindowError):
        extract_features(window)


def test_slope_is_positive_for_a_rising_signal() -> None:
    # Arrange
    rising = numpy.linspace(0.2, 0.9, 20)
    window = {column: numpy.ones(20, dtype=numpy.float64) for column in SIGNAL_BY_COLUMN}
    window["vibration_rms"] = rising

    # Act
    features = extract_features(window)

    # Assert
    assert features["vibration_rms_slope"] > 0
    assert features["vibration_rms_max"] == pytest.approx(0.9)

"""Feature extraction, kept byte for byte in step with the Go extractor."""

from __future__ import annotations

import numpy

FEATURE_NAMES: tuple[str, ...] = (
    "vibration_rms_mean",
    "vibration_rms_max",
    "vibration_rms_slope",
    "coolant_celsius_mean",
    "coolant_celsius_max",
    "coolant_celsius_slope",
    "oil_pressure_kpa_mean",
    "oil_pressure_kpa_min",
    "oil_pressure_kpa_slope",
    "battery_voltage_mean",
    "battery_voltage_min",
    "battery_voltage_slope",
    "fuel_rate_lph_mean",
    "engine_rpm_mean",
    "speed_kph_mean",
    "ambient_celsius_mean",
    "odometer_km_last",
)


class EmptyWindowError(ValueError):
    """Raised when features are asked for with no readings."""


def _slope(values: numpy.ndarray) -> float:
    count = values.shape[0]
    if count < 2:
        return 0.0

    indices = numpy.arange(count, dtype=numpy.float64)
    index_delta = indices - indices.mean()
    denominator = float((index_delta * index_delta).sum())
    if denominator == 0:
        return 0.0

    return float((index_delta * (values - values.mean())).sum() / denominator)


def extract_features(window: dict[str, numpy.ndarray]) -> dict[str, float]:
    """Compute every feature the platform knows how to compute for one device window."""
    vibration = window["vibration_rms"]
    if vibration.shape[0] == 0:
        raise EmptyWindowError("scoring window carries no readings")

    coolant = window["coolant_celsius"]
    oil_pressure = window["oil_pressure_kpa"]
    battery_voltage = window["battery_voltage"]

    return {
        "vibration_rms_mean": float(vibration.mean()),
        "vibration_rms_max": float(vibration.max()),
        "vibration_rms_slope": _slope(vibration),
        "coolant_celsius_mean": float(coolant.mean()),
        "coolant_celsius_max": float(coolant.max()),
        "coolant_celsius_slope": _slope(coolant),
        "oil_pressure_kpa_mean": float(oil_pressure.mean()),
        "oil_pressure_kpa_min": float(oil_pressure.min()),
        "oil_pressure_kpa_slope": _slope(oil_pressure),
        "battery_voltage_mean": float(battery_voltage.mean()),
        "battery_voltage_min": float(battery_voltage.min()),
        "battery_voltage_slope": _slope(battery_voltage),
        "fuel_rate_lph_mean": float(window["fuel_rate_lph"].mean()),
        "engine_rpm_mean": float(window["engine_rpm"].mean()),
        "speed_kph_mean": float(window["speed_kph"].mean()),
        "ambient_celsius_mean": float(window["ambient_celsius"].mean()),
        "odometer_km_last": float(window["odometer_km"][-1]),
    }


def feature_matrix(feature_rows: list[dict[str, float]]) -> numpy.ndarray:
    """Stack feature dictionaries into a matrix in the canonical feature order."""
    return numpy.array([[row[name] for name in FEATURE_NAMES] for row in feature_rows], dtype=numpy.float64)

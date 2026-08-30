"""Configuration layer for the training job."""

from __future__ import annotations

import os
from dataclasses import dataclass


class ConfigurationError(RuntimeError):
    """Raised when a required setting is missing or cannot be parsed."""


@dataclass(frozen=True)
class ObjectStoreConfiguration:
    """How the training job reaches the Ceph object gateway."""

    endpoint: str
    region: str
    bucket: str
    access_key_identifier: str
    secret_access_key: str


@dataclass(frozen=True)
class TrainingConfiguration:
    """Every setting the training job needs."""

    object_store: ObjectStoreConfiguration
    window_size: int
    window_stride: int
    ridge_penalty: float
    minimum_windows: int
    lookback_days: int
    source_commit: str
    promote: bool


def _required(name: str) -> str:
    value = os.environ.get(name, "")
    if not value:
        raise ConfigurationError(f"environment variable {name} is required")
    return value


def _integer(name: str, fallback: int) -> int:
    raw = os.environ.get(name, "")
    if not raw:
        return fallback
    try:
        return int(raw)
    except ValueError as error:
        raise ConfigurationError(f"environment variable {name}: {raw!r} is not an integer") from error


def _decimal(name: str, fallback: float) -> float:
    raw = os.environ.get(name, "")
    if not raw:
        return fallback
    try:
        return float(raw)
    except ValueError as error:
        raise ConfigurationError(f"environment variable {name}: {raw!r} is not a number") from error


def _flag(name: str, fallback: bool) -> bool:
    raw = os.environ.get(name, "").strip().lower()
    if not raw:
        return fallback
    if raw in {"1", "true", "yes", "on"}:
        return True
    if raw in {"0", "false", "no", "off"}:
        return False
    raise ConfigurationError(f"environment variable {name}: {raw!r} is not a boolean")


def load_training_configuration() -> TrainingConfiguration:
    """Read every training setting from the environment."""
    return TrainingConfiguration(
        object_store=ObjectStoreConfiguration(
            endpoint=os.environ.get("PITSTOP_OBJECT_STORE_ENDPOINT", ""),
            region=os.environ.get("PITSTOP_OBJECT_STORE_REGION", "us-east-1"),
            bucket=os.environ.get("PITSTOP_OBJECT_STORE_BUCKET", "pitstop"),
            access_key_identifier=_required("PITSTOP_OBJECT_STORE_ACCESS_KEY_ID"),
            secret_access_key=_required("PITSTOP_OBJECT_STORE_SECRET_ACCESS_KEY"),
        ),
        window_size=_integer("PITSTOP_TRAINING_WINDOW_SIZE", 60),
        window_stride=_integer("PITSTOP_TRAINING_WINDOW_STRIDE", 30),
        ridge_penalty=_decimal("PITSTOP_TRAINING_RIDGE_PENALTY", 1.0),
        minimum_windows=_integer("PITSTOP_TRAINING_MINIMUM_WINDOWS", 200),
        lookback_days=_integer("PITSTOP_TRAINING_LOOKBACK_DAYS", 30),
        source_commit=os.environ.get("PITSTOP_SOURCE_COMMIT", "unknown"),
        promote=_flag("PITSTOP_TRAINING_PROMOTE", False),
    )

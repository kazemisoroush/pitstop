"""The portable model the Go scorer loads, and the ridge fit that produces it."""

from __future__ import annotations

import hashlib
import json
from dataclasses import asdict, dataclass
from datetime import datetime

import numpy
from features import FEATURE_NAMES

MODEL_CONTENT_TYPE = "application/json"
CURRENT_POINTER_KEY = "models/current.json"


class DegenerateFeatureError(ValueError):
    """Raised when a feature never varies, so standardising it would divide by zero."""


@dataclass
class ComponentModel:
    """A standardised linear model for one component."""

    component: str
    feature_names: list[str]
    feature_means: list[float]
    feature_standard_deviations: list[float]
    coefficients: list[float]
    intercept: float
    maximum_life_hours: float


@dataclass
class Lineage:
    """Exactly which bytes produced a model."""

    shard_keys: list[str]
    shard_digest: str
    reading_count: int
    training_device_identifiers: list[str]


@dataclass
class PortableModel:
    """One trained artefact the Go scorer can evaluate without any Python."""

    version: str
    trained_at: str
    source_commit: str
    window_size: int
    lineage: Lineage
    evaluation_score: dict[str, float]
    components: dict[str, ComponentModel]

    def to_json(self) -> bytes:
        """Render the model exactly as the Go scorer expects to read it."""
        return json.dumps(asdict(self), separators=(",", ":"), sort_keys=True).encode("utf-8")


def model_key(version: str) -> str:
    """Name the object one model version is stored at."""
    return f"models/{version}/model.json"


def shard_digest(shard_keys: list[str]) -> str:
    """Fingerprint the exact set of shards a model was trained on."""
    digest = hashlib.sha256("\n".join(sorted(shard_keys)).encode("utf-8"))
    return digest.hexdigest()


def version_from_time(trained_at: datetime) -> str:
    """Name a model version after the moment it was trained."""
    return trained_at.strftime("%Y-%m-%dT%H-%M-%SZ")


def fit_component_model(
    component: str,
    features: numpy.ndarray,
    labels: numpy.ndarray,
    ridge_penalty: float,
) -> tuple[ComponentModel, float]:
    """Fit one standardised ridge regression and report its holdout error in hours."""
    means = features.mean(axis=0)
    deviations = features.std(axis=0)

    if numpy.any(deviations == 0):
        degenerate = [FEATURE_NAMES[index] for index, value in enumerate(deviations) if value == 0]
        raise DegenerateFeatureError(f"features never vary and cannot be standardised: {', '.join(degenerate)}")

    standardised = (features - means) / deviations
    split = int(standardised.shape[0] * 0.8)
    train_features, holdout_features = standardised[:split], standardised[split:]
    train_labels, holdout_labels = labels[:split], labels[split:]

    penalty = ridge_penalty * numpy.eye(train_features.shape[1])
    centred_labels = train_labels - train_labels.mean()
    weights = numpy.linalg.solve(
        train_features.T @ train_features + penalty,
        train_features.T @ centred_labels,
    )
    intercept = float(train_labels.mean())

    predicted = holdout_features @ weights + intercept
    mean_absolute_error = float(numpy.abs(predicted - holdout_labels).mean()) if holdout_labels.size else float("nan")

    return (
        ComponentModel(
            component=component,
            feature_names=list(FEATURE_NAMES),
            feature_means=[float(value) for value in means],
            feature_standard_deviations=[float(value) for value in deviations],
            coefficients=[float(value) for value in weights],
            intercept=intercept,
            maximum_life_hours=float(max(labels.max(), 1.0)),
        ),
        mean_absolute_error,
    )

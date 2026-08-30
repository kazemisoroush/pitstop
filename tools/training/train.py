"""Trains one model per component from the lake and publishes it to the registry."""

from __future__ import annotations

import json
import logging
import sys
from datetime import UTC, datetime

from config import TrainingConfiguration, load_training_configuration
from dataset import NotEnoughDataError, build_training_set
from model import (
    CURRENT_POINTER_KEY,
    MODEL_CONTENT_TYPE,
    Lineage,
    PortableModel,
    fit_component_model,
    model_key,
    shard_digest,
    version_from_time,
)
from object_store import ObjectStore, S3ObjectStore

COMPONENTS: tuple[str, ...] = ("bearing", "injector", "battery")

logger = logging.getLogger("training")


def train(store: ObjectStore, configuration: TrainingConfiguration, trained_at: datetime) -> PortableModel:
    """Build the training set, fit every component, and publish the result."""
    training_set = build_training_set(
        store,
        COMPONENTS,
        configuration.window_size,
        configuration.window_stride,
        configuration.lookback_days,
    )

    window_count = training_set.features.shape[0]
    if window_count < configuration.minimum_windows:
        raise NotEnoughDataError(
            f"only {window_count} labelled windows, which is under the minimum of {configuration.minimum_windows}"
        )

    components = {}
    evaluation = {}

    for component in COMPONENTS:
        fitted, mean_absolute_error = fit_component_model(
            component,
            training_set.features,
            training_set.labels[component],
            configuration.ridge_penalty,
        )
        components[component] = fitted
        evaluation[f"{component}_mean_absolute_error_hours"] = mean_absolute_error

    evaluation["window_count"] = float(window_count)

    model = PortableModel(
        version=version_from_time(trained_at),
        trained_at=trained_at.isoformat().replace("+00:00", "Z"),
        source_commit=configuration.source_commit,
        window_size=configuration.window_size,
        lineage=Lineage(
            shard_keys=training_set.shard_keys,
            shard_digest=shard_digest(training_set.shard_keys),
            reading_count=training_set.reading_count,
            training_device_identifiers=training_set.device_identifiers,
        ),
        evaluation_score=evaluation,
        components=components,
    )

    store.write_object(model_key(model.version), model.to_json(), MODEL_CONTENT_TYPE)
    logger.info("published model %s from %d windows", model.version, window_count)

    if configuration.promote:
        promote(store, model.version, trained_at)

    return model


def promote(store: ObjectStore, version: str, promoted_at: datetime) -> None:
    """Point the scorer at a version that is already published."""
    store.read_object(model_key(version))

    pointer = json.dumps(
        {
            "version": version,
            "promoted_at": promoted_at.isoformat().replace("+00:00", "Z"),
            "promoted_by": "training-job",
        },
        separators=(",", ":"),
    ).encode("utf-8")

    store.write_object(CURRENT_POINTER_KEY, pointer, MODEL_CONTENT_TYPE)
    logger.info("promoted model %s", version)


def main() -> int:
    """Run the training job against the configured lake."""
    logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(name)s %(message)s")

    configuration = load_training_configuration()
    store = S3ObjectStore(configuration.object_store)

    try:
        model = train(store, configuration, datetime.now(UTC))
    except NotEnoughDataError as error:
        logger.error("training skipped: %s", error)
        return 2

    logger.info("evaluation: %s", json.dumps(model.evaluation_score, sort_keys=True))
    return 0


if __name__ == "__main__":
    sys.exit(main())

"""Tests for the training configuration layer."""

from __future__ import annotations

import pytest
from config import ConfigurationError, load_training_configuration


def test_load_training_configuration_requires_credentials(monkeypatch: pytest.MonkeyPatch) -> None:
    # Arrange
    monkeypatch.delenv("PITSTOP_OBJECT_STORE_ACCESS_KEY_ID", raising=False)
    monkeypatch.delenv("PITSTOP_OBJECT_STORE_SECRET_ACCESS_KEY", raising=False)

    # Act / Assert
    with pytest.raises(ConfigurationError, match="PITSTOP_OBJECT_STORE_ACCESS_KEY_ID"):
        load_training_configuration()


def test_load_training_configuration_applies_defaults(monkeypatch: pytest.MonkeyPatch) -> None:
    # Arrange
    monkeypatch.setenv("PITSTOP_OBJECT_STORE_ACCESS_KEY_ID", "pitstop")
    monkeypatch.setenv("PITSTOP_OBJECT_STORE_SECRET_ACCESS_KEY", "pitstop-secret")

    # Act
    configuration = load_training_configuration()

    # Assert
    assert configuration.window_size == 60
    assert configuration.object_store.bucket == "pitstop"
    assert configuration.promote is False


def test_load_training_configuration_rejects_an_unparseable_window(monkeypatch: pytest.MonkeyPatch) -> None:
    # Arrange
    monkeypatch.setenv("PITSTOP_OBJECT_STORE_ACCESS_KEY_ID", "pitstop")
    monkeypatch.setenv("PITSTOP_OBJECT_STORE_SECRET_ACCESS_KEY", "pitstop-secret")
    monkeypatch.setenv("PITSTOP_TRAINING_WINDOW_SIZE", "sixty")

    # Act / Assert
    with pytest.raises(ConfigurationError, match="PITSTOP_TRAINING_WINDOW_SIZE"):
        load_training_configuration()

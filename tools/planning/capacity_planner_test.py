"""Tests for the capacity planner."""

from __future__ import annotations

import pytest
from capacity_planner import PlanningError, build_plan, render


def test_build_plan_applies_the_erasure_coding_overhead() -> None:
    # Arrange
    device_count = 1000
    sample_hertz = 10.0

    # Act
    plan = build_plan(device_count, sample_hertz, 365, 4, 2, 15.36, 24, 25.0)

    # Assert
    assert plan.readings_per_day == pytest.approx(864_000_000)
    assert plan.raw_overhead == pytest.approx(1.5)
    assert plan.raw_bytes_per_day == pytest.approx(plan.usable_bytes_per_day * 1.5)


def test_build_plan_never_returns_fewer_hosts_than_the_stripe_needs() -> None:
    # Arrange
    tiny_fleet = 1

    # Act
    plan = build_plan(tiny_fleet, 1.0, 1, 8, 4, 15.36, 24, 25.0)

    # Assert
    assert plan.minimum_hosts == 12
    assert plan.safe_hosts == 14


def test_safe_hosts_always_leaves_headroom_over_the_minimum() -> None:
    # Arrange
    capacity_bound = build_plan(50_000, 10.0, 730, 4, 2, 15.36, 8, 25.0)

    # Act
    headroom = capacity_bound.safe_hosts - capacity_bound.minimum_hosts

    # Assert
    assert headroom == 2


def test_build_plan_scales_hosts_with_retained_bytes() -> None:
    # Arrange
    small = build_plan(1000, 10.0, 30, 4, 2, 15.36, 8, 25.0)

    # Act
    large = build_plan(50_000, 10.0, 730, 4, 2, 15.36, 8, 25.0)

    # Assert
    assert large.disks_needed > small.disks_needed
    assert large.minimum_hosts > small.minimum_hosts


def test_build_plan_rebuild_time_falls_as_recovery_bandwidth_rises() -> None:
    # Arrange
    slow = build_plan(50_000, 10.0, 730, 4, 2, 15.36, 24, 5.0)

    # Act
    fast = build_plan(50_000, 10.0, 730, 4, 2, 15.36, 24, 50.0)

    # Assert
    assert fast.rebuild_seconds == pytest.approx(slow.rebuild_seconds / 10)


@pytest.mark.parametrize(
    "arguments",
    [
        (0, 10.0, 365, 4, 2, 15.36, 24, 25.0),
        (1000, 10.0, 365, 4, 0, 15.36, 24, 25.0),
        (1000, 10.0, 365, 4, 2, 0.0, 24, 25.0),
    ],
)
def test_build_plan_rejects_impossible_inputs(arguments: tuple[object, ...]) -> None:
    # Act / Assert
    with pytest.raises(PlanningError):
        build_plan(*arguments)  # type: ignore[arg-type]


def test_render_names_the_scheme_it_planned_for() -> None:
    # Arrange
    plan = build_plan(1000, 10.0, 365, 4, 2, 15.36, 24, 25.0)

    # Act
    rendered = render(plan, 4, 2)

    # Assert
    assert "k=4 m=2" in rendered
    assert "rebuild time" in rendered

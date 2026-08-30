"""Sizes the lake and the cluster behind it, and says what one dead disk costs."""

from __future__ import annotations

import argparse
import sys
from dataclasses import dataclass

BYTES_PER_READING_COMPACTED = 42.0
BYTES_PER_READING_RAW = 168.0
SECONDS_PER_DAY = 86_400
BYTES_PER_TERABYTE = 1_000_000_000_000
BITS_PER_BYTE = 8


class PlanningError(ValueError):
    """Raised when the plan cannot be computed from the given inputs."""


@dataclass(frozen=True)
class Plan:
    """Everything the planner works out from one set of inputs."""

    readings_per_day: float
    usable_bytes_per_day: float
    raw_bytes_per_day: float
    usable_bytes_retained: float
    raw_bytes_retained: float
    raw_overhead: float
    minimum_hosts: int
    safe_hosts: int
    disks_needed: int
    rebuild_bytes: float
    rebuild_seconds: float


def build_plan(
    device_count: int,
    sample_hertz: float,
    retention_days: int,
    data_chunks: int,
    coding_chunks: int,
    disk_terabytes: float,
    disks_per_host: int,
    recovery_gigabits_per_second: float,
) -> Plan:
    """Work out storage, host count and rebuild time for one lake shape."""
    if device_count <= 0 or sample_hertz <= 0 or retention_days <= 0:
        raise PlanningError("device count, sample rate and retention must all be positive")
    if data_chunks <= 0 or coding_chunks <= 0:
        raise PlanningError("an erasure coded pool needs at least one data chunk and one coding chunk")
    if disk_terabytes <= 0 or disks_per_host <= 0 or recovery_gigabits_per_second <= 0:
        raise PlanningError("disk size, disks per host and recovery bandwidth must all be positive")

    readings_per_day = device_count * sample_hertz * SECONDS_PER_DAY
    usable_bytes_per_day = readings_per_day * BYTES_PER_READING_COMPACTED
    raw_overhead = (data_chunks + coding_chunks) / data_chunks
    raw_bytes_per_day = usable_bytes_per_day * raw_overhead

    usable_bytes_retained = usable_bytes_per_day * retention_days
    raw_bytes_retained = raw_bytes_per_day * retention_days

    disk_bytes = disk_terabytes * BYTES_PER_TERABYTE
    disks_needed = max(int(-(-raw_bytes_retained // disk_bytes)), data_chunks + coding_chunks)
    hosts_for_placement = data_chunks + coding_chunks
    hosts_for_capacity = int(-(-disks_needed // disks_per_host))
    minimum_hosts = max(hosts_for_placement, hosts_for_capacity)

    rebuild_bytes = min(disk_bytes, raw_bytes_retained) * data_chunks
    rebuild_seconds = rebuild_bytes * BITS_PER_BYTE / (recovery_gigabits_per_second * 1_000_000_000)

    return Plan(
        readings_per_day=readings_per_day,
        usable_bytes_per_day=usable_bytes_per_day,
        raw_bytes_per_day=raw_bytes_per_day,
        usable_bytes_retained=usable_bytes_retained,
        raw_bytes_retained=raw_bytes_retained,
        raw_overhead=raw_overhead,
        minimum_hosts=minimum_hosts,
        safe_hosts=minimum_hosts + 2,
        disks_needed=disks_needed,
        rebuild_bytes=rebuild_bytes,
        rebuild_seconds=rebuild_seconds,
    )


def _terabytes(value: float) -> str:
    return f"{value / BYTES_PER_TERABYTE:,.1f} TB"


def render(plan: Plan, data_chunks: int, coding_chunks: int) -> str:
    """Render the plan as the table an operator reads."""
    lines = [
        f"readings per day        {plan.readings_per_day:,.0f}",
        f"compacted per day       {_terabytes(plan.usable_bytes_per_day)}",
        f"raw per day             {_terabytes(plan.raw_bytes_per_day)}"
        f"  (k={data_chunks} m={coding_chunks}, {plan.raw_overhead:.2f}x)",
        "",
        f"compacted retained      {_terabytes(plan.usable_bytes_retained)}",
        f"raw retained            {_terabytes(plan.raw_bytes_retained)}",
        "",
        f"disks needed            {plan.disks_needed}",
        f"hosts, minimum          {plan.minimum_hosts}",
        f"hosts, with headroom    {plan.safe_hosts}",
        "",
        f"one dead disk rebuilds  {_terabytes(plan.rebuild_bytes)} across the fabric",
        f"rebuild time            {plan.rebuild_seconds / 60:,.0f} minutes at the given recovery bandwidth",
    ]
    return "\n".join(lines)


def main(argv: list[str] | None = None) -> int:
    """Run the planner from the command line."""
    parser = argparse.ArgumentParser(description="Size the telemetry lake and the cluster behind it.")
    parser.add_argument("--devices", type=int, default=5000)
    parser.add_argument("--sample-hertz", type=float, default=10.0)
    parser.add_argument("--retention-days", type=int, default=730)
    parser.add_argument("--data-chunks", type=int, default=4)
    parser.add_argument("--coding-chunks", type=int, default=2)
    parser.add_argument("--disk-terabytes", type=float, default=15.36)
    parser.add_argument("--disks-per-host", type=int, default=24)
    parser.add_argument("--recovery-gigabits-per-second", type=float, default=25.0)
    arguments = parser.parse_args(argv)

    plan = build_plan(
        arguments.devices,
        arguments.sample_hertz,
        arguments.retention_days,
        arguments.data_chunks,
        arguments.coding_chunks,
        arguments.disk_terabytes,
        arguments.disks_per_host,
        arguments.recovery_gigabits_per_second,
    )

    print(render(plan, arguments.data_chunks, arguments.coding_chunks))
    return 0


if __name__ == "__main__":
    sys.exit(main())

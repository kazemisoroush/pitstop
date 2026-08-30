"""The only place the training job talks to the Ceph object gateway."""

from __future__ import annotations

from collections.abc import Iterator
from dataclasses import dataclass
from typing import Protocol

import boto3
from botocore.client import Config
from config import ObjectStoreConfiguration


@dataclass(frozen=True)
class StoredObject:
    """One stored object, described without fetching its body."""

    key: str
    size_bytes: int


class ObjectStore(Protocol):
    """The surface the training job needs from object storage."""

    def list_objects(self, prefix: str) -> list[StoredObject]:
        """Return every object under the prefix."""

    def read_object(self, key: str) -> bytes:
        """Return the body of one object."""

    def write_object(self, key: str, body: bytes, content_type: str) -> None:
        """Write a body at the key."""


class S3ObjectStore:
    """An object store backed by the Ceph object gateway over the S3 API."""

    def __init__(self, configuration: ObjectStoreConfiguration) -> None:
        """Build a client for the configured gateway and bucket."""
        self._bucket = configuration.bucket
        self._client = boto3.client(
            "s3",
            endpoint_url=configuration.endpoint or None,
            region_name=configuration.region,
            aws_access_key_id=configuration.access_key_identifier,
            aws_secret_access_key=configuration.secret_access_key,
            config=Config(s3={"addressing_style": "path"}, retries={"max_attempts": 5, "mode": "standard"}),
        )

    def list_objects(self, prefix: str) -> list[StoredObject]:
        """Return every object under the prefix, following pagination to the end."""
        return list(self._paginate(prefix))

    def _paginate(self, prefix: str) -> Iterator[StoredObject]:
        paginator = self._client.get_paginator("list_objects_v2")
        for page in paginator.paginate(Bucket=self._bucket, Prefix=prefix):
            for entry in page.get("Contents", []):
                yield StoredObject(key=entry["Key"], size_bytes=entry["Size"])

    def read_object(self, key: str) -> bytes:
        """Return the body of one object."""
        response = self._client.get_object(Bucket=self._bucket, Key=key)
        return bytes(response["Body"].read())

    def write_object(self, key: str, body: bytes, content_type: str) -> None:
        """Write a body at the key."""
        self._client.put_object(Bucket=self._bucket, Key=key, Body=body, ContentType=content_type)


class InMemoryObjectStore:
    """An object store held in process memory, for tests."""

    def __init__(self) -> None:
        """Start with an empty store."""
        self._objects: dict[str, bytes] = {}

    def list_objects(self, prefix: str) -> list[StoredObject]:
        """Return every object under the prefix, ordered by key."""
        return [
            StoredObject(key=key, size_bytes=len(body))
            for key, body in sorted(self._objects.items())
            if key.startswith(prefix)
        ]

    def read_object(self, key: str) -> bytes:
        """Return the body of one object."""
        if key not in self._objects:
            raise KeyError(f"object not found: {key}")
        return self._objects[key]

    def write_object(self, key: str, body: bytes, content_type: str) -> None:
        """Write a body at the key."""
        del content_type
        self._objects[key] = body

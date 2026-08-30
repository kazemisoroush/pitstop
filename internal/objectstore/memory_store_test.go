package objectstore_test

import (
	"context"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kazemisoroush/pitstop/internal/objectstore"
)

func TestMemoryStoreRoundTripsAnObject(t *testing.T) {
	// Arrange
	store := objectstore.NewMemoryStore()
	ctx := context.Background()

	// Act
	require.NoError(t, store.Put(ctx, "raw/date=2026-08-30/device=fleet-0001/a.ndjson.gz", []byte("payload"), "application/octet-stream"))
	body, err := store.Get(ctx, "raw/date=2026-08-30/device=fleet-0001/a.ndjson.gz")
	require.NoError(t, err)
	defer func() { _ = body.Close() }()
	content, err := io.ReadAll(body)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "payload", string(content))
}

func TestMemoryStoreReportsAMissingObject(t *testing.T) {
	// Arrange
	store := objectstore.NewMemoryStore()

	// Act
	_, err := store.Get(context.Background(), "models/current.json")

	// Assert
	require.ErrorIs(t, err, objectstore.ErrObjectNotFound)
}

func TestMemoryStoreListsOnlyTheRequestedPrefixInKeyOrder(t *testing.T) {
	// Arrange
	store := objectstore.NewMemoryStore()
	ctx := context.Background()
	require.NoError(t, store.Put(ctx, "raw/b", []byte("b"), "text/plain"))
	require.NoError(t, store.Put(ctx, "raw/a", []byte("a"), "text/plain"))
	require.NoError(t, store.Put(ctx, "shards/c", []byte("c"), "text/plain"))

	// Act
	listed, err := store.List(ctx, "raw/")

	// Assert
	require.NoError(t, err)
	require.Len(t, listed, 2)
	assert.Equal(t, "raw/a", listed[0].Key)
	assert.Equal(t, "raw/b", listed[1].Key)
}

func TestMemoryStoreDeleteIgnoresKeysThatAreAlreadyGone(t *testing.T) {
	// Arrange
	store := objectstore.NewMemoryStore()
	ctx := context.Background()
	require.NoError(t, store.Put(ctx, "raw/a", []byte("a"), "text/plain"))

	// Act
	err := store.Delete(ctx, []string{"raw/a", "raw/never-existed"})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, 0, store.ObjectCount())
}

func TestMemoryStorePutRefusesAnEmptyKey(t *testing.T) {
	// Arrange
	store := objectstore.NewMemoryStore()

	// Act
	err := store.Put(context.Background(), "", []byte("payload"), "text/plain")

	// Assert
	require.ErrorIs(t, err, objectstore.ErrEmptyKey)
}

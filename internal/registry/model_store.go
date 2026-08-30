package registry

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/kazemisoroush/pitstop/internal/objectstore"
)

const jsonContentType = "application/json"

// ModelStore reads and promotes model versions held in the object store.
type ModelStore struct {
	store objectstore.Store
}

// NewModelStore builds the registry on top of the lake.
func NewModelStore(store objectstore.Store) *ModelStore {
	return &ModelStore{store: store}
}

// Current loads the model version the scorer should be serving.
func (modelStore *ModelStore) Current(ctx context.Context) (Model, error) {
	pointer, err := modelStore.CurrentPointer(ctx)
	if err != nil {
		return Model{}, fmt.Errorf("load current model: %w", err)
	}

	model, err := modelStore.Version(ctx, pointer.Version)
	if err != nil {
		return Model{}, fmt.Errorf("load current model: %w", err)
	}

	return model, nil
}

// CurrentPointer loads only the pointer, so a caller can check for a change cheaply.
func (modelStore *ModelStore) CurrentPointer(ctx context.Context) (CurrentPointer, error) {
	body, err := modelStore.store.Get(ctx, CurrentPointerKey)
	if err != nil {
		return CurrentPointer{}, fmt.Errorf("read %q: %w", CurrentPointerKey, err)
	}
	defer func() { _ = body.Close() }()

	var pointer CurrentPointer
	if err := json.NewDecoder(body).Decode(&pointer); err != nil {
		return CurrentPointer{}, fmt.Errorf("decode %q: %w", CurrentPointerKey, err)
	}

	if pointer.Version == "" {
		return CurrentPointer{}, fmt.Errorf("read %q: %w", CurrentPointerKey, ErrNoCurrentModel)
	}

	return pointer, nil
}

// Version loads one model by version and refuses to return an unservable one.
func (modelStore *ModelStore) Version(ctx context.Context, version string) (Model, error) {
	body, err := modelStore.store.Get(ctx, ModelKey(version))
	if err != nil {
		return Model{}, fmt.Errorf("read model %q: %w", version, err)
	}
	defer func() { _ = body.Close() }()

	payload, err := io.ReadAll(body)
	if err != nil {
		return Model{}, fmt.Errorf("read model %q: %w", version, err)
	}

	var model Model
	if err := json.Unmarshal(payload, &model); err != nil {
		return Model{}, fmt.Errorf("decode model %q: %w", version, err)
	}

	if err := model.Validate(); err != nil {
		return Model{}, fmt.Errorf("load model %q: %w", version, err)
	}

	return model, nil
}

// Publish writes a validated model and returns without promoting it.
func (modelStore *ModelStore) Publish(ctx context.Context, model Model) error {
	if err := model.Validate(); err != nil {
		return fmt.Errorf("publish model: %w", err)
	}

	payload, err := json.Marshal(model)
	if err != nil {
		return fmt.Errorf("encode model %q: %w", model.Version, err)
	}

	if err := modelStore.store.Put(ctx, ModelKey(model.Version), payload, jsonContentType); err != nil {
		return fmt.Errorf("publish model %q: %w", model.Version, err)
	}

	return nil
}

// Promote points the scorer at a version that is already published and valid.
func (modelStore *ModelStore) Promote(ctx context.Context, version string, promotedBy string, promotedAt time.Time) error {
	if _, err := modelStore.Version(ctx, version); err != nil {
		return fmt.Errorf("promote model %q: %w", version, err)
	}

	payload, err := json.Marshal(CurrentPointer{Version: version, PromotedAt: promotedAt.UTC(), PromotedBy: promotedBy})
	if err != nil {
		return fmt.Errorf("encode pointer for %q: %w", version, err)
	}

	if err := modelStore.store.Put(ctx, CurrentPointerKey, payload, jsonContentType); err != nil {
		return fmt.Errorf("promote model %q: %w", version, err)
	}

	return nil
}

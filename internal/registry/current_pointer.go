package registry

import "time"

// CurrentPointer records which model version the scorer should serve.
type CurrentPointer struct {
	Version    string    `json:"version"`
	PromotedAt time.Time `json:"promoted_at"`
	PromotedBy string    `json:"promoted_by"`
}

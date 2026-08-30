package httpapi

import (
	"fmt"
	"net/http"
)

// StatusRecorder remembers the status and byte count a handler wrote.
type StatusRecorder struct {
	http.ResponseWriter
	status    int
	byteCount int
}

// NewStatusRecorder wraps a response writer so middleware can read the outcome.
func NewStatusRecorder(writer http.ResponseWriter) *StatusRecorder {
	return &StatusRecorder{ResponseWriter: writer, status: http.StatusOK}
}

// WriteHeader records the status before passing it on.
func (recorder *StatusRecorder) WriteHeader(status int) {
	recorder.status = status
	recorder.ResponseWriter.WriteHeader(status)
}

// Write records the byte count before passing the body on.
func (recorder *StatusRecorder) Write(payload []byte) (int, error) {
	written, err := recorder.ResponseWriter.Write(payload)
	recorder.byteCount += written

	if err != nil {
		return written, fmt.Errorf("write response: %w", err)
	}

	return written, nil
}

// Status returns the status the handler wrote.
func (recorder *StatusRecorder) Status() int {
	return recorder.status
}

// ByteCount returns how many body bytes the handler wrote.
func (recorder *StatusRecorder) ByteCount() int {
	return recorder.byteCount
}

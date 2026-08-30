package fleet

import "errors"

// ErrGatewayRejected is returned when the ingest gateway refuses an upload.
var ErrGatewayRejected = errors.New("the ingest gateway rejected the upload")

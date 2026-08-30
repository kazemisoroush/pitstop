package httpapi

import (
	"crypto/sha256"
	"crypto/subtle"
	"log/slog"
	"net/http"
	"strings"
)

// AuthorizationHeader is the header every client presents its key in.
const AuthorizationHeader = "Authorization"

const bearerPrefix = "Bearer "

// APIKeyAuthenticationMiddleware refuses any request that does not present a known key.
type APIKeyAuthenticationMiddleware struct {
	logger      *slog.Logger
	keyDigests  [][32]byte
	publicPaths map[string]struct{}
}

// NewAPIKeyAuthenticationMiddleware builds the authenticator from the configured keys.
func NewAPIKeyAuthenticationMiddleware(logger *slog.Logger, apiKeys []string, publicPaths []string) *APIKeyAuthenticationMiddleware {
	digests := make([][32]byte, 0, len(apiKeys))
	for _, key := range apiKeys {
		digests = append(digests, sha256.Sum256([]byte(key)))
	}

	allowed := make(map[string]struct{}, len(publicPaths))
	for _, path := range publicPaths {
		allowed[path] = struct{}{}
	}

	return &APIKeyAuthenticationMiddleware{logger: logger, keyDigests: digests, publicPaths: allowed}
}

// Wrap checks the bearer token on every request outside the public paths.
func (middleware *APIKeyAuthenticationMiddleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if _, public := middleware.publicPaths[request.URL.Path]; public {
			next.ServeHTTP(writer, request)
			return
		}

		presented := strings.TrimPrefix(request.Header.Get(AuthorizationHeader), bearerPrefix)
		if presented == "" || !middleware.recognises(presented) {
			middleware.logger.Warn("rejected unauthenticated request", slog.String("path", request.URL.Path))
			WriteError(writer, middleware.logger, http.StatusUnauthorized, "unauthorized", "a valid api key is required")

			return
		}

		next.ServeHTTP(writer, request)
	})
}

func (middleware *APIKeyAuthenticationMiddleware) recognises(presented string) bool {
	presentedDigest := sha256.Sum256([]byte(presented))
	matched := false

	for _, digest := range middleware.keyDigests {
		if subtle.ConstantTimeCompare(presentedDigest[:], digest[:]) == 1 {
			matched = true
		}
	}

	return matched
}

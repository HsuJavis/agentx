// Package retry provides error classification and exponential backoff for API retries.
package retry

// ErrorKind classifies an error as either permanent or retryable.
type ErrorKind int

const (
	// ErrorPermanent indicates the error should not be retried.
	ErrorPermanent ErrorKind = iota
	// ErrorRetryable indicates the error may succeed on retry.
	ErrorRetryable
)

// Classify determines whether an HTTP status code indicates a retryable error.
// Retryable: 408 (timeout), 409 (conflict), 429 (rate limit), 500 (server error),
// 502 (bad gateway), 503 (unavailable), 504 (gateway timeout), 529 (overloaded).
// Permanent: 400 (bad request), 401 (unauthorized), 403 (forbidden), 404 (not found),
// and all other status codes.
func Classify(statusCode int) ErrorKind {
	switch statusCode {
	case 408, 409, 429, 500, 502, 503, 504, 529:
		return ErrorRetryable
	default:
		return ErrorPermanent
	}
}

// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package option

import (
	"log"
	"net/http"
)

// WithDebugLog logs HTTP request methods and response status codes.
// If the logger parameter is nil, it uses the default logger.
//
// WithDebugLog is for debugging and development purposes only.
// It should not be used in production code. The behavior and interface
// of WithDebugLog is not guaranteed to be stable.
func WithDebugLog(logger *log.Logger) RequestOption {
	if logger == nil {
		logger = log.Default()
	}

	return WithMiddleware(func(req *http.Request, nxt MiddlewareNext) (*http.Response, error) {
		logger.Printf("HTTP Request: %s", req.Method)

		resp, err := nxt(req)
		if err == nil && resp != nil {
			logger.Printf("HTTP Response: %s %d", req.Method, resp.StatusCode)
		}

		return resp, err
	})
}

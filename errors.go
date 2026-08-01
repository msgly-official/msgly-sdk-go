package msgly

import "fmt"

// APIError represents an error returned by the Msgly API.
type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("msgly API error: status=%d body=%s", e.StatusCode, e.Body)
}

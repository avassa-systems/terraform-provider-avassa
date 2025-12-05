package avassaapi

import (
	"fmt"
	"strings"
)

func allowedStatus(code int, allowed ...int) bool {
	for _, candidate := range allowed {
		if code == candidate {
			return true
		}
	}

	return false
}

func unexpectedStatusError(operation string, status int, body []byte) error {
	detail := strings.TrimSpace(string(body))
	if detail != "" {
		return fmt.Errorf("%s: unexpected status %d: %s", operation, status, detail)
	}

	return fmt.Errorf("%s: unexpected status %d", operation, status)
}

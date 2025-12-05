package acctest

import (
	"fmt"
	"os"
	"strings"
)

func ProviderConfig() string {
	profile := strings.TrimSpace(os.Getenv("AVASSA_PROFILE"))
	if profile != "" {
		return fmt.Sprintf(`provider "avassa" {
  profile = %q
}`, profile)
	}

	apiURL := ensureAPIURL()
	token := strings.TrimSpace(os.Getenv("AVASSA_AUTH_TOKEN"))

	return fmt.Sprintf(`provider "avassa" {
  api_url    = %q
  auth_token = %q
}`, apiURL, token)
}

func ensureAPIURL() string {
	value := strings.TrimSpace(os.Getenv("AVASSA_API_URL"))
	if value != "" {
		return value
	}

	value = "https://127.0.0.1:4646"
	if err := os.Setenv("AVASSA_API_URL", value); err != nil {
		panic("failed to set default AVASSA_API_URL: " + err.Error())
	}

	return value
}

package avassaapi

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func resolveProfilesBaseDir(profilePath string) (string, error) {
	baseDir := strings.TrimSpace(profilePath)
	if baseDir != "" {
		return baseDir, nil
	}

	if envPath := strings.TrimSpace(os.Getenv("AVASSA_PROFILE_DIR")); envPath != "" {
		return envPath, nil
	}
	if envPath := strings.TrimSpace(os.Getenv("SUPCTL_PROFILE_DIR")); envPath != "" {
		return envPath, nil
	}

	configHome := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME"))
	if configHome == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("could not determine home directory: %w", err)
		}
		configHome = filepath.Join(homeDir, ".config")
	}

	return filepath.Join(configHome, "supctl", "profiles"), nil
}

func resolveProfileDir(profileName, profilePath string) (string, error) {
	name := strings.TrimSpace(profileName)
	if name == "" {
		return "", fmt.Errorf("profile name cannot be empty")
	}

	baseDir, err := resolveProfilesBaseDir(profilePath)
	if err != nil {
		return "", err
	}

	return filepath.Join(baseDir, name), nil
}

func readJSONFile[T any](path, what string) (T, error) {
	var value T

	data, err := os.ReadFile(path)
	if err != nil {
		return value, fmt.Errorf("could not read %s file %s: %w", what, path, err)
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return value, fmt.Errorf("could not parse %s file %s: %w", what, path, err)
	}

	return value, nil
}

func profileBaseURL(config profileConfig) string {
	return fmt.Sprintf("https://%s:%d", config.Host, config.Port)
}

// profileConfig represents the configuration from a profile's cfg file.
type profileConfig struct {
	Host   string `json:"host"`
	Port   int    `json:"port"`
	CACert any    `json:"ca_cert"`
}

// profileUser represents the user configuration from a profile's user file.
type profileUser struct {
	Token        string `json:"token"`
	ExpiresIn    int    `json:"expires-in"`
	Expires      string `json:"expires"`
	Accessor     string `json:"accessor"`
	CreationTime string `json:"creation-time"`
	RenewalTime  string `json:"renewal-time"`
}

// LoadProfile loads configuration from the specified profile directory and returns the API URL and token.
//
// The lookup order for the base directory is:
//  1. Explicit profilePath parameter when non-empty
//  2. AVASSA_PROFILE_DIR environment variable
//  3. SUPCTL_PROFILE_DIR environment variable
//  4. $XDG_CONFIG_HOME/supctl/profiles
//  5. $HOME/.config/supctl/profiles when XDG_CONFIG_HOME is unset
func LoadProfile(profileName, profilePath string) (string, string, error) {
	profileDir, err := resolveProfileDir(profileName, profilePath)
	if err != nil {
		return "", "", err
	}

	config, err := readJSONFile[profileConfig](filepath.Join(profileDir, "cfg"), "profile config")
	if err != nil {
		return "", "", err
	}

	user, err := readJSONFile[profileUser](filepath.Join(profileDir, "user"), "profile user")
	if err != nil {
		return "", "", err
	}

	return profileBaseURL(config), user.Token, nil
}

func HasCredentialsInEnv() bool {
	if strings.TrimSpace(os.Getenv("AVASSA_PROFILE")) != "" {
		return true
	}

	apiURL := strings.TrimSpace(os.Getenv("AVASSA_API_URL"))
	authToken := strings.TrimSpace(os.Getenv("AVASSA_AUTH_TOKEN"))

	return apiURL != "" && authToken != ""
}

// ResolveCredentials resolves Avassa credentials using explicit configuration
// and environment variables.
//
// Precedence:
//  1. Explicit profileName (loads with LoadProfile).
//  2. Explicit base URL + token (direct configuration).
//  3. Environment profile via AVASSA_PROFILE (loads with LoadProfile).
//  4. Environment direct variables AVASSA_API_URL + AVASSA_AUTH_TOKEN.
//
// profilePath is an optional override for the profile base directory. When empty,
// LoadProfile applies AVASSA_PROFILE_DIR/SUPCTL_PROFILE_DIR/XDG_CONFIG_HOME defaults.
func ResolveCredentials(profileName, profilePath, explicitBaseURL, explicitToken string) (string, string, error) {
	profileName = strings.TrimSpace(profileName)
	profilePath = strings.TrimSpace(profilePath)
	explicitBaseURL = strings.TrimSpace(explicitBaseURL)
	explicitToken = strings.TrimSpace(explicitToken)

	// 1) Explicit profile (from caller configuration).
	if profileName != "" {
		apiURL, authToken, err := LoadProfile(profileName, profilePath)
		if err != nil {
			return "", "", fmt.Errorf("failed to load profile %q: %w", profileName, err)
		}
		return apiURL, authToken, nil
	}

	// 2) Seed from environment (profile preferred) and then overlay explicit values.
	seedBaseURL := ""
	seedToken := ""

	if envProfile := strings.TrimSpace(os.Getenv("AVASSA_PROFILE")); envProfile != "" {
		apiURL, authToken, err := LoadProfile(envProfile, profilePath)
		if err != nil {
			return "", "", fmt.Errorf("failed to load profile %q: %w", envProfile, err)
		}
		seedBaseURL = apiURL
		seedToken = authToken
	} else {
		envBaseURL := strings.TrimSpace(os.Getenv("AVASSA_API_URL"))
		envToken := strings.TrimSpace(os.Getenv("AVASSA_AUTH_TOKEN"))
		if envBaseURL != "" || envToken != "" {
			if envBaseURL == "" {
				return "", "", fmt.Errorf("missing Avassa BaseURL: set AVASSA_API_URL")
			}
			if envToken == "" {
				return "", "", fmt.Errorf("missing Avassa auth token: set AVASSA_AUTH_TOKEN")
			}
			seedBaseURL = envBaseURL
			seedToken = envToken
		}
	}

	// Overlay explicit values (allows supplying only one field while sourcing the other
	// from env/profile).
	baseURL := seedBaseURL
	token := seedToken
	if explicitBaseURL != "" {
		baseURL = explicitBaseURL
	}
	if explicitToken != "" {
		token = explicitToken
	}

	if strings.TrimSpace(baseURL) == "" || strings.TrimSpace(token) == "" {
		if strings.TrimSpace(baseURL) == "" && strings.TrimSpace(token) == "" {
			return "", "", fmt.Errorf(
				"missing configuration: set 'profile' (or AVASSA_PROFILE) or set 'api_url' and 'auth_token' (or AVASSA_API_URL/AVASSA_AUTH_TOKEN)",
			)
		}
		if strings.TrimSpace(baseURL) == "" {
			return "", "", fmt.Errorf("missing Avassa BaseURL: set AVASSA_API_URL or provide api_url")
		}
		return "", "", fmt.Errorf("missing Avassa auth token: set AVASSA_AUTH_TOKEN or provide auth_token")
	}

	return baseURL, token, nil
}

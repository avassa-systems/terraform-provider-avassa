package avassaapi

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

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
	baseDir := strings.TrimSpace(profilePath)
	if baseDir == "" {
		if envPath := strings.TrimSpace(os.Getenv("AVASSA_PROFILE_DIR")); envPath != "" {
			baseDir = envPath
		} else if envPath := strings.TrimSpace(os.Getenv("SUPCTL_PROFILE_DIR")); envPath != "" {
			baseDir = envPath
		} else {
			configHome := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME"))
			if configHome == "" {
				homeDir, err := os.UserHomeDir()
				if err != nil {
					return "", "", fmt.Errorf("could not determine home directory: %w", err)
				}
				configHome = filepath.Join(homeDir, ".config")
			}
			baseDir = filepath.Join(configHome, "supctl", "profiles")
		}
	}

	profileDir := filepath.Join(baseDir, profileName)

	cfgPath := filepath.Join(profileDir, "cfg")
	cfgData, err := os.ReadFile(cfgPath)
	if err != nil {
		return "", "", fmt.Errorf("could not read profile config file %s: %w", cfgPath, err)
	}

	var config profileConfig
	if err := json.Unmarshal(cfgData, &config); err != nil {
		return "", "", fmt.Errorf("could not parse profile config file %s: %w", cfgPath, err)
	}

	userPath := filepath.Join(profileDir, "user")
	userData, err := os.ReadFile(userPath)
	if err != nil {
		return "", "", fmt.Errorf("could not read profile user file %s: %w", userPath, err)
	}

	var user profileUser
	if err := json.Unmarshal(userData, &user); err != nil {
		return "", "", fmt.Errorf("could not parse profile user file %s: %w", userPath, err)
	}

	apiURL := fmt.Sprintf("https://%s:%d", config.Host, config.Port)

	return apiURL, user.Token, nil
}

// GetCredentialsFromEnv retrieves API credentials from environment variables or a profile.
// The lookup order is profile (via AVASSA_PROFILE) first, followed by direct environment variables.
func GetCredentialsFromEnv(profileDir string) (string, string, error) {
	profile := strings.TrimSpace(os.Getenv("AVASSA_PROFILE"))
	if profile != "" {
		apiURL, authToken, err := LoadProfile(profile, profileDir)
		if err != nil {
			return "", "", fmt.Errorf("failed to load profile %q: %w", profile, err)
		}
		return apiURL, authToken, nil
	}

	apiURL := strings.TrimSpace(os.Getenv("AVASSA_API_URL"))
	authToken := strings.TrimSpace(os.Getenv("AVASSA_AUTH_TOKEN"))

	if apiURL == "" {
		return "", "", fmt.Errorf("AVASSA_API_URL is required when not using a profile")
	}

	if authToken == "" {
		return "", "", fmt.Errorf("AVASSA_AUTH_TOKEN is required when not using a profile")
	}

	return apiURL, authToken, nil
}

func HasCredentialsInEnv() bool {
	if strings.TrimSpace(os.Getenv("AVASSA_PROFILE")) != "" {
		return true
	}

	apiURL := strings.TrimSpace(os.Getenv("AVASSA_API_URL"))
	authToken := strings.TrimSpace(os.Getenv("AVASSA_AUTH_TOKEN"))

	return apiURL != "" && authToken != ""
}

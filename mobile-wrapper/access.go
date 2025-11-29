package mobilewrapper

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/Jigsaw-Code/outline-sdk/x/configurl"
)

// Config represents parsed access key configuration
type Config struct {
	Host           string
	Port           string
	Method         string
	Password       string
	TransportConfig string // Full transport config string (e.g., "ss://...|tls://...")
}

// ParseAccessKey parses an Outline access key (ss:// or config URL format) and returns a Config.
// It uses Outline SDK's configurl package to parse the access key.
func ParseAccessKey(accessKey string) (*Config, error) {
	if accessKey == "" {
		return nil, fmt.Errorf("access key cannot be empty")
	}

	// Parse using Outline SDK's configurl package
	parsedConfig, err := configurl.ParseConfig(accessKey)
	if err != nil {
		return nil, fmt.Errorf("failed to parse access key: %w", err)
	}

	if parsedConfig == nil {
		return nil, fmt.Errorf("parsed config is nil")
	}

	// Extract information from the parsed config
	cfg := &Config{
		TransportConfig: accessKey,
	}

	// Walk through the config chain to extract Shadowsocks info
	// The topmost layer is usually the transport layer (tls, tlsfrag, etc.)
	// and the base layer is Shadowsocks
	var ssConfig *configurl.Config
	current := parsedConfig
	for current != nil {
		scheme := strings.ToLower(current.URL.Scheme)
		if scheme == "ss" {
			ssConfig = current
			break
		}
		current = current.BaseConfig
	}

	if ssConfig == nil {
		return nil, fmt.Errorf("no Shadowsocks (ss://) configuration found in access key")
	}

	// Extract host and port from Shadowsocks URL
	cfg.Host = ssConfig.URL.Hostname()
	cfg.Port = ssConfig.URL.Port()
	if cfg.Port == "" {
		cfg.Port = "8388" // Default Shadowsocks port
	}

	// Extract method and password from user info
	if ssConfig.URL.User != nil {
		userInfo := ssConfig.URL.User.String()
		// Try to decode base64 if needed
		parts := strings.SplitN(userInfo, ":", 2)
		if len(parts) == 2 {
			cfg.Method = parts[0]
			cfg.Password = parts[1]
		} else {
			// Might be base64 encoded, try to decode
			// This is a simplified approach - the actual parsing is done by configurl internally
			cfg.Method = "unknown"
			cfg.Password = "unknown"
		}
	}

	return cfg, nil
}

// GetServerAddress returns the server address in "host:port" format
func (c *Config) GetServerAddress() string {
	if c.Port == "" {
		return c.Host
	}
	return fmt.Sprintf("%s:%s", c.Host, c.Port)
}

// Validate checks if the config has required fields
func (c *Config) Validate() error {
	if c.Host == "" {
		return fmt.Errorf("host is required")
	}
	if c.Method == "" || c.Method == "unknown" {
		return fmt.Errorf("encryption method is required")
	}
	if c.Password == "" || c.Password == "unknown" {
		return fmt.Errorf("password is required")
	}
	return nil
}

// ToURL reconstructs a simplified ss:// URL from the config
func (c *Config) ToURL() string {
	u := url.URL{
		Scheme: "ss",
		Host:   c.GetServerAddress(),
		User:   url.UserPassword(c.Method, c.Password),
	}
	return u.String()
}


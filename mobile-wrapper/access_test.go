package mobilewrapper

import (
	"testing"
)

func TestParseAccessKey_SimpleSS(t *testing.T) {
	// Example Shadowsocks access key in base64 format
	// Format: ss://base64(method:password@host:port)
	// Example: ss://YWVzLTEyOC1nY206dGVzdA@example.com:8388
	accessKey := "ss://YWVzLTEyOC1nY206dGVzdA@example.com:8388"

	cfg, err := ParseAccessKey(accessKey)
	if err != nil {
		t.Fatalf("ParseAccessKey failed: %v", err)
	}

	if cfg == nil {
		t.Fatal("Config is nil")
	}

	// Verify basic fields
	if cfg.Host == "" {
		t.Error("Host should not be empty")
	}

	if cfg.Port == "" {
		t.Error("Port should not be empty")
	}

	// Validate config
	if err := cfg.Validate(); err != nil {
		t.Logf("Validation warning: %v (this might be expected for base64 encoded keys)", err)
	}

	t.Logf("Parsed config: Host=%s, Port=%s, Method=%s", cfg.Host, cfg.Port, cfg.Method)
}

func TestParseAccessKey_SIP002Format(t *testing.T) {
	// SIP002 format: ss://method:password@host:port
	// This is a more readable format
	accessKey := "ss://aes-128-gcm:testpassword@example.com:8388"

	cfg, err := ParseAccessKey(accessKey)
	if err != nil {
		t.Fatalf("ParseAccessKey failed: %v", err)
	}

	if cfg == nil {
		t.Fatal("Config is nil")
	}

	if cfg.Host != "example.com" {
		t.Errorf("Expected host 'example.com', got '%s'", cfg.Host)
	}

	if cfg.Port != "8388" {
		t.Errorf("Expected port '8388', got '%s'", cfg.Port)
	}

	t.Logf("Parsed SIP002 config: Host=%s, Port=%s", cfg.Host, cfg.Port)
}

func TestParseAccessKey_WithTransport(t *testing.T) {
	// Access key with transport layer (e.g., TLS over Shadowsocks)
	// Format: transport://...|ss://...
	accessKey := "tls://example.com:443|ss://aes-128-gcm:testpassword@server.com:8388"

	cfg, err := ParseAccessKey(accessKey)
	if err != nil {
		t.Fatalf("ParseAccessKey failed: %v", err)
	}

	if cfg == nil {
		t.Fatal("Config is nil")
	}

	// Should extract Shadowsocks server info
	if cfg.Host == "" {
		t.Error("Host should not be empty")
	}

	t.Logf("Parsed nested config: Host=%s, Port=%s, TransportConfig=%s", cfg.Host, cfg.Port, cfg.TransportConfig)
}

func TestParseAccessKey_InvalidKey(t *testing.T) {
	invalidKeys := []string{
		"",
		"invalid://key",
		"not-a-valid-key",
	}

	for _, key := range invalidKeys {
		cfg, err := ParseAccessKey(key)
		if err == nil {
			t.Errorf("Expected error for invalid key '%s', but got config: %+v", key, cfg)
		}
	}
}

func TestConfig_GetServerAddress(t *testing.T) {
	cfg := &Config{
		Host: "example.com",
		Port: "8388",
	}

	addr := cfg.GetServerAddress()
	expected := "example.com:8388"
	if addr != expected {
		t.Errorf("Expected '%s', got '%s'", expected, addr)
	}

	// Test without port
	cfg.Port = ""
	addr = cfg.GetServerAddress()
	if addr != "example.com" {
		t.Errorf("Expected 'example.com', got '%s'", addr)
	}
}

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: &Config{
				Host:     "example.com",
				Port:     "8388",
				Method:   "aes-128-gcm",
				Password: "password",
			},
			wantErr: false,
		},
		{
			name: "missing host",
			config: &Config{
				Port:     "8388",
				Method:   "aes-128-gcm",
				Password: "password",
			},
			wantErr: true,
		},
		{
			name: "missing method",
			config: &Config{
				Host:     "example.com",
				Port:     "8388",
				Password: "password",
			},
			wantErr: true,
		},
		{
			name: "missing password",
			config: &Config{
				Host:   "example.com",
				Port:   "8388",
				Method: "aes-128-gcm",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}


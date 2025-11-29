package mobilewrapper

import (
	"context"
	"testing"
)

func TestCreateDialerFromConfig(t *testing.T) {
	// Create a simple Shadowsocks config
	cfg := &Config{
		Host:           "example.com",
		Port:           "8388",
		Method:         "aes-128-gcm",
		Password:       "testpassword",
		TransportConfig: "ss://aes-128-gcm:testpassword@example.com:8388",
	}

	streamDialer, packetDialer, err := createDialerFromConfig(cfg)
	if err != nil {
		t.Fatalf("createDialerFromConfig failed: %v", err)
	}

	if streamDialer == nil {
		t.Error("StreamDialer should not be nil")
	}

	if packetDialer == nil {
		t.Error("PacketDialer should not be nil")
	}

	t.Logf("Successfully created dialers from config")
}

func TestCreateDialerFromAccessKey(t *testing.T) {
	// Test with a simple Shadowsocks access key
	accessKey := "ss://aes-128-gcm:testpassword@example.com:8388"

	streamDialer, packetDialer, err := createDialerFromAccessKey(accessKey)
	if err != nil {
		t.Fatalf("createDialerFromAccessKey failed: %v", err)
	}

	if streamDialer == nil {
		t.Error("StreamDialer should not be nil")
	}

	if packetDialer == nil {
		t.Error("PacketDialer should not be nil")
	}

	t.Logf("Successfully created dialers from access key")
}

func TestCreateDialerFromConfig_NestedTransport(t *testing.T) {
	// Test with nested transport (TLS over Shadowsocks)
	// Note: TLS only supports stream dialer, not packet dialer
	accessKey := "tls://example.com:443|ss://aes-128-gcm:testpassword@server.com:8388"

	cfg, err := ParseAccessKey(accessKey)
	if err != nil {
		t.Fatalf("ParseAccessKey failed: %v", err)
	}

	streamDialer, packetDialer, err := createDialerFromConfig(cfg)
	if err != nil {
		t.Fatalf("createDialerFromConfig failed: %v", err)
	}

	if streamDialer == nil {
		t.Error("StreamDialer should not be nil")
	}

	// Packet dialer might be nil for TLS transport, which is expected
	if packetDialer == nil {
		t.Logf("PacketDialer is nil (expected for TLS transport)")
	} else {
		t.Logf("PacketDialer created successfully")
	}

	t.Logf("Successfully created stream dialer from nested transport config")
}

func TestCreateDialerFromConfig_NilConfig(t *testing.T) {
	_, _, err := createDialerFromConfig(nil)
	if err == nil {
		t.Error("Expected error for nil config")
	}
}

// Note: We don't test actual connection here as it would require a real server.
// The dialers are created successfully, which is what we're testing.
func TestCreateDialerFromConfig_DialerTypes(t *testing.T) {
	cfg := &Config{
		Host:           "example.com",
		Port:           "8388",
		Method:         "aes-128-gcm",
		Password:       "testpassword",
		TransportConfig: "ss://aes-128-gcm:testpassword@example.com:8388",
	}

	streamDialer, packetDialer, err := createDialerFromConfig(cfg)
	if err != nil {
		t.Fatalf("createDialerFromConfig failed: %v", err)
	}

	// Verify dialers implement the expected interfaces
	// We can't directly check interfaces, but we can verify they're not nil
	if streamDialer == nil {
		t.Error("StreamDialer is nil")
	}

	if packetDialer == nil {
		t.Logf("PacketDialer is nil (might be expected for some transports)")
	}

	// We don't test actual connection as it requires a real server and would timeout
	t.Logf("Dialers created successfully - actual connection test skipped (requires real server)")
}


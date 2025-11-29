package mobilewrapper

import (
	"context"
	"fmt"

	"github.com/Jigsaw-Code/outline-sdk/transport"
	"github.com/Jigsaw-Code/outline-sdk/x/configurl"
)

// createDialerFromConfig creates StreamDialer and PacketDialer from a Config using Outline SDK.
// It uses configurl package to parse and create dialers from the transport config string.
// Note: Some transports (like TLS) only support StreamDialer, not PacketDialer.
// In such cases, packetDialer will be nil and no error will be returned.
func createDialerFromConfig(cfg *Config) (transport.StreamDialer, transport.PacketDialer, error) {
	if cfg == nil {
		return nil, nil, fmt.Errorf("config cannot be nil")
	}

	// Use Outline SDK's configurl to create dialers
	// NewDefaultProviders creates a ProviderContainer with all default providers registered
	providers := configurl.NewDefaultProviders()

	ctx := context.Background()

	// Create StreamDialer from transport config
	streamDialer, err := providers.NewStreamDialer(ctx, cfg.TransportConfig)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create stream dialer: %w", err)
	}

	// Create PacketDialer from transport config
	// Some transports don't support packet dialer, so we don't fail if this fails
	packetDialer, err := providers.NewPacketDialer(ctx, cfg.TransportConfig)
	if err != nil {
		// Log but don't fail - packet dialer is optional for some transports
		// Return stream dialer with nil packet dialer
		return streamDialer, nil, nil
	}

	return streamDialer, packetDialer, nil
}

// createDialerFromAccessKey is a convenience function that parses access key and creates dialers
func createDialerFromAccessKey(accessKey string) (transport.StreamDialer, transport.PacketDialer, error) {
	cfg, err := ParseAccessKey(accessKey)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse access key: %w", err)
	}

	return createDialerFromConfig(cfg)
}


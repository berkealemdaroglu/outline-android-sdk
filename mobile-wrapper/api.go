package mobilewrapper

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/Jigsaw-Code/outline-sdk/transport"
	"github.com/Jigsaw-Code/outline-sdk/x/configurl"
)

// Android log writer - Go log'ları Android logcat'e yazılacak
func init() {
	log.SetOutput(os.Stderr)
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}

// ConnectionCallback is a Go interface that will be mapped to a Java interface
// When using gomobile bind, this will be exposed as a Java interface that can be implemented in Java/Kotlin
type ConnectionCallback interface {
	OnConnected()
	OnDisconnected()
	OnError(err string)
}

var globalCallback ConnectionCallback

// StartVpn starts the VPN / local proxy and connects to the Outline server represented by accessKey.
// It should return an error if start failed.
//
// This function:
// 1. Parses the access key
// 2. Creates dialers from the config
// 3. Starts tun2socks with the dialers
// 4. Calls OnConnected() on the callback when ready
//
// Note: On Android, the TUN interface must be created separately using VpnService.
// After calling StartVpn, the app should create the TUN interface and call SetTunFileDescriptor
// with the TUN file descriptor.
func StartVpn(accessKey string, cb ConnectionCallback) (err error) {
	// Panic recovery
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[StartVpn] PANIC recovered: %v", r)
			err = fmt.Errorf("panic in StartVpn: %v", r)
			setState(StateError)
			if cb != nil {
				cb.OnError(fmt.Sprintf("Panic: %v", r))
			}
		}
	}()

	log.Printf("[StartVpn] Starting VPN with access key (length: %d)", len(accessKey))
	
	if accessKey == "" {
		err := fmt.Errorf("access key cannot be empty")
		log.Printf("[StartVpn] Error: %v", err)
		return err
	}

	if cb == nil {
		err := fmt.Errorf("callback cannot be nil")
		log.Printf("[StartVpn] Error: %v", err)
		return err
	}

	globalCallback = cb

	// Update state to connecting
	setState(StateConnecting)
	log.Printf("[StartVpn] State set to CONNECTING")

	// Parse access key
	log.Printf("[StartVpn] Parsing access key...")
	cfg, err := ParseAccessKey(accessKey)
	if err != nil {
		log.Printf("[StartVpn] ParseAccessKey failed: %v", err)
		setState(StateError)
		if cb != nil {
			cb.OnError(fmt.Sprintf("Failed to parse access key: %v", err))
		}
		return fmt.Errorf("failed to parse access key: %w", err)
	}
	log.Printf("[StartVpn] Access key parsed successfully: Host=%s, Port=%s", cfg.Host, cfg.Port)

	// Create dialers from config
	log.Printf("[StartVpn] Creating dialers from config...")
	streamDialer, packetDialer, err := createDialerFromConfig(cfg)
	if err != nil {
		log.Printf("[StartVpn] createDialerFromConfig failed: %v", err)
		setState(StateError)
		if cb != nil {
			cb.OnError(fmt.Sprintf("Failed to create dialers: %v", err))
		}
		return fmt.Errorf("failed to create dialers: %w", err)
	}
	log.Printf("[StartVpn] Dialers created: streamDialer=%v, packetDialer=%v", streamDialer != nil, packetDialer != nil)

	// Try to get PacketListener from configurl if packetDialer is nil
	var packetListener transport.PacketListener
	if packetDialer == nil {
		log.Printf("[StartVpn] packetDialer is nil, cannot proceed")
		setState(StateError)
		if cb != nil {
			cb.OnError("UDP support not available for this transport")
		}
		return fmt.Errorf("UDP support not available for this transport")
	}

	// Convert PacketDialer to PacketListener if needed
	// For now, we'll use a simple approach: create PacketListener from config
	log.Printf("[StartVpn] Creating PacketListener from config...")
	providers := configurl.NewDefaultProviders()
	ctx := context.Background()
	packetListener, err = providers.NewPacketListener(ctx, cfg.TransportConfig)
	if err != nil {
		log.Printf("[StartVpn] NewPacketListener failed: %v", err)
		setState(StateError)
		if cb != nil {
			cb.OnError(fmt.Sprintf("Failed to create packet listener: %v", err))
		}
		return fmt.Errorf("failed to create packet listener: %w", err)
	}
	log.Printf("[StartVpn] PacketListener created successfully")

	// Start tun2socks
	log.Printf("[StartVpn] Starting tun2socks...")
	err = startTunAndProxy(streamDialer, packetDialer, packetListener, cfg.TransportConfig)
	if err != nil {
		log.Printf("[StartVpn] startTunAndProxy failed: %v", err)
		setState(StateError)
		if cb != nil {
			cb.OnError(fmt.Sprintf("Failed to start TUN: %v", err))
		}
		return fmt.Errorf("failed to start TUN: %w", err)
	}
	log.Printf("[StartVpn] tun2socks started successfully")

	// Update state to connected
	setState(StateConnected)
	log.Printf("[StartVpn] State set to CONNECTED")

	// Notify callback
	if cb != nil {
		log.Printf("[StartVpn] Calling OnConnected() callback")
		cb.OnConnected()
		log.Printf("[StartVpn] OnConnected() callback completed")
	}

	log.Printf("[StartVpn] VPN started successfully")
	return nil
}

// StopVpn stops the currently running VPN / proxy.
func StopVpn() {
	log.Printf("[StopVpn] Stopping VPN...")
	
	// Update state
	currentState := getState()
	if currentState == StateDisconnected {
		log.Printf("[StopVpn] Already stopped")
		return // Already stopped
	}

	setState(StateDisconnected)
	log.Printf("[StopVpn] State set to DISCONNECTED")

	// Stop TUN device
	err := stopTun()
	if err != nil {
		log.Printf("[StopVpn] Error stopping TUN: %v", err)
		// Log error but continue
		if globalCallback != nil {
			globalCallback.OnError(fmt.Sprintf("Error stopping TUN: %v", err))
		}
	} else {
		log.Printf("[StopVpn] TUN device stopped successfully")
	}

	// Notify callback
	if globalCallback != nil {
		log.Printf("[StopVpn] Calling OnDisconnected() callback")
		globalCallback.OnDisconnected()
	}

	globalCallback = nil
	log.Printf("[StopVpn] VPN stopped successfully")
}

// GetState returns a high-level connection state string, e.g., "connected", "disconnected"
func GetState() string {
	return getState().String()
}


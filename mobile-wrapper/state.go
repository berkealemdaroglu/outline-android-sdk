package mobilewrapper

import "sync"

// State represents the VPN connection state
type State int

const (
	// StateDisconnected means VPN is not running
	StateDisconnected State = iota
	// StateConnecting means VPN is starting up
	StateConnecting
	// StateConnected means VPN is running and connected
	StateConnected
	// StateError means VPN encountered an error
	StateError
)

// String returns a string representation of the state
func (s State) String() string {
	switch s {
	case StateDisconnected:
		return "disconnected"
	case StateConnecting:
		return "connecting"
	case StateConnected:
		return "connected"
	case StateError:
		return "error"
	default:
		return "unknown"
	}
}

// stateManager manages the VPN connection state
type stateManager struct {
	mu    sync.RWMutex
	state State
}

var globalState = &stateManager{
	state: StateDisconnected,
}

// getState returns the current state
func getState() State {
	globalState.mu.RLock()
	defer globalState.mu.RUnlock()
	return globalState.state
}

// setState updates the state
func setState(newState State) {
	globalState.mu.Lock()
	defer globalState.mu.Unlock()
	globalState.state = newState
}


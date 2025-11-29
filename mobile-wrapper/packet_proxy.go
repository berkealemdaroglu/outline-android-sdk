package mobilewrapper

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"
	"net"
	"net/netip"
	"time"

	"github.com/Jigsaw-Code/outline-sdk/network"
	"github.com/Jigsaw-Code/outline-sdk/transport"
	"github.com/Jigsaw-Code/outline-sdk/x/configurl"
)

// outlinePacketProxy wraps a PacketProxy with DNS interception and truncate fallback support.
// This matches Outline's implementation for DNS handling.
type outlinePacketProxy struct {
	network.DelegatePacketProxy

	remote, forward, truncate network.PacketProxy
	remotePl                  transport.PacketListener
	remoteDNS                 netip.AddrPort
	
	// Callback for network changes - matches Outline's NotifyNetworkChanged pattern
	onNetworkChanged func()
}

// NewSession implements PacketProxy.NewSession to add logging.
// This will be called by lwip2transport UDP handler when DNS queries arrive.
// IMPORTANT: This method MUST be called for UDP DNS queries to be intercepted.
func (opp *outlinePacketProxy) NewSession(resp network.PacketResponseReceiver) (network.PacketRequestSender, error) {
	log.Printf("[outlinePacketProxy] NewSession called - UDP packet detected! resp=%v", resp != nil)
	// DelegatePacketProxy will forward to the current proxy (truncate or forward)
	// This is the entry point for all UDP packets including DNS queries
	sender, err := opp.DelegatePacketProxy.NewSession(resp)
	if err != nil {
		log.Printf("[outlinePacketProxy] NewSession failed: %v", err)
		return nil, err
	}
	log.Printf("[outlinePacketProxy] NewSession created successfully - UDP session established")
	return sender, nil
}

// newOutlinePacketProxy creates a new outlinePacketProxy with DNS interception support.
// This matches Outline's implementation: intercepts DNS at link-local address and forwards to remote resolver.
func newOutlinePacketProxy(transportConfig string) (*outlinePacketProxy, error) {
	opp := &outlinePacketProxy{}

	// Randomly select a DNS resolver for the VPN session
	opp.remoteDNS = outlineDNSResolvers[rand.IntN(len(outlineDNSResolvers))]
	log.Printf("[newOutlinePacketProxy] Selected DNS resolver: %s", opp.remoteDNS)

	// Create remote packet listener from transport config
	var err error
	if opp.remotePl, err = configurl.NewDefaultProviders().NewPacketListener(context.TODO(), transportConfig); err != nil {
		return nil, fmt.Errorf("failed to create UDP packet listener: %w", err)
	}

	// Create remote packet proxy from listener
	if opp.remote, err = network.NewPacketProxyFromPacketListener(opp.remotePl); err != nil {
		return nil, fmt.Errorf("failed to create UDP packet proxy: %w", err)
	}

	// Create forward packet proxy - intercepts DNS queries to link-local address and forwards to remote resolver
	if opp.forward, err = wrapForwardPacketProxy(opp.remote, linkLocalDNS, opp.remoteDNS); err != nil {
		return nil, fmt.Errorf("failed to create forward packet proxy: %w", err)
	}

	// Create DNS truncate proxy - intercepts DNS queries to link-local address and truncates them
	// IMPORTANT: Use opp.remote (base PacketProxy) for truncate wrapper, not a new PacketProxy
	// This matches Outline's implementation: ppTrunc uses ppBase (network.NewPacketProxyFromPacketListener)
	if opp.truncate, err = wrapTruncatePacketProxy(opp.remote, linkLocalDNS); err != nil {
		return nil, fmt.Errorf("failed to wrap truncate packet proxy: %w", err)
	}

	// Create delegate packet proxy with truncate as default (will switch to forward if UDP works)
	// IMPORTANT: DelegatePacketProxy wraps the truncate proxy, so NewSession will be called on truncate
	if opp.DelegatePacketProxy, err = network.NewDelegatePacketProxy(opp.truncate); err != nil {
		return nil, fmt.Errorf("failed to create delegate UDP proxy: %w", err)
	}
	log.Printf("[newOutlinePacketProxy] DelegatePacketProxy created with truncate as default")

	// Set up onNetworkChanged callback - matches Outline's implementation
	// This callback will be called when network changes, and it will check UDP connectivity
	// and switch between forward and truncate modes dynamically
	opp.onNetworkChanged = func() {
		go func() {
			log.Printf("[onNetworkChanged] Network changed, checking UDP connectivity...")
			err := checkUDPConnectivity(opp.remotePl)
			if err == nil {
				log.Printf("[onNetworkChanged] UDP is healthy, switching to forward mode")
				if setErr := opp.SetProxy(opp.forward); setErr != nil {
					log.Printf("[onNetworkChanged] Failed to switch to forward mode: %v", setErr)
				}
			} else {
				log.Printf("[onNetworkChanged] UDP is not healthy, using truncate mode. Error: %v", err)
				if setErr := opp.SetProxy(opp.truncate); setErr != nil {
					log.Printf("[onNetworkChanged] Failed to switch to truncate mode: %v", setErr)
				}
			}
		}()
	}

	log.Printf("[newOutlinePacketProxy] Created outlinePacketProxy with DNS interception (link-local: %s)", linkLocalDNS)

	return opp, nil
}

// NotifyNetworkChanged triggers the network change callback to re-check UDP connectivity.
// This matches Outline's Client.NotifyNetworkChanged() pattern.
func (proxy *outlinePacketProxy) NotifyNetworkChanged() {
	if proxy.onNetworkChanged != nil {
		proxy.onNetworkChanged()
	}
}

// testConnectivityAndRefresh tests UDP connectivity and switches to appropriate proxy.
// This matches Outline's approach: check UDP connectivity and switch between forward and truncate modes.
func (proxy *outlinePacketProxy) testConnectivityAndRefresh() error {
	log.Printf("[testConnectivityAndRefresh] Testing UDP connectivity...")

	// Test UDP connectivity using PacketListener
	// This matches Outline's CheckUDPConnectivity approach
	err := checkUDPConnectivity(proxy.remotePl)
	if err != nil {
		log.Printf("[testConnectivityAndRefresh] UDP connectivity check failed, using DNS truncate mode. Error: %v", err)
		// UDP not available, use truncate mode (forces TCP)
		return proxy.SetProxy(proxy.truncate)
	} else {
		log.Printf("[testConnectivityAndRefresh] UDP connectivity check passed, using DNS forward mode")
		// UDP available, use forward mode (forwards DNS queries to remote resolver)
		return proxy.SetProxy(proxy.forward)
	}
}

// checkUDPConnectivity checks whether the given PacketListener can relay UDP traffic.
// This matches Outline's connectivity.CheckUDPConnectivity approach.
func checkUDPConnectivity(pl transport.PacketListener) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	conn, err := pl.ListenPacket(ctx)
	if err != nil {
		return fmt.Errorf("failed to listen for UDP packets: %w", err)
	}
	defer conn.Close()

	// Test DNS query to 1.1.1.1:53
	resolverAddr := netip.MustParseAddrPort("1.1.1.1:53")
	dnsQuery := getDNSRequest()

	// Try multiple times (up to 4 attempts) like Outline does
	maxAttempts := 4
	for attempt := 0; attempt < maxAttempts; attempt++ {
		conn.SetDeadline(time.Now().Add(2 * time.Second))
		_, err = conn.WriteTo(dnsQuery, net.UDPAddrFromAddrPort(resolverAddr))
		if err != nil {
			log.Printf("[checkUDPConnectivity] Attempt %d: failed to write DNS query: %v", attempt+1, err)
			continue
		}

		buf := make([]byte, 512)
		n, addr, err := conn.ReadFrom(buf)
		if err != nil {
			log.Printf("[checkUDPConnectivity] Attempt %d: failed to read DNS response: %v", attempt+1, err)
			continue
		}
		if n == 0 {
			log.Printf("[checkUDPConnectivity] Attempt %d: empty DNS response", attempt+1)
			continue
		}
		if addr.String() != resolverAddr.String() {
			log.Printf("[checkUDPConnectivity] Attempt %d: DNS response from unexpected address: %s (expected: %s)", attempt+1, addr, resolverAddr)
			continue
		}

		log.Printf("[checkUDPConnectivity] UDP connectivity check passed on attempt %d", attempt+1)
		return nil
	}

	return fmt.Errorf("UDP connectivity check failed after %d attempts", maxAttempts)
}

// getDNSRequest returns a simple DNS query packet for testing connectivity.
func getDNSRequest() []byte {
	return []byte{
		0, 0, // [0-1]   query ID
		1, 0, // [2-3]   flags; byte[2] = 1 for recursion desired (RD).
		0, 1, // [4-5]   QDCOUNT (number of queries)
		0, 0, // [6-7]   ANCOUNT (number of answers)
		0, 0, // [8-9]   NSCOUNT (number of name server records)
		0, 0, // [10-11] ARCOUNT (number of additional records)
		3, 'c', 'o', 'm',
		0,    // null terminator of FQDN (root TLD)
		0, 1, // QTYPE, set to A
		0, 1, // QCLASS, set to 1 = IN (Internet)
	}
}


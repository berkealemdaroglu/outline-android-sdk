package mobilewrapper

import (
	"context"
	"errors"
	"log"
	"net"
	"net/netip"

	"github.com/Jigsaw-Code/outline-sdk/network"
	"github.com/Jigsaw-Code/outline-sdk/transport"
)

// Link-local DNS address used for DNS interception
// This matches Outline's approach: https://github.com/Jigsaw-Code/outline-apps/blob/master/client/go/outline/config/outline_dns_intercept.go
var linkLocalDNS = netip.MustParseAddrPort("169.254.113.53:53")

// Public DNS resolvers that the VPN can use
var outlineDNSResolvers = []netip.AddrPort{
	netip.MustParseAddrPort("1.1.1.1:53"),        // Cloudflare
	netip.MustParseAddrPort("9.9.9.9:53"),        // Quad9
	netip.MustParseAddrPort("208.67.222.222:53"), // OpenDNS
	netip.MustParseAddrPort("208.67.220.220:53"), // OpenDNS
}

// isEquivalentAddrPort checks if two AddrPort values are equivalent (same IP and port).
// This matches Outline's implementation: uses Unmap() to handle IPv6-mapped IPv4 addresses.
func isEquivalentAddrPort(addr1, addr2 netip.AddrPort) bool {
	return addr1.Addr().Unmap() == addr2.Addr().Unmap() && addr1.Port() == addr2.Port()
}

// forwardPacketProxy wraps another PacketProxy to intercept and redirect DNS packets.
type forwardPacketProxy struct {
	base          network.PacketProxy
	local, resolv netip.AddrPort
}

type forwardPacketReqSender struct {
	network.PacketRequestSender
	fpp *forwardPacketProxy
}

type forwardPacketRespReceiver struct {
	network.PacketResponseReceiver
	fpp *forwardPacketProxy
}

var _ network.PacketProxy = (*forwardPacketProxy)(nil)

// wrapForwardPacketProxy creates a PacketProxy to intercept and redirect UDP based DNS packets.
// It intercepts all packets to `localAddr` and redirects them to `resolverAddr` via the `base` PacketProxy.
func wrapForwardPacketProxy(base network.PacketProxy, localAddr, resolverAddr netip.AddrPort) (network.PacketProxy, error) {
	if base == nil {
		return nil, errors.New("base PacketProxy must be provided")
	}
	return &forwardPacketProxy{
		base:   base,
		local:  localAddr,
		resolv: resolverAddr,
	}, nil
}

// NewSession implements PacketProxy.NewSession.
// This is called when a UDP packet arrives - we intercept DNS queries here.
func (fpp *forwardPacketProxy) NewSession(resp network.PacketResponseReceiver) (_ network.PacketRequestSender, err error) {
	log.Printf("[forwardPacketProxy] NewSession called - UDP packet arrived, DNS interception active (local=%s, remote=%s)", fpp.local, fpp.resolv)
	base, err := fpp.base.NewSession(&forwardPacketRespReceiver{resp, fpp})
	if err != nil {
		log.Printf("[forwardPacketProxy] NewSession failed: %v", err)
		return nil, err
	}
	log.Printf("[forwardPacketProxy] NewSession created successfully - ready to intercept DNS queries")
	return &forwardPacketReqSender{base, fpp}, nil
}

// WriteTo intercepts outgoing DNS request packets.
// If a packet is destined for the local resolver, it remaps the destination to the remote resolver.
func (req *forwardPacketReqSender) WriteTo(p []byte, destination netip.AddrPort) (int, error) {
	if isEquivalentAddrPort(destination, req.fpp.local) {
		log.Printf("[forwardPacketReqSender] Intercepting DNS query to %s, redirecting to %s", destination, req.fpp.resolv)
		destination = req.fpp.resolv
	}
	return req.PacketRequestSender.WriteTo(p, destination)
}

// WriteFrom intercepts incoming DNS response packets.
// If a packet is received from the remote resolver, it remaps the source address to be the local resolver.
func (resp *forwardPacketRespReceiver) WriteFrom(p []byte, source net.Addr) (int, error) {
	if addr, ok := source.(*net.UDPAddr); ok && isEquivalentAddrPort(addr.AddrPort(), resp.fpp.resolv) {
		log.Printf("[forwardPacketRespReceiver] Intercepting DNS response from %s, remapping to %s", addr, resp.fpp.local)
		source = net.UDPAddrFromAddrPort(resp.fpp.local)
	}
	return resp.PacketResponseReceiver.WriteFrom(p, source)
}

// wrapForwardStreamDialer creates a StreamDialer to intercept and redirect TCP based DNS connections.
// It intercepts all TCP connection for `localIP:53` and redirects them to `resolverAddr` via the `base` StreamDialer.
func wrapForwardStreamDialer(base transport.StreamDialer, localAddr, resolverAddr netip.AddrPort) (transport.StreamDialer, error) {
	if base == nil {
		return nil, errors.New("base StreamDialer must be provided")
	}
	return transport.FuncStreamDialer(func(ctx context.Context, addr string) (transport.StreamConn, error) {
		log.Printf("[wrapForwardStreamDialer] DialStream called with addr=%s", addr)
		if dst, err := netip.ParseAddrPort(addr); err == nil && isEquivalentAddrPort(dst, localAddr) {
			log.Printf("[wrapForwardStreamDialer] ✅ TCP DNS INTERCEPTED! Redirecting %s -> %s", addr, resolverAddr)
			addr = resolverAddr.String()
		} else {
			log.Printf("[wrapForwardStreamDialer] Non-DNS TCP connection to %s (localAddr=%s)", addr, localAddr)
		}
		conn, err := base.DialStream(ctx, addr)
		if err != nil {
			log.Printf("[wrapForwardStreamDialer] DialStream error: %v", err)
		} else {
			log.Printf("[wrapForwardStreamDialer] DialStream success: %s", addr)
		}
		return conn, err
	}), nil
}


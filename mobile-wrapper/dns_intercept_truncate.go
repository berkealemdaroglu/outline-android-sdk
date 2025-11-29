package mobilewrapper

import (
	"errors"
	"fmt"
	"log"
	"net/netip"

	"github.com/Jigsaw-Code/outline-sdk/network"
	"github.com/Jigsaw-Code/outline-sdk/network/dnstruncate"
)

// truncatePacketProxy wraps a DNS truncate PacketProxy to intercept DNS queries at a specific address.
type truncatePacketProxy struct {
	network.PacketProxy
	trunc network.PacketProxy
	local netip.AddrPort
}

type truncatePacketReqSender struct {
	network.PacketRequestSender
	trunc network.PacketRequestSender
	local netip.AddrPort
}

// wrapTruncatePacketProxy creates a PacketProxy to intercept UDP-based DNS packets and force a TCP retry.
// It intercepts all packets to `localAddr` and returns an immediate truncated response,
// prompting the OS to retry the query over TCP.
// All other UDP packets are passed through to the `base` PacketProxy.
// This matches Outline's implementation: uses base PacketProxy for non-DNS traffic and truncate for DNS.
func wrapTruncatePacketProxy(base network.PacketProxy, localAddr netip.AddrPort) (network.PacketProxy, error) {
	if base == nil {
		return nil, errors.New("base PacketProxy must be provided")
	}
	// Create DNS truncate PacketProxy - this will handle DNS queries to localAddr
	trunc, err := dnstruncate.NewPacketProxy()
	if err != nil {
		return nil, fmt.Errorf("failed to create the underlying DNS truncate PacketProxy: %w", err)
	}
	return &truncatePacketProxy{
		PacketProxy: base,
		trunc:       trunc,
		local:       localAddr,
	}, nil
}

// NewSession implements PacketProxy.NewSession.
// This is called when a UDP packet arrives - we intercept DNS queries here.
func (tpp *truncatePacketProxy) NewSession(resp network.PacketResponseReceiver) (_ network.PacketRequestSender, err error) {
	log.Printf("[truncatePacketProxy] NewSession called - UDP packet arrived, DNS truncation active (local=%s)", tpp.local)
	base, err := tpp.PacketProxy.NewSession(resp)
	if err != nil {
		log.Printf("[truncatePacketProxy] NewSession base failed: %v", err)
		return nil, err
	}
	trunc, err := tpp.trunc.NewSession(resp)
	if err != nil {
		log.Printf("[truncatePacketProxy] NewSession trunc failed: %v", err)
		return nil, err
	}
	log.Printf("[truncatePacketProxy] NewSession created successfully - ready to intercept and truncate DNS queries")
	return &truncatePacketReqSender{base, trunc, tpp.local}, nil
}

// WriteTo checks if the packet is a DNS query to the local intercept address.
// If so, it truncates the packet. Otherwise, it passes it to the base proxy.
func (req *truncatePacketReqSender) WriteTo(p []byte, destination netip.AddrPort) (int, error) {
	if isEquivalentAddrPort(destination, req.local) {
		log.Printf("[truncatePacketReqSender] Intercepting DNS query to %s, sending truncated response", destination)
		return req.trunc.WriteTo(p, destination)
	}
	return req.PacketRequestSender.WriteTo(p, destination)
}

// Close ensures all underlying PacketRequestSenders are closed properly.
func (req *truncatePacketReqSender) Close() (err error) {
	err = req.PacketRequestSender.Close()
	req.trunc.Close()
	return
}

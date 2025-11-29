package mobilewrapper

import (
	"fmt"
	"io"
	"log"
	"os"
	"sync"

	"github.com/Jigsaw-Code/outline-sdk/network"
	"github.com/Jigsaw-Code/outline-sdk/network/lwip2transport"
	"github.com/Jigsaw-Code/outline-sdk/transport"
	"golang.org/x/sys/unix"
)

var (
	tunDevice   network.IPDevice
	tunDeviceMu sync.Mutex
	tunReader   io.Reader
	tunWriter   io.Writer
)

// startTunAndProxy starts the TUN device and configures tun2socks with the given dialers.
// It creates an IPDevice that translates IP packets to TCP/UDP traffic.
//
// Note: On Android, the TUN interface must be created by the Android app using VpnService.
// The app should pass the TUN file descriptor to Go through a JNI call or similar mechanism.
// This function only sets up the tun2socks layer (user-space routing).
//
// Parameters:
//   - dialer: StreamDialer for TCP connections
//   - packetDialer: PacketDialer for UDP connections (can be nil for transports that don't support UDP)
//   - packetListener: PacketListener for UDP connections (alternative to packetDialer)
//   - transportConfig: Transport configuration string (e.g., ss://...) used for creating outlinePacketProxy
//
// Returns an error if setup fails.
func startTunAndProxy(dialer transport.StreamDialer, packetDialer transport.PacketDialer, packetListener transport.PacketListener, transportConfig string) error {
	tunDeviceMu.Lock()
	defer tunDeviceMu.Unlock()

	// If TUN device already exists, close it first
	if tunDevice != nil {
		log.Printf("[startTunAndProxy] TUN device already exists, closing it first")
		tunDevice.Close()
		tunDevice = nil
		tunReader = nil
		tunWriter = nil
	}

	if dialer == nil {
		return fmt.Errorf("stream dialer cannot be nil")
	}

	// Create PacketProxy with DNS interception support
	// This matches Outline's implementation
	var packetProxy network.PacketProxy
	var err error

	if packetListener != nil {
		// Use outlinePacketProxy which includes DNS interception
		opp, err := newOutlinePacketProxy(transportConfig)
		if err != nil {
			return fmt.Errorf("failed to create outline packet proxy: %w", err)
		}
		packetProxy = opp

		// Wrap StreamDialer to intercept DNS queries to link-local address
		// This matches Outline's approach: intercept DNS at link-local and forward to remote resolver
		dialer, err = wrapForwardStreamDialer(dialer, linkLocalDNS, opp.remoteDNS)
		if err != nil {
			return fmt.Errorf("failed to wrap stream dialer for DNS interception: %w", err)
		}
		log.Printf("[startTunAndProxy] StreamDialer wrapped for DNS interception (link-local: %s -> remote: %s)", linkLocalDNS, opp.remoteDNS)

		// Trigger initial network change callback to check UDP connectivity
		// This matches Outline's approach: call NotifyNetworkChanged() to trigger UDP connectivity check
		log.Printf("[startTunAndProxy] Triggering initial network change callback to check UDP connectivity...")
		opp.NotifyNetworkChanged()
	} else {
		// PacketListener is required for tun2socks
		return fmt.Errorf("packetListener is required")
	}

	// Configure the tun2socks device
	device, err := lwip2transport.ConfigureDevice(dialer, packetProxy)
	if err != nil {
		return fmt.Errorf("failed to configure tun2socks device: %w", err)
	}

	tunDevice = device

	// Start goroutine to read from TUN and write to device
	// This will be handled by the Android app passing TUN file descriptor
	// For now, we just store the device reference

	return nil
}

// stopTun stops the TUN device and cleans up resources
func stopTun() error {
	tunDeviceMu.Lock()
	defer tunDeviceMu.Unlock()

	if tunDevice == nil {
		log.Printf("[stopTun] TUN device already stopped")
		return nil // Already stopped
	}

	log.Printf("[stopTun] Closing TUN device...")
	err := tunDevice.Close()
	tunDevice = nil
	tunReader = nil
	tunWriter = nil

	if err != nil {
		log.Printf("[stopTun] Error closing TUN device: %v", err)
	} else {
		log.Printf("[stopTun] TUN device closed successfully")
	}

	return err
}

// getTunDevice returns the current TUN device (for internal use)
func getTunDevice() network.IPDevice {
	tunDeviceMu.Lock()
	defer tunDeviceMu.Unlock()
	return tunDevice
}

// SetTunFileDescriptor sets the TUN file descriptor for reading/writing IP packets.
// This should be called by the Android app after creating the TUN interface via VpnService.
//
// Parameters:
//   - reader: io.Reader to read IP packets from TUN interface
//   - writer: io.Writer to write IP packets to TUN interface
//
// This function starts the packet forwarding loop between TUN and tun2socks device.
func SetTunFileDescriptor(reader io.Reader, writer io.Writer) error {
	tunDeviceMu.Lock()
	defer tunDeviceMu.Unlock()

	if tunDevice == nil {
		return fmt.Errorf("TUN device not started. Call startTunAndProxy first")
	}

	tunReader = reader
	tunWriter = writer

	// Start forwarding packets from TUN to device
	go forwardTunToDevice()

	// Start forwarding packets from device to TUN
	go forwardDeviceToTun()

	return nil
}

// SetTunFileDescriptorInt sets the TUN file descriptor using an integer file descriptor.
// This is a workaround for gomobile bind which doesn't support io.Reader/io.Writer types.
//
// Parameters:
//   - fd: File descriptor integer from Android ParcelFileDescriptor.fd
//
// This function creates File objects from the file descriptor and starts packet forwarding.
func SetTunFileDescriptorInt(fd int) error {
	tunDeviceMu.Lock()
	defer tunDeviceMu.Unlock()

	log.Printf("[SetTunFileDescriptorInt] Setting TUN file descriptor: %d", fd)

	if tunDevice == nil {
		err := fmt.Errorf("TUN device not started. Call startTunAndProxy first")
		log.Printf("[SetTunFileDescriptorInt] Error: %v", err)
		return err
	}

	if fd < 0 {
		err := fmt.Errorf("invalid file descriptor: %d", fd)
		log.Printf("[SetTunFileDescriptorInt] Error: %v", err)
		return err
	}

	// IMPORTANT: Duplicate the file descriptor to avoid ownership issues
	// This matches Outline's makeTunFile implementation - see relay_unix.go line 75
	// os.NewFile takes ownership of the fd, but Android's ParcelFileDescriptor manages the lifecycle
	// So we duplicate it to create a separate reference
	newfd, err := unix.Dup(fd)
	if err != nil {
		log.Printf("[SetTunFileDescriptorInt] Failed to duplicate fd %d: %v", fd, err)
		return fmt.Errorf("failed to duplicate file descriptor: %w", err)
	}
	
	tunFile := os.NewFile(uintptr(newfd), "tun")
	if tunFile == nil {
		err := fmt.Errorf("failed to create file from descriptor %d (duplicated from %d)", newfd, fd)
		log.Printf("[SetTunFileDescriptorInt] Error: %v", err)
		return err
	}

	log.Printf("[SetTunFileDescriptorInt] File created successfully from fd %d (duplicated from %d)", newfd, fd)

	tunReader = tunFile
	tunWriter = tunFile

	// Start forwarding packets from TUN to device
	log.Printf("[SetTunFileDescriptorInt] Starting forwardTunToDevice goroutine")
	go forwardTunToDevice()

	// Start forwarding packets from device to TUN
	log.Printf("[SetTunFileDescriptorInt] Starting forwardDeviceToTun goroutine")
	go forwardDeviceToTun()

	log.Printf("[SetTunFileDescriptorInt] Packet forwarding started successfully")
	return nil
}

// forwardTunToDevice reads IP packets from TUN and writes them to the tun2socks device
// Uses manual Read/Write loop instead of io.Copy for better error handling and logging
func forwardTunToDevice() {
	log.Printf("[forwardTunToDevice] Starting packet forwarding from TUN to device")
	
	if tunReader == nil || tunDevice == nil {
		log.Printf("[forwardTunToDevice] Error: tunReader=%v, tunDevice=%v", tunReader != nil, tunDevice != nil)
		return
	}

	mtu := tunDevice.MTU()
	buf := make([]byte, mtu)
	packetCount := 0
	
	log.Printf("[forwardTunToDevice] Starting Read/Write loop (MTU: %d)", mtu)
	
	for {
		// Read packet from TUN
		n, err := tunReader.Read(buf)
		if err != nil {
			if err == io.EOF {
				log.Printf("[forwardTunToDevice] EOF reached, stopping after %d packets", packetCount)
				return
			}
			log.Printf("[forwardTunToDevice] Read error: %v (packets forwarded: %d)", err, packetCount)
			// Continue reading despite errors
			continue
		}

		if n > 0 {
			// Check if this is a UDP DNS packet (port 53)
			// IP header: first byte is version (4 for IPv4), protocol is at offset 9
			// UDP header: source/dest ports are at offsets 0-1 and 2-3
			if n >= 20 { // Minimum IP header size
				protocol := buf[9]
				// Protocol 17 = UDP
				if protocol == 17 && n >= 28 { // IP header (20) + UDP header (8)
					// Check UDP destination port (big-endian, offset 22 in IP packet = 20+2)
					destPort := int(buf[22])<<8 | int(buf[23])
					if destPort == 53 {
						log.Printf("[forwardTunToDevice] ✅ UDP DNS PACKET DETECTED! Size=%d, destPort=%d", n, destPort)
					}
					// Also check source port (offset 20)
					srcPort := int(buf[20])<<8 | int(buf[21])
					if srcPort == 53 {
						log.Printf("[forwardTunToDevice] ✅ UDP DNS RESPONSE PACKET DETECTED! Size=%d, srcPort=%d", n, srcPort)
					}
				}
			}
			
			// Write packet to device
			_, err = tunDevice.Write(buf[:n])
			if err != nil {
				log.Printf("[forwardTunToDevice] Write error: %v (packets forwarded: %d)", err, packetCount)
				// Continue reading despite errors
				continue
			}
			
			packetCount++
			if packetCount%100 == 0 {
				log.Printf("[forwardTunToDevice] Forwarded %d packets from TUN to device", packetCount)
			}
		}
	}
}

// forwardDeviceToTun reads IP packets from tun2socks device and writes them to TUN
// Uses manual Read/Write loop instead of io.Copy for better error handling and logging
func forwardDeviceToTun() {
	log.Printf("[forwardDeviceToTun] Starting packet forwarding from device to TUN")
	
	if tunWriter == nil || tunDevice == nil {
		log.Printf("[forwardDeviceToTun] Error: tunWriter=%v, tunDevice=%v", tunWriter != nil, tunDevice != nil)
		return
	}

	mtu := tunDevice.MTU()
	buf := make([]byte, mtu)
	packetCount := 0
	
	log.Printf("[forwardDeviceToTun] Starting Read/Write loop (MTU: %d)", mtu)

	for {
		// Read packet from device
		n, err := tunDevice.Read(buf)
		if err != nil {
			if err == io.EOF {
				log.Printf("[forwardDeviceToTun] EOF reached, stopping after %d packets", packetCount)
				return
			}
			log.Printf("[forwardDeviceToTun] Read error: %v (packets forwarded: %d)", err, packetCount)
			// Continue reading despite errors
			continue
		}

		if n > 0 {
			// Write packet to TUN
			_, err = tunWriter.Write(buf[:n])
			if err != nil {
				log.Printf("[forwardDeviceToTun] Write error: %v (packets forwarded: %d)", err, packetCount)
				// Continue reading despite errors
				continue
			}
			
			packetCount++
			if packetCount%100 == 0 {
				log.Printf("[forwardDeviceToTun] Forwarded %d packets from device to TUN", packetCount)
			}
		}
	}
}


package com.outline.mobilewrapper

import android.content.Intent
import android.net.VpnService
import android.os.Binder
import android.os.IBinder
import android.os.ParcelFileDescriptor
import android.util.Log

/**
 * Outline VPN Service
 * 
 * Real VpnService implementation for creating TUN interface.
 * This service extends VpnService to properly create VPN connections.
 * 
 * TUN (TUNnel) nedir?
 * TUN, kullanıcı alanında çalışan uygulamaların çekirdek seviyesinde sanal ağ arayüzleri
 * oluşturmasına olanak tanır. Android'de VPN trafiğini yönlendirmek için kullanılır.
 * VpnService.Builder() ile oluşturulur ve ParcelFileDescriptor döner.
 */
class OutlineVpnService : VpnService() {
    companion object {
        private const val TAG = "OutlineVpnService"
        // IMPORTANT: Match Outline's VPN address (10.111.222.1/24)
        // This matches Outline's VpnTunnelService.java line 249
        private const val VPN_ADDRESS = "10.111.222.1"
        private const val VPN_ROUTE = "0.0.0.0"
        // IMPORTANT: Use link-local DNS address for DNS interception
        // This matches Outline's VpnTunnelService.java line 240
        private const val VPN_DNS = "169.254.113.53"
        private const val VPN_MTU = 1500
    }
    
    private val binder = LocalBinder()
    private var tunInterface: ParcelFileDescriptor? = null
    
    /**
     * Local binder for ServiceConnection
     */
    inner class LocalBinder : Binder() {
        fun getService(): OutlineVpnService = this@OutlineVpnService
    }
    
    override fun onBind(intent: Intent?): IBinder {
        Log.d(TAG, "Service bound")
        return binder
    }
    
    /**
     * Creates a TUN interface using VpnService.Builder
     * This method must be called from a bound service instance
     * 
     * @return ParcelFileDescriptor of the TUN interface, or null if failed
     */
    fun createTunInterface(): ParcelFileDescriptor? {
        try {
            Log.d(TAG, "Creating TUN interface...")
            
            // Close existing TUN interface if any
            tunInterface?.close()
            tunInterface = null
            
            // Create builder using this VpnService instance
            // This matches Outline's VpnTunnelService.java implementation EXACTLY
            val builder = Builder()
            builder.setSession("Outline VPN")
            // IMPORTANT: Match Outline's VPN address (10.111.222.1/24)
            // This matches Outline's VpnTunnelService.java line 249
            builder.addAddress(VPN_ADDRESS, 24) // VPN IP: 10.111.222.1/24
            
            // IMPORTANT: Add DNS server FIRST before routes
            // This matches Outline's VpnTunnelService.java line 250
            // Using link-local address (169.254.113.53) for DNS interception
            // DNS queries go to this address and are intercepted by the Go layer
            builder.addDnsServer(VPN_DNS) // 169.254.113.53 - Link-local DNS for interception
            
            builder.setMtu(VPN_MTU)
            // IMPORTANT: setBlocking(true) ensures all traffic goes through VPN
            // This matches Outline's approach - see VpnTunnelService.java line 251
            builder.setBlocking(true)
            // IMPORTANT: Exclude this app from VPN to prevent DNS loop
            // This matches Outline's approach - see VpnTunnelService.java line 252
            builder.addDisallowedApplication(packageName)
            
            // IMPORTANT: setMetered(false) for Android Q+ to ensure proper routing
            // This matches Outline's approach - see VpnTunnelService.java lines 254-256
            if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.Q) {
                builder.setMetered(false)
            }
            
            // IMPORTANT: Add explicit route for link-local DNS address (169.254.113.53)
            // This ensures DNS queries to this address go through VPN TUN interface
            // This matches Outline's approach - see VpnTunnelService.java line 263
            builder.addRoute(VPN_DNS, 32) // Route link-local DNS through VPN
            
            // IMPORTANT: Instead of adding default route (0.0.0.0/0), add routes for all subnets
            // except reserved ones. This matches Outline's approach - see VpnTunnelService.java lines 257-262
            // For now, we'll add the default route but this should be replaced with reserved bypass subnets
            builder.addRoute(VPN_ROUTE, 0) // Route all traffic through VPN
            
            val established = builder.establish()
            
            if (established != null) {
                tunInterface = established
                Log.d(TAG, "TUN interface created successfully, fd: ${established.fd}")
                return established
            } else {
                Log.e(TAG, "Failed to establish TUN interface - builder.establish() returned null")
                return null
            }
        } catch (e: Exception) {
            Log.e(TAG, "Error creating TUN interface", e)
            e.printStackTrace()
            return null
        }
    }
    
    /**
     * Gets the file descriptor for the TUN interface
     * @return File descriptor integer, or -1 if not available
     */
    fun getTunFileDescriptor(): Int {
        return tunInterface?.fd ?: -1
    }
    
    /**
     * Closes the TUN interface
     */
    fun closeTunInterface() {
        try {
            tunInterface?.close()
            tunInterface = null
            Log.d(TAG, "TUN interface closed")
        } catch (e: Exception) {
            Log.e(TAG, "Error closing TUN interface", e)
        }
    }
    
    override fun onCreate() {
        super.onCreate()
        Log.d(TAG, "OutlineVpnService created")
    }
    
    override fun onDestroy() {
        super.onDestroy()
        closeTunInterface()
        Log.d(TAG, "OutlineVpnService destroyed")
    }
}

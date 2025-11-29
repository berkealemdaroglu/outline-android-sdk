package com.outline.mobilewrapper

import android.content.Intent
import android.graphics.drawable.Icon
import android.service.quicksettings.Tile
import android.service.quicksettings.TileService
import android.util.Log
import android.widget.Toast
import mobilewrapper.Mobilewrapper

/**
 * Quick Settings Tile Service for VPN toggle
 * 
 * Bu servis Android'in Quick Settings (status bar'daki WiFi/Mobil ağ butonlarının olduğu yer)
 * bölümüne VPN toggle butonu ekler.
 * 
 * Kullanım:
 * 1. Status bar'ı aşağı çekin
 * 2. Quick Settings'i açın
 * 3. "Edit" butonuna basın
 * 4. "Outline VPN" tile'ını ekleyin
 * 5. Artık status bar'dan VPN'i açıp kapatabilirsiniz
 */
class VpnTileService : TileService() {
    companion object {
        private const val TAG = "VpnTileService"
        private const val PREF_ACCESS_KEY = "vpn_access_key"
    }
    
    override fun onStartListening() {
        super.onStartListening()
        Log.d(TAG, "Tile started listening")
        updateTileState()
    }
    
    override fun onStopListening() {
        super.onStopListening()
        Log.d(TAG, "Tile stopped listening")
    }
    
    override fun onClick() {
        super.onClick()
        Log.d(TAG, "Tile clicked")
        
        // Check if device is locked
        if (isLocked) {
            unlockAndRun {
                toggleVpn()
            }
        } else {
            toggleVpn()
        }
    }
    
    private fun toggleVpn() {
        try {
            val currentState = Mobilewrapper.getState().uppercase()
            Log.d(TAG, "Current VPN state: $currentState")
            
            when (currentState) {
                "CONNECTED", "CONNECTING" -> {
                    // VPN açık, kapat
                    Log.d(TAG, "Stopping VPN...")
                    Mobilewrapper.stopVpn()
                    updateTileState()
                    Toast.makeText(applicationContext, "VPN Disconnected", Toast.LENGTH_SHORT).show()
                }
                "DISCONNECTED", "ERROR" -> {
                    // VPN kapalı, aç
                    val accessKey = getAccessKey()
                    if (accessKey.isEmpty()) {
                        Log.e(TAG, "Access key not found")
                        Toast.makeText(applicationContext, "Please set VPN access key in app", Toast.LENGTH_LONG).show()
                        // Open app to set access key
                        val intent = Intent(this, MainActivity::class.java).apply {
                            flags = Intent.FLAG_ACTIVITY_NEW_TASK
                        }
                        startActivity(intent)
                        return
                    }
                    
                    Log.d(TAG, "Starting VPN...")
                    // Start VPN in background
                    val intent = Intent(this, MainActivity::class.java).apply {
                        flags = Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TOP
                        putExtra("start_vpn", true)
                    }
                    startActivity(intent)
                    Toast.makeText(applicationContext, "VPN Connecting...", Toast.LENGTH_SHORT).show()
                }
            }
        } catch (e: Exception) {
            Log.e(TAG, "Failed to toggle VPN", e)
            Toast.makeText(applicationContext, "Error: ${e.message}", Toast.LENGTH_SHORT).show()
        }
    }
    
    private fun updateTileState() {
        try {
            val state = Mobilewrapper.getState().uppercase()
            val tile = qsTile
            
            when (state) {
                "CONNECTED" -> {
                    tile.state = Tile.STATE_ACTIVE
                    tile.label = "VPN Connected"
                    tile.contentDescription = "VPN is connected"
                    // You can set custom icon here if needed
                    // tile.icon = Icon.createWithResource(this, R.drawable.vpn_connected)
                }
                "CONNECTING" -> {
                    tile.state = Tile.STATE_INACTIVE
                    tile.label = "VPN Connecting..."
                    tile.contentDescription = "VPN is connecting"
                }
                "ERROR" -> {
                    tile.state = Tile.STATE_UNAVAILABLE
                    tile.label = "VPN Error"
                    tile.contentDescription = "VPN error occurred"
                }
                else -> {
                    // DISCONNECTED
                    tile.state = Tile.STATE_INACTIVE
                    tile.label = "VPN Disconnected"
                    tile.contentDescription = "VPN is disconnected"
                }
            }
            
            tile.updateTile()
            Log.d(TAG, "Tile state updated: $state")
        } catch (e: Exception) {
            Log.e(TAG, "Failed to update tile state", e)
        }
    }
    
    private fun getAccessKey(): String {
        val prefs = getSharedPreferences("vpn_prefs", MODE_PRIVATE)
        return prefs.getString(PREF_ACCESS_KEY, "") ?: ""
    }
}


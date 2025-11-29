package com.outline.mobilewrapper

import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.content.ServiceConnection
import android.net.VpnService
import android.os.Bundle
import android.os.IBinder
import android.os.ParcelFileDescriptor
import android.util.Log
import android.widget.Button
import android.widget.EditText
import android.widget.TextView
import android.widget.Toast
import androidx.appcompat.app.AppCompatActivity
import java.io.FileInputStream
import java.io.FileOutputStream
import mobilewrapper.ConnectionCallback
import mobilewrapper.Mobilewrapper

class MainActivity : AppCompatActivity() {
    private lateinit var accessKeyEditText: EditText
    private lateinit var connectButton: Button
    private lateinit var disconnectButton: Button
    private lateinit var statusTextView: TextView
    
    private val vpnRequestCode = 100
    private var tunInterface: ParcelFileDescriptor? = null
    private var vpnService: OutlineVpnService? = null
    private var isServiceBound = false
    
    /**
     * ServiceConnection to bind to OutlineVpnService
     */
    private val serviceConnection = object : ServiceConnection {
        override fun onServiceConnected(name: ComponentName?, service: IBinder?) {
            Log.d("MainActivity", "Service connected")
            val binder = service as OutlineVpnService.LocalBinder
            vpnService = binder.getService()
            isServiceBound = true
            
            // After service is bound, create TUN interface
            createTunInterfaceFromService()
        }
        
        override fun onServiceDisconnected(name: ComponentName?) {
            Log.d("MainActivity", "Service disconnected")
            vpnService = null
            isServiceBound = false
        }
    }
    
    private val callback = object : ConnectionCallback {
                        override fun onConnected() {
                            Log.d("MainActivity", "Callback: onConnected() called")
                            runOnUiThread {
                                statusTextView.text = "Connected"
                                statusTextView.setTextColor(getColor(android.R.color.holo_green_dark))
                                connectButton.isEnabled = false
                                disconnectButton.isEnabled = true
                                Toast.makeText(this@MainActivity, "VPN Connected", Toast.LENGTH_SHORT).show()
                            }
                            // Update Quick Settings Tile
                            updateQuickSettingsTile()
                        }
        
        override fun onDisconnected() {
            Log.d("MainActivity", "Callback: onDisconnected() called")
            runOnUiThread {
                statusTextView.text = "Disconnected"
                statusTextView.setTextColor(getColor(android.R.color.darker_gray))
                connectButton.isEnabled = true
                disconnectButton.isEnabled = false
                Toast.makeText(this@MainActivity, "VPN Disconnected", Toast.LENGTH_SHORT).show()
            }
            // Update Quick Settings Tile
            updateQuickSettingsTile()
        }
        
        override fun onError(err: String) {
            Log.e("MainActivity", "Callback: onError() called with: $err")
            runOnUiThread {
                statusTextView.text = "Error: $err"
                statusTextView.setTextColor(getColor(android.R.color.holo_red_dark))
                connectButton.isEnabled = true
                disconnectButton.isEnabled = false
                Toast.makeText(this@MainActivity, "VPN Error: $err", Toast.LENGTH_LONG).show()
            }
        }
    }
    
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_main)
        
        accessKeyEditText = findViewById(R.id.accessKeyEditText)
        connectButton = findViewById(R.id.connectButton)
        disconnectButton = findViewById(R.id.disconnectButton)
        statusTextView = findViewById(R.id.statusTextView)
        
        // Set default access key
        val defaultAccessKey = "ss://Y2hhY2hhMjAtaWV0Zi1wb2x5MTMwNTpwb2hqMzI0elEzSGNaNDBPbERTRElQ@188.245.223.187:47849/?outline=1"
        accessKeyEditText.setText(defaultAccessKey)
        
        // Save access key for Quick Settings Tile
        saveAccessKeyForTile(defaultAccessKey)
        
        disconnectButton.isEnabled = false
        
        connectButton.setOnClickListener {
            val accessKey = accessKeyEditText.text.toString().trim()
            if (accessKey.isEmpty()) {
                Toast.makeText(this, "Please enter an access key", Toast.LENGTH_SHORT).show()
                return@setOnClickListener
            }
            
            // Save access key for Quick Settings Tile
            saveAccessKeyForTile(accessKey)
            
            connectVpn(accessKey)
        }
        
        disconnectButton.setOnClickListener {
            disconnectVpn()
        }
        
        // Update status from current state
        updateStatusFromState()
        
        // Check if VPN should be started from Quick Settings Tile
        if (intent.getBooleanExtra("start_vpn", false)) {
            val accessKey = accessKeyEditText.text.toString().trim()
            if (accessKey.isNotEmpty()) {
                connectVpn(accessKey)
            }
        }
    }
    
    private fun saveAccessKeyForTile(accessKey: String) {
        val prefs = getSharedPreferences("vpn_prefs", MODE_PRIVATE)
        prefs.edit().putString("vpn_access_key", accessKey).apply()
    }
    
    private fun connectVpn(accessKey: String) {
        Log.d("MainActivity", "connectVpn() called with access key length: ${accessKey.length}")
        // Check VPN permission
        val intent = VpnService.prepare(this)
        if (intent != null) {
            // Request VPN permission
            Log.d("MainActivity", "VPN permission not granted, requesting...")
            startActivityForResult(intent, vpnRequestCode)
            return
        }
        
        // Permission already granted, start VPN
        Log.d("MainActivity", "VPN permission already granted, starting VPN service...")
        startVpnService(accessKey)
    }
    
    private fun startVpnService(accessKey: String) {
        try {
            Log.d("MainActivity", "Starting VPN with access key: ${accessKey.take(20)}...")
            statusTextView.text = "Connecting..."
            statusTextView.setTextColor(getColor(android.R.color.holo_orange_dark))
            
            // Start VPN using Go binding
            // This may throw an exception if Go code returns an error
            Mobilewrapper.startVpn(accessKey, callback)
            
            Log.d("MainActivity", "VPN startVpn() returned successfully")
            
            // Bind to VpnService to create TUN interface
            // Note: VPN permission should already be granted at this point
            bindVpnService()
            
        } catch (e: Exception) {
            Log.e("MainActivity", "Failed to start VPN", e)
            e.printStackTrace()
            val errorMsg = e.message ?: "Unknown error: ${e.javaClass.simpleName}"
            Log.e("MainActivity", "Error message: $errorMsg")
            callback.onError(errorMsg)
        }
    }
    
    /**
     * Binds to OutlineVpnService to get a real VpnService instance
     */
    private fun bindVpnService() {
        try {
            Log.d("MainActivity", "Binding to OutlineVpnService...")
            val intent = Intent(this, OutlineVpnService::class.java)
            bindService(intent, serviceConnection, Context.BIND_AUTO_CREATE)
        } catch (e: Exception) {
            Log.e("MainActivity", "Failed to bind VpnService", e)
            callback.onError("Failed to bind VPN service: ${e.message}")
        }
    }
    
    /**
     * Creates TUN interface using the bound VpnService instance
     */
    private fun createTunInterfaceFromService() {
        try {
            Log.d("MainActivity", "Creating TUN interface from service...")
            
            val service = vpnService
            if (service == null) {
                Log.e("MainActivity", "VpnService is null")
                callback.onError("VPN service not available")
                return
            }
            
            // Check VPN permission first
            val prepareIntent = VpnService.prepare(this)
            if (prepareIntent != null) {
                Log.e("MainActivity", "VPN permission not granted")
                callback.onError("VPN permission not granted")
                return
            }
            
            // Create TUN interface using the bound service instance
            val established = service.createTunInterface()
            tunInterface = established
            
            if (established != null) {
                Log.d("MainActivity", "TUN interface created, fd: ${established.fd}")
                
                // Get file descriptor
                val fd = established.fd
                if (fd >= 0) {
                    Log.d("MainActivity", "TUN file descriptor: $fd")
                    
                    // Call SetTunFileDescriptorInt (gomobile bind exports int as long)
                    try {
                        Mobilewrapper.setTunFileDescriptorInt(fd.toLong())
                        Log.d("MainActivity", "TUN file descriptor passed to Go successfully")
                    } catch (e: Exception) {
                        Log.e("MainActivity", "Failed to pass file descriptor to Go", e)
                        e.printStackTrace()
                        callback.onError("Failed to connect TUN to VPN: ${e.message}")
                    }
                } else {
                    Log.e("MainActivity", "Invalid file descriptor: $fd")
                    callback.onError("Invalid TUN file descriptor")
                }
            } else {
                Log.e("MainActivity", "Failed to create TUN interface - service.createTunInterface() returned null")
                callback.onError("Failed to create TUN interface")
            }
        } catch (e: Exception) {
            Log.e("MainActivity", "Failed to create TUN interface", e)
            e.printStackTrace()
            callback.onError("TUN creation failed: ${e.message}")
        }
    }
    
    
    override fun onDestroy() {
        super.onDestroy()
        
        // Close TUN interface
        tunInterface?.close()
        tunInterface = null
        
        // Close TUN interface in service
        vpnService?.closeTunInterface()
        
        // Unbind service
        if (isServiceBound) {
            unbindService(serviceConnection)
            isServiceBound = false
        }
    }
    
    private fun disconnectVpn() {
        try {
            // Close TUN interface
            tunInterface?.close()
            tunInterface = null
            
            // Close TUN interface in service
            vpnService?.closeTunInterface()
            
            // Unbind service
            if (isServiceBound) {
                unbindService(serviceConnection)
                isServiceBound = false
            }
            
            // Stop VPN
            Mobilewrapper.stopVpn()
        } catch (e: Exception) {
            Log.e("MainActivity", "Failed to stop VPN", e)
            callback.onError("Stop failed: ${e.message}")
        }
    }
    
    private fun updateStatusFromState() {
        try {
            val state = Mobilewrapper.getState()
            Log.d("MainActivity", "Current VPN state: $state")
            
            runOnUiThread {
                when (state.uppercase()) {
                    "CONNECTED" -> {
                        statusTextView.text = "Connected"
                        statusTextView.setTextColor(getColor(android.R.color.holo_green_dark))
                        connectButton.isEnabled = false
                        disconnectButton.isEnabled = true
                        Log.d("MainActivity", "VPN is connected - UI updated")
                    }
                    "CONNECTING" -> {
                        statusTextView.text = "Connecting..."
                        statusTextView.setTextColor(getColor(android.R.color.holo_orange_dark))
                        connectButton.isEnabled = false
                        disconnectButton.isEnabled = false
                    }
                    "ERROR" -> {
                        statusTextView.text = "Error"
                        statusTextView.setTextColor(getColor(android.R.color.holo_red_dark))
                        connectButton.isEnabled = true
                        disconnectButton.isEnabled = false
                    }
                    else -> {
                        // DISCONNECTED or unknown
                        statusTextView.text = "Disconnected"
                        statusTextView.setTextColor(getColor(android.R.color.darker_gray))
                        connectButton.isEnabled = true
                        disconnectButton.isEnabled = false
                        Log.d("MainActivity", "VPN is disconnected - UI updated")
                    }
                }
            }
        } catch (e: Exception) {
            Log.e("MainActivity", "Failed to get state", e)
            runOnUiThread {
                statusTextView.text = "Unknown"
                connectButton.isEnabled = true
                disconnectButton.isEnabled = false
            }
        }
    }
    
    override fun onResume() {
        super.onResume()
        Log.d("MainActivity", "onResume() - Checking VPN state...")
        // Uygulama tekrar açıldığında VPN durumunu kontrol et ve UI'ı güncelle
        updateStatusFromState()
        // Update Quick Settings Tile
        updateQuickSettingsTile()
    }
    
    private fun updateQuickSettingsTile() {
        try {
            // Request tile update
            val intent = Intent(this, VpnTileService::class.java)
            startService(intent)
        } catch (e: Exception) {
            Log.e("MainActivity", "Failed to update Quick Settings Tile", e)
        }
    }
    
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
        
        if (requestCode == vpnRequestCode) {
            if (resultCode == RESULT_OK) {
                // User granted VPN permission
                val accessKey = accessKeyEditText.text.toString().trim()
                startVpnService(accessKey)
            } else {
                // User denied VPN permission
                Toast.makeText(this, "VPN permission denied", Toast.LENGTH_SHORT).show()
            }
        }
    }
}


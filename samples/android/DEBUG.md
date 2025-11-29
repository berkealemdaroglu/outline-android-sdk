# Debug Rehberi

## "Connecting" Durumunda Kalma Sorunu

Eğer uygulama "Connecting..." durumunda kalıyorsa, muhtemelen Go tarafında bir hata oluşuyor ama callback çağrılmıyor.

## Logları İzleme

### Android Logları:
```bash
# Tüm ilgili logları görmek için:
adb logcat | grep -E "(MainActivity|mobilewrapper|StartVpn|Error|Exception)"

# Sadece uygulama logları:
adb logcat -s MainActivity:D

# Go loglarını görmek için (stderr'den gelir):
adb logcat | grep -E "(go|mobilewrapper)"
```

### Go Tarafı Logları:
Go kodundaki `log.Printf()` çağrıları Android logcat'e yazılır. Tag olarak genellikle paket adı kullanılır.

## Olası Sorunlar ve Çözümler

### 1. Access Key Parse Hatası
**Belirti:** "Failed to parse access key" hatası
**Çözüm:** Access key formatını kontrol edin (ss://...)

### 2. PacketListener Oluşturma Hatası
**Belirti:** "Failed to create packet listener" hatası
**Çözüm:** Transport config'in UDP desteklediğinden emin olun

### 3. TUN Başlatma Hatası
**Belirti:** "Failed to start TUN" hatası
**Çözüm:** TUN interface oluşturma implementasyonunu kontrol edin

### 4. Callback Çağrılmıyor
**Belirti:** "Connecting" durumunda kalıyor, hata mesajı yok
**Çözüm:** 
- Go tarafında exception oluşuyor olabilir
- Logları kontrol edin
- Exception handling'i iyileştirin

## Test Adımları

1. Uygulamayı açın
2. Access key girin
3. Connect butonuna tıklayın
4. Logları izleyin:
   ```bash
   adb logcat -c
   adb logcat | grep -E "(MainActivity|StartVpn|Error)"
   ```

## Beklenen Log Akışı

```
MainActivity: Starting VPN with access key: ss://...
[StartVpn] Starting VPN with access key (length: XX)
[StartVpn] State set to CONNECTING
[StartVpn] Parsing access key...
[StartVpn] Access key parsed successfully: Host=..., Port=...
[StartVpn] Creating dialers from config...
[StartVpn] Dialers created: streamDialer=true, packetDialer=true
[StartVpn] Creating PacketListener from config...
[StartVpn] PacketListener created successfully
[StartVpn] Starting tun2socks...
[StartVpn] tun2socks started successfully
[StartVpn] State set to CONNECTED
[StartVpn] Calling OnConnected() callback
MainActivity: Callback: onConnected() called
```

Eğer bu akışta bir yerde duruyorsa, o noktadaki hatayı kontrol edin.


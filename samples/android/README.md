# Android Sample Application

Bu dizin, Outline Mobile Wrapper'ın Android'de nasıl kullanılacağını gösteren basit bir örnek uygulama içerir.

## Gereksinimler

- Android Studio Arctic Fox veya üzeri
- Android SDK 24+ (Android 7.0+)
- Kotlin plugin
- `outline_mobile.aar` dosyası `artefacts/` dizininde olmalı

## Kurulum

1. **AAR Dosyasını Ekle:**
   - `artefacts/outline_mobile.aar` dosyasının varlığını kontrol edin
   - `app/build.gradle` dosyasında AAR path'i doğru olmalı:
     ```gradle
     implementation files('../../../../artefacts/outline_mobile.aar')
     ```

2. **Android Studio'da Aç:**
   ```bash
   # Android Studio'yu açın ve samples/android klasörünü import edin
   ```

3. **Sync Gradle:**
   - Android Studio'da "Sync Project with Gradle Files" butonuna tıklayın

## Kullanım

### 1. VPN Permission İsteği

Android'de VPN servisi kullanmak için kullanıcıdan izin alınmalıdır. Uygulama ilk çalıştığında Android otomatik olarak izin isteyecektir.

### 2. Access Key Girişi

1. Uygulamayı açın
2. Access key'i (örn: `ss://...`) EditText'e girin
3. "Connect" butonuna tıklayın

### 3. VPN Bağlantısı

- Uygulama önce VPN permission isteyecek
- İzin verildikten sonra TUN interface oluşturulacak
- Go binding VPN'i başlatacak
- Callback'ler üzerinden durum bildirilecek

### 4. Bağlantıyı Kesme

- "Disconnect" butonuna tıklayın
- VPN durdurulacak ve TUN interface kapatılacak

## Kod Yapısı

### MainActivity.kt

Ana aktivite, VPN bağlantısını yönetir:

```kotlin
// Access key ile VPN başlatma
OutlineMobileWrapper.startVpn(accessKey, callback)

// TUN interface oluşturma ve file descriptor'u geçirme
val tunInterface = VpnService.Builder().establish()
OutlineMobileWrapper.setTunFileDescriptor(
    FileInputStream(tunInterface),
    FileOutputStream(tunInterface)
)

// VPN durdurma
OutlineMobileWrapper.stopVpn()
```

### ConnectionCallback

VPN durum değişikliklerini dinler:

```kotlin
val callback = object : ConnectionCallback {
    override fun onConnected() {
        // VPN bağlantısı kuruldu
    }
    
    override fun onDisconnected() {
        // VPN bağlantısı kesildi
    }
    
    override fun onError(err: String) {
        // Hata oluştu
    }
}
```

## Önemli Notlar

1. **VpnService Permission:**
   - Android 5.0+ için `BIND_VPN_SERVICE` permission gerekli
   - Kullanıcıdan runtime'da izin istenmeli (`VpnService.prepare()`)

2. **TUN Interface:**
   - TUN interface mutlaka Android tarafında `VpnService.Builder()` ile oluşturulmalı
   - File descriptor Go'ya `SetTunFileDescriptor()` ile geçirilmeli

3. **Thread Safety:**
   - Callback'ler farklı thread'lerden çağrılabilir
   - UI güncellemeleri için `runOnUiThread()` kullanın

4. **State Management:**
   - VPN durumunu kontrol etmek için `OutlineMobileWrapper.state` kullanılabilir
   - Olası değerler: "disconnected", "connecting", "connected", "error"

## Troubleshooting

### AAR Bulunamıyor

- `artefacts/outline_mobile.aar` dosyasının varlığını kontrol edin
- `build.gradle` dosyasındaki path'i kontrol edin

### VPN Permission Hatası

- `AndroidManifest.xml` dosyasında `BIND_VPN_SERVICE` permission'ının olduğundan emin olun
- Uygulamayı yeniden yükleyin ve permission'ı tekrar isteyin

### TUN Interface Hatası

- `VpnService.prepare()` çağrısının başarılı olduğundan emin olun
- `SetTunFileDescriptor()` çağrısının `startVpn()` sonrasında yapıldığından emin olun


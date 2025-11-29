# Outline Android SDK

Outline VPN için Android ve iOS platformlarında kullanılabilen mobil wrapper SDK'sı.

## 📋 İçindekiler

- [Nedir?](#nedir)
- [Özellikler](#özellikler)
- [Kurulum](#kurulum)
- [Kullanım](#kullanım)
- [Android Örneği](#android-örneği)
- [API Dokümantasyonu](#api-dokümantasyonu)
- [Gereksinimler](#gereksinimler)
- [Sorun Giderme](#sorun-giderme)
- [Katkıda Bulunma](#katkıda-bulunma)
- [Lisans](#lisans)

## 🎯 Nedir?

Outline Android SDK, [Outline SDK](https://github.com/Jigsaw-Code/outline-sdk)'yı mobil platformlar için kullanılabilir hale getiren bir wrapper kütüphanesidir. Bu SDK sayesinde Android ve iOS uygulamalarınızda Outline VPN bağlantısı kolayca kurabilirsiniz.

### Ana Bileşenler

- **Mobile Wrapper**: Go ile yazılmış, Outline SDK'yı mobil platformlara bağlayan ara katman
- **Android Sample App**: Android için örnek uygulama
- **AAR Dosyası**: Android Archive formatında hazır kütüphane

## ✨ Özellikler

- ✅ **Kolay Entegrasyon**: Tek bir AAR dosyası ile projenize ekleyin
- ✅ **Otomatik DNS Yönetimi**: DNS interception ve truncate fallback desteği
- ✅ **State Management**: VPN durumunu takip eden state machine
- ✅ **Callback Sistemi**: Asenkron bağlantı durumu bildirimleri
- ✅ **Quick Settings Tile**: Android status bar'dan VPN aç/kapat
- ✅ **TUN Interface**: Android VpnService ile tam entegrasyon
- ✅ **Shadowsocks Desteği**: Tüm Outline access key formatlarını destekler
- ✅ **Nested Transports**: TLS, TLS fragmentation, split transport desteği

## 🚀 Kurulum

### Gereksinimler

- Go 1.25.4 veya üzeri
- Android SDK (API 24+)
- gomobile tool
- Android Studio veya Gradle

### Mobile Wrapper'ı Build Etme

```bash
cd mobile-wrapper

# Bağımlılıkları yükle
go mod download

# Android AAR oluştur
gomobile bind -target=android -o ../artefacts/outline_mobile.aar github.com/berkealemdaroglu/outline-mobile-wrapper/mobile-wrapper
```

### Android Projesine Ekleme

1. **AAR dosyasını projenize ekleyin:**

```gradle
// app/build.gradle
repositories {
    flatDir {
        dirs 'libs' // AAR dosyasının bulunduğu klasör
    }
}

dependencies {
    implementation(name: 'outline_mobile', ext: 'aar')
}
```

2. **Gerekli izinleri ekleyin:**

```xml
<!-- AndroidManifest.xml -->
<uses-permission android:name="android.permission.BIND_VPN_SERVICE" />
<uses-permission android:name="android.permission.INTERNET" />
<uses-permission android:name="android.permission.ACCESS_NETWORK_STATE" />
```

## 📱 Kullanım

### Temel Kullanım

```kotlin
import mobilewrapper.Mobilewrapper
import mobilewrapper.ConnectionCallback

// Callback tanımla
val callback = object : ConnectionCallback {
    override fun onConnected() {
        // VPN bağlandı
    }
    
    override fun onDisconnected() {
        // VPN bağlantısı kesildi
    }
    
    override fun onError(err: String) {
        // Hata oluştu
    }
}

// VPN'i başlat
val accessKey = "ss://Y2hhY2hhMjAtaWV0Zi1wb2x5MTMwNTpwb2hqMzI0elEzSGNaNDBPbERTRElQ@188.245.223.187:47849/?outline=1"
Mobilewrapper.startVpn(accessKey, callback)

// VPN durumunu kontrol et
val state = Mobilewrapper.getState() // "CONNECTED", "DISCONNECTED", "CONNECTING", "ERROR"

// VPN'i durdur
Mobilewrapper.stopVpn()
```

### Android VpnService ile Kullanım

```kotlin
import android.net.VpnService
import android.os.ParcelFileDescriptor

class MyVpnService : VpnService() {
    fun createTunInterface(): ParcelFileDescriptor? {
        val builder = Builder()
        builder.addAddress("10.111.222.1", 24)
        builder.addDnsServer("169.254.113.53") // DNS interception için
        builder.addRoute("0.0.0.0", 0)
        builder.setMtu(1500)
        builder.setBlocking(true)
        
        val tunInterface = builder.establish()
        
        // TUN file descriptor'ı Go'ya gönder
        if (tunInterface != null) {
            Mobilewrapper.setTunFileDescriptorInt(tunInterface.fd.toLong())
        }
        
        return tunInterface
    }
}
```

## 📱 Android Örneği

Proje içinde tam çalışan bir Android örneği bulunmaktadır: `samples/android/`

### Örnek Uygulamayı Çalıştırma

```bash
cd samples/android

# APK build et
./gradlew assembleDebug

# Cihaza yükle
./gradlew installDebug

# Veya Android Studio'da aç
# File > Open > samples/android
```

### Örnek Uygulama Özellikleri

- ✅ Access key girişi
- ✅ Connect/Disconnect butonları
- ✅ VPN durum gösterimi
- ✅ Quick Settings Tile desteği
- ✅ VPN state persistence (uygulama kapatılıp açıldığında durum korunur)

## 📚 API Dokümantasyonu

### `Mobilewrapper.startVpn(accessKey: String, callback: ConnectionCallback)`

VPN bağlantısını başlatır.

**Parametreler:**
- `accessKey`: Outline access key (ss:// veya ssconf:// formatında)
- `callback`: Bağlantı durumu için callback interface

**Örnek:**
```kotlin
Mobilewrapper.startVpn("ss://...", callback)
```

### `Mobilewrapper.stopVpn()`

Aktif VPN bağlantısını durdurur.

**Örnek:**
```kotlin
Mobilewrapper.stopVpn()
```

### `Mobilewrapper.getState(): String`

Mevcut VPN durumunu döndürür.

**Dönüş Değerleri:**
- `"CONNECTED"`: VPN bağlı
- `"DISCONNECTED"`: VPN bağlı değil
- `"CONNECTING"`: Bağlanıyor
- `"ERROR"`: Hata oluştu

**Örnek:**
```kotlin
val state = Mobilewrapper.getState()
when (state) {
    "CONNECTED" -> println("VPN bağlı")
    "DISCONNECTED" -> println("VPN bağlı değil")
    // ...
}
```

### `Mobilewrapper.setTunFileDescriptorInt(fd: Long)`

Android VpnService'den alınan TUN file descriptor'ı SDK'ya gönderir.

**Parametreler:**
- `fd`: TUN interface'in file descriptor'ı (ParcelFileDescriptor.fd)

**Örnek:**
```kotlin
val tunInterface = vpnService.createTunInterface()
if (tunInterface != null) {
    Mobilewrapper.setTunFileDescriptorInt(tunInterface.fd.toLong())
}
```

### `ConnectionCallback` Interface

VPN bağlantı durumu için callback interface'i.

**Metodlar:**
- `onConnected()`: VPN başarıyla bağlandığında çağrılır
- `onDisconnected()`: VPN bağlantısı kesildiğinde çağrılır
- `onError(err: String)`: Hata oluştuğunda çağrılır

## 🔧 Gereksinimler

### Android

- **Minimum SDK**: API 24 (Android 7.0)
- **Target SDK**: API 34 (Android 14)
- **VpnService**: VPN bağlantısı için gerekli
- **Internet Permission**: Ağ erişimi için gerekli

### Go

- Go 1.25.4 veya üzeri
- gomobile tool
- Outline SDK bağımlılıkları

## 🐛 Sorun Giderme

### VPN Bağlanmıyor

1. **VPN Permission Kontrolü:**
   ```kotlin
   val intent = VpnService.prepare(context)
   if (intent != null) {
       // Permission istenmeli
   }
   ```

2. **Access Key Formatı:**
   - Access key'in doğru formatta olduğundan emin olun
   - `ss://` veya `ssconf://` ile başlamalı

3. **TUN Interface:**
   - TUN interface'in doğru oluşturulduğundan emin olun
   - File descriptor'ın SDK'ya gönderildiğini kontrol edin

### DNS Çözümleme Çalışmıyor

1. **DNS Server Ayarları:**
   ```kotlin
   builder.addDnsServer("169.254.113.53") // DNS interception için
   builder.addRoute("169.254.113.53", 32) // Route ekleyin
   ```

2. **Log Kontrolü:**
   ```bash
   adb logcat | grep -E "DNS|PacketProxy|tun2socks"
   ```

### Quick Settings Tile Görünmüyor

1. **Tile Servisi Kontrolü:**
   - AndroidManifest.xml'de `VpnTileService` tanımlı olmalı
   - Permission doğru verilmiş olmalı

2. **Tile Ekleme:**
   - Quick Settings'i açın
   - "Edit" butonuna basın
   - "Outline VPN" tile'ını arayın ve ekleyin

3. **Cihaz Yeniden Başlatma:**
   - Bazı cihazlarda tile'ın görünmesi için cihazı yeniden başlatmanız gerekebilir

## 🎨 Quick Settings Tile

Android status bar'dan VPN'i açıp kapatabilmek için Quick Settings Tile desteği eklenmiştir.

### Tile'ı Kullanma

1. Status bar'ı aşağı çekin
2. Quick Settings panelini açın
3. "Edit" (Düzenle) butonuna basın
4. "Outline VPN" tile'ını bulun ve aktif tile'lara ekleyin
5. Artık status bar'dan VPN'i açıp kapatabilirsiniz!

### Tile Durumları

- **Aktif (Yeşil)**: VPN bağlı
- **Pasif (Gri)**: VPN bağlı değil
- **Kullanılamaz**: Hata durumu

## 📦 Proje Yapısı

```
.
├── mobile-wrapper/          # Go wrapper SDK
│   ├── api.go              # Public API
│   ├── access.go           # Access key parsing
│   ├── transport_bridge.go # Transport layer
│   ├── tun_manager.go      # TUN interface yönetimi
│   ├── packet_proxy.go     # DNS interception
│   └── ...
├── samples/
│   └── android/            # Android örnek uygulama
│       ├── app/
│       │   └── src/main/java/com/outline/mobilewrapper/
│       │       ├── MainActivity.kt
│       │       ├── OutlineVpnService.kt
│       │       └── VpnTileService.kt
│       └── ...
├── artefacts/              # Build çıktıları
│   └── outline_mobile.aar # Android Archive
└── README.md              # Bu dosya
```

## 🤝 Katkıda Bulunma

Katkılarınızı bekliyoruz! Lütfen:

1. Fork edin
2. Feature branch oluşturun (`git checkout -b feature/amazing-feature`)
3. Değişikliklerinizi commit edin (`git commit -m 'Add amazing feature'`)
4. Branch'inizi push edin (`git push origin feature/amazing-feature`)
5. Pull Request oluşturun

## 📄 Lisans

Bu proje MIT lisansı altında lisanslanmıştır.

## 🔗 İlgili Projeler

- [Outline SDK](https://github.com/Jigsaw-Code/outline-sdk) - Ana Outline SDK
- [Outline Apps](https://github.com/Jigsaw-Code/outline-apps) - Resmi Outline uygulamaları

## 📞 Destek

Sorularınız için:
- GitHub Issues açabilirsiniz
- Dokümantasyonu kontrol edebilirsiniz
- Örnek uygulamayı inceleyebilirsiniz

## 🎉 Teşekkürler

- [Jigsaw Code](https://github.com/Jigsaw-Code) - Outline SDK için
- Tüm katkıda bulunanlar

---

**Not**: Bu SDK, Outline SDK'yı mobil platformlar için kullanılabilir hale getiren bir wrapper'dır. Outline VPN'in resmi mobil uygulaması değildir.


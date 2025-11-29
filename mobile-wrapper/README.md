# Outline Mobile Wrapper

Go Mobile wrapper for Outline SDK, enabling the use of Outline SDK functionality in mobile applications (iOS and Android).

## Amaç

Bu modül, Outline SDK'nın mobil uygulamalarda (iOS ve Android) kullanılabilmesi için Go Mobile binding'leri sağlar. Outline SDK'nın VPN bağlantı kurma, transport katmanları ve DNS çözümleme özelliklerini mobil platformlara taşır.

## Gereksinimler

- Go 1.25.4 veya üzeri
- [gomobile](https://pkg.go.dev/golang.org/x/mobile/cmd/gomobile) tool'u
- Android NDK (Android için)
- Xcode Command Line Tools (iOS için)

## Kurulum

### gomobile Tool'unu Kurma

```bash
go install golang.org/x/mobile/cmd/gomobile@latest
gomobile init
```

## Build Etme

### Önkoşullar

1. **gomobile Tool Kurulumu:**
   ```bash
   go install golang.org/x/mobile/cmd/gomobile@latest
   export PATH=$PATH:$(go env GOPATH)/bin
   gomobile init
   ```

2. **gomobile bind Paketi:**
   ```bash
   go get golang.org/x/mobile/bind
   ```

3. **Android NDK/SDK:**
   - Android NDK kurulu olmalı
   - `ANDROID_HOME` veya `ANDROID_SDK_ROOT` environment variable'ı set edilmeli
   - NDK path'i `$ANDROID_HOME/ndk/<version>` şeklinde olmalı

### Android için AAR Build

```bash
cd mobile-wrapper
export PATH=$PATH:$(go env GOPATH)/bin
gomobile bind -target=android -o outline_mobile.aar github.com/berkealemdaroglu/outline-mobile-wrapper
```

Bu komut `outline_mobile.aar` dosyasını oluşturur (yaklaşık 22MB).

**Not:** Eğer multi-ABI desteği gerekiyorsa (armeabi-v7a, arm64-v8a, x86_64), gomobile otomatik olarak tüm ABI'ları içerir.

**Build Çıktısı:**
- `outline_mobile.aar` - Android Archive dosyası
- İçinde native `.so` kütüphaneleri (her ABI için)
- Java binding sınıfları

### iOS için Build

```bash
gomobile bind -target=ios -o Outline.framework github.com/berkealemdaroglu/outline-mobile-wrapper
```

Bu komut `Outline.framework` dosyasını oluşturur.

### Her İki Platform için Build

```bash
gomobile bind -target=android,ios -o outline github.com/berkealemdaroglu/outline-mobile-wrapper
```

## Kullanım

### Android

1. Oluşturulan `outline.aar` dosyasını Android projenize ekleyin
2. Gradle dependencies'e ekleyin:
   ```gradle
   dependencies {
       implementation files('libs/outline.aar')
   }
   ```

### iOS

1. Oluşturulan `Outline.framework` dosyasını Xcode projenize ekleyin
2. Framework'ü "Embed & Sign" olarak ayarlayın

## Bağımlılıklar

Bu modül, local olarak `../outline-sdk` yolundaki Outline SDK'yı kullanır. Outline SDK'nın bağımlılıkları otomatik olarak çözülür.

## Android Kullanımı

### TUN Interface Oluşturma

**ÖNEMLİ:** Android'de TUN arayüzü Go tarafında değil, Android uygulaması tarafında `VpnService` kullanılarak oluşturulmalıdır. Go binding'i sadece tun2socks katmanını (kullanıcı alanı yönlendirmesi) sağlar.

#### Adımlar:

1. **VpnService ile TUN Oluşturma (Java/Kotlin):**
   ```kotlin
   import android.net.VpnService
   import java.io.FileDescriptor
   import java.io.FileInputStream
   import java.io.FileOutputStream
   
   class MyVpnService : VpnService() {
       private fun startVpn() {
           val builder = Builder()
           builder.setSession("Outline VPN")
           builder.addAddress("10.0.0.2", 30) // VPN IP
           builder.addRoute("0.0.0.0", 0) // Route all traffic
           builder.addDnsServer("8.8.8.8")
           
           val tunInterface = builder.establish()
           if (tunInterface != null) {
               // TUN file descriptor'u Go'ya geçir
               val fd = tunInterface.fd
               val inputStream = FileInputStream(tunInterface)
               val outputStream = FileOutputStream(tunInterface)
               
               // Go binding'e file descriptor'u geçir
               OutlineMobileWrapper.setTunFileDescriptor(inputStream, outputStream)
           }
       }
   }
   ```

2. **Go Binding Kullanımı:**
   ```kotlin
   import outline.mobilewrapper.OutlineMobileWrapper
   import outline.mobilewrapper.ConnectionCallback
   
   class MainActivity : AppCompatActivity() {
       private val callback = object : ConnectionCallback {
           override fun onConnected() {
               Log.d("VPN", "Connected!")
           }
           
           override fun onDisconnected() {
               Log.d("VPN", "Disconnected!")
           }
           
           override fun onError(err: String) {
               Log.e("VPN", "Error: $err")
           }
       }
       
       fun startVpn(accessKey: String) {
           try {
               OutlineMobileWrapper.startVpn(accessKey, callback)
               // TUN interface'i oluştur ve SetTunFileDescriptor çağır
           } catch (e: Exception) {
               Log.e("VPN", "Failed to start VPN", e)
           }
       }
       
       fun stopVpn() {
           OutlineMobileWrapper.stopVpn()
       }
   }
   ```

### Callback Interface Implementasyonu

Gomobile bind, Go `interface` tiplerini Java/Kotlin interface'lerine dönüştürür. `ConnectionCallback` interface'ini implement etmeniz gerekir:

**Java:**
```java
import outline.mobilewrapper.ConnectionCallback;

public class VpnCallback implements ConnectionCallback {
    @Override
    public void onConnected() {
        // VPN bağlantısı kuruldu
    }
    
    @Override
    public void onDisconnected() {
        // VPN bağlantısı kesildi
    }
    
    @Override
    public void onError(String err) {
        // Hata oluştu
    }
}
```

**Kotlin:**
```kotlin
import outline.mobilewrapper.ConnectionCallback

class VpnCallback : ConnectionCallback {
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

### Tam Kullanım Örneği

```kotlin
class VpnManager(private val context: Context) {
    private val callback = object : ConnectionCallback {
        override fun onConnected() {
            Log.d("VPN", "Connected - State: ${OutlineMobileWrapper.state}")
        }
        
        override fun onDisconnected() {
            Log.d("VPN", "Disconnected")
        }
        
        override fun onError(err: String) {
            Log.e("VPN", "Error: $err")
        }
    }
    
    fun connect(accessKey: String) {
        // 1. Go binding'i kullanarak VPN'i başlat
        try {
            OutlineMobileWrapper.startVpn(accessKey, callback)
        } catch (e: Exception) {
            Log.e("VPN", "Failed to start VPN", e)
            return
        }
        
        // 2. VpnService ile TUN interface'i oluştur
        val intent = VpnService.prepare(context)
        if (intent != null) {
            // Kullanıcıdan izin iste
            context.startActivityForResult(intent, VPN_REQUEST_CODE)
        } else {
            // İzin var, TUN'u oluştur
            startTunInterface()
        }
    }
    
    private fun startTunInterface() {
        val builder = VpnService.Builder()
        builder.setSession("Outline VPN")
        builder.addAddress("10.0.0.2", 30)
        builder.addRoute("0.0.0.0", 0)
        builder.addDnsServer("8.8.8.8")
        
        val tunInterface = builder.establish()
        if (tunInterface != null) {
            val inputStream = FileInputStream(tunInterface)
            val outputStream = FileOutputStream(tunInterface)
            
            // 3. TUN file descriptor'u Go'ya geçir
            OutlineMobileWrapper.setTunFileDescriptor(inputStream, outputStream)
        }
    }
    
    fun disconnect() {
        OutlineMobileWrapper.stopVpn()
    }
}
```

## Android Örnek Uygulama

Basit bir Android örnek uygulama `samples/android/` dizininde bulunmaktadır. Bu örnek:

- Access key girişi
- Connect/Disconnect butonları
- Durum gösterimi
- VpnService permission yönetimi
- TUN interface oluşturma

Detaylı kullanım için `samples/android/README.md` dosyasına bakın.

## Android Permission ve VpnService

### Gerekli Permissions

`AndroidManifest.xml` dosyasına eklenmelidir:

```xml
<uses-permission android:name="android.permission.BIND_VPN_SERVICE" />
<uses-permission android:name="android.permission.INTERNET" />
<uses-permission android:name="android.permission.ACCESS_NETWORK_STATE" />
```

### VpnService Kullanımı

1. **Permission İsteği:**
   ```kotlin
   val intent = VpnService.prepare(context)
   if (intent != null) {
       startActivityForResult(intent, VPN_REQUEST_CODE)
   } else {
       // Permission already granted
       startVpn()
   }
   ```

2. **TUN Interface Oluşturma:**
   
   **ÖNEMLİ:** Android'de `VpnService.Builder()` çağrısı için gerçek bir `VpnService` instance'ı gereklidir. 
   Bu instance Context'e bağlı olmalı ve ServiceConnection ile bind edilmelidir.
   
   ```kotlin
   // Service'i bind et
   val intent = Intent(context, OutlineVpnService::class.java)
   val serviceConnection = object : ServiceConnection {
       override fun onServiceConnected(name: ComponentName?, service: IBinder?) {
           val binder = service as OutlineVpnService.LocalBinder
           val vpnService = binder.getService()
           
           // Gerçek VpnService instance'ından Builder al
           val tunInterface = vpnService.createTunInterface()
           if (tunInterface != null) {
               val fd = tunInterface.fd
               Mobilewrapper.setTunFileDescriptorInt(fd.toLong())
           }
       }
       
       override fun onServiceDisconnected(name: ComponentName?) {
           // Service disconnected
       }
   }
   context.bindService(intent, serviceConnection, Context.BIND_AUTO_CREATE)
   ```
   
   **TUN Nedir?**
   TUN (TUNnel), kullanıcı alanında çalışan uygulamaların çekirdek seviyesinde sanal ağ arayüzleri
   oluşturmasına olanak tanır. Android'de VPN trafiğini yönlendirmek için kullanılır.
   `VpnService.Builder()` ile oluşturulur ve `ParcelFileDescriptor` döner.

3. **File Descriptor'u Go'ya Geçirme:**
   ```kotlin
   val inputStream = FileInputStream(tunInterface)
   val outputStream = FileOutputStream(tunInterface)
   OutlineMobileWrapper.setTunFileDescriptor(inputStream, outputStream)
   ```

**ÖNEMLİ:** TUN interface'i mutlaka Android tarafında oluşturulmalı ve file descriptor Go'ya geçirilmelidir. Go binding'i sadece tun2socks katmanını (kullanıcı alanı yönlendirmesi) sağlar.

## Notlar

- Outline SDK local bir path üzerinden (`replace` directive ile) bağlanmıştır
- Mobil platformlar için optimize edilmiş binding'ler sağlanır
- VPN bağlantı kurma, transport katmanları ve DNS çözümleme özellikleri desteklenir
- **Android'de TUN arayüzü mutlaka VpnService ile uygulama tarafında oluşturulmalıdır**
- Go binding'i sadece tun2socks katmanını (kullanıcı alanı yönlendirmesi) sağlar
- TUN file descriptor'u `SetTunFileDescriptor()` ile Go'ya geçirilmelidir
- AAR dosyası `artefacts/outline_mobile.aar` konumunda bulunmaktadır
- **DNS Truncate Fallback:** UDP desteği olmayan sunucular için otomatik DNS truncate moduna geçiş yapılır
- **Packet Forwarding:** Manuel Read/Write loop kullanılarak paket akışı optimize edilmiştir


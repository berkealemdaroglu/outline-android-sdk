# Android Projesini Hızlıca Çalıştırma

## Build Başarılı! ✅

Proje başarıyla build edildi. APK dosyası şu konumda:
```
app/build/outputs/apk/debug/app-debug.apk
```

## Android Studio'da Açma

1. **Android Studio'yu açın**
2. **"Open an Existing Project"** seçin
3. `samples/android` klasörünü seçin
4. Gradle sync'in tamamlanmasını bekleyin (birkaç dakika sürebilir)

## Emulator veya Cihazda Çalıştırma

### Emulator:
1. Android Studio'da **Device Manager** açın
2. **Create Device** ile yeni bir emulator oluşturun
3. Android 7.0+ (API 24+) seçin
4. Run butonuna (▶️) tıklayın

### Fiziksel Cihaz:
1. USB debugging'i açın (Settings > Developer Options)
2. Cihazı USB ile bağlayın
3. "Allow USB debugging" onayını verin
4. Run butonuna (▶️) tıklayın

## Command Line'dan Çalıştırma

```bash
cd samples/android

# APK'yı build et
./gradlew assembleDebug

# Cihaza yükle
./gradlew installDebug

# Uygulamayı başlat
adb shell am start -n com.outline.mobilewrapper/.MainActivity
```

## Notlar

⚠️ **Önemli:** TUN interface oluşturma şu anda örnek kodda atlanmıştır. Gerçek bir VPN uygulaması için:

1. `VpnService` sınıfı oluşturun (android.net.VpnService'den extend edin)
2. TUN interface'i orada oluşturun
3. File descriptor'u Go binding'e geçirin

Detaylı implementasyon için `README.md` dosyasına bakın.

## Test Etme

1. Uygulamayı açın
2. Access key girin (örn: `ss://...`)
3. "Connect" butonuna tıklayın
4. VPN permission isteğini onaylayın
5. Durum "Connected" olmalı

**Not:** TUN interface oluşturulmadığı için gerçek trafik yönlendirmesi çalışmayacaktır. Bu sadece UI ve binding testi içindir.


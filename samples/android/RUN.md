# Android Projesini Çalıştırma

## Önkoşullar

1. **Android Studio** kurulu olmalı
2. **Android SDK** kurulu olmalı (genellikle Android Studio ile birlikte gelir)
3. **Java JDK** kurulu olmalı (Java 17+ önerilir)

## Kurulum Adımları

### 1. Android SDK Konumunu Ayarlama

Android SDK'nızın konumunu bulun:

**macOS:**
```bash
# Genellikle şu konumlardan birinde:
~/Library/Android/sdk
~/Android/Sdk
```

**Linux:**
```bash
~/Android/Sdk
```

**Windows:**
```
C:\Users\YOUR_USERNAME\AppData\Local\Android\Sdk
```

### 2. local.properties Dosyasını Oluşturma

`samples/android/local.properties` dosyasını düzenleyin:

```properties
sdk.dir=/Users/YOUR_USERNAME/Library/Android/sdk
```

VEYA environment variable olarak ayarlayın:

```bash
export ANDROID_HOME=~/Library/Android/sdk
export PATH=$PATH:$ANDROID_HOME/tools:$ANDROID_HOME/platform-tools
```

### 3. Android Studio'da Açma

1. Android Studio'yu açın
2. "Open an Existing Project" seçin
3. `samples/android` klasörünü seçin
4. Gradle sync'in tamamlanmasını bekleyin

### 4. Emulator veya Cihaz Hazırlama

**Emulator:**
1. Android Studio'da "Device Manager" açın
2. "Create Device" ile yeni bir emulator oluşturun
3. Android 7.0+ (API 24+) seçin

**Fiziksel Cihaz:**
1. USB debugging'i açın (Settings > Developer Options)
2. Cihazı USB ile bağlayın
3. "Allow USB debugging" onayını verin

### 5. Projeyi Çalıştırma

**Android Studio'dan:**
1. Run butonuna (▶️) tıklayın
2. Veya `Shift+F10` (Windows/Linux) / `Ctrl+R` (macOS)

**Command Line'dan:**
```bash
cd samples/android
./gradlew installDebug
adb shell am start -n com.outline.mobilewrapper/.MainActivity
```

## Troubleshooting

### Android SDK Bulunamıyor

```bash
# SDK konumunu kontrol edin
echo $ANDROID_HOME

# local.properties dosyasını kontrol edin
cat samples/android/local.properties
```

### Gradle Build Hatası

```bash
# Gradle cache'i temizleyin
cd samples/android
./gradlew clean

# Yeniden build edin
./gradlew assembleDebug
```

### AAR Bulunamıyor

```bash
# AAR dosyasının varlığını kontrol edin
ls -lh artefacts/outline_mobile.aar

# build.gradle'daki path'i kontrol edin
grep "outline_mobile.aar" app/build.gradle
```

### VPN Permission Hatası

- Uygulamayı cihazdan kaldırıp yeniden yükleyin
- Settings > Apps > Outline VPN > Permissions kontrol edin

## Test Etme

1. Uygulamayı açın
2. Access key girin (örn: `ss://...`)
3. "Connect" butonuna tıklayın
4. VPN permission isteğini onaylayın
5. Durum "Connected" olmalı

## Notlar

- İlk build biraz zaman alabilir (dependencies indirilir)
- Emulator kullanıyorsanız VPN testi için gerçek cihaz önerilir
- VPN permission her cihazda bir kez verilir


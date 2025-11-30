# VPN Load Test Tool

Outline VPN sunucusunu yük testi için kullanılan araç.

## 🎯 Amaç

Bu tool, VPN sunucunuzun 50 eşzamanlı kullanıcı altında nasıl performans gösterdiğini test eder.

## 📋 Özellikler

- ✅ 50 eşzamanlı kullanıcı simülasyonu
- ✅ 60 saniye süreyle sürekli test
- ✅ Hız testi (MB/s)
- ✅ Gecikme testi (ms)
- ✅ Hata oranı analizi
- ✅ Çökme tespiti
- ✅ Detaylı performans raporu

## 🚀 Kullanım

```bash
cd tools
go run vpn_load_test.go
```

Veya build edip çalıştırın:

```bash
cd tools
go build -o vpn_load_test vpn_load_test.go
./vpn_load_test
```

## 📊 Test Parametreleri

- **Eşzamanlı Kullanıcı**: 50
- **Test Süresi**: 60 saniye
- **Test Host**: www.google.com:443
- **Test Veri Boyutu**: 1MB

## 📈 Test Sonuçları

Test sonunda şu bilgileri göreceksiniz:

- Toplam bağlantı sayısı
- Başarılı/başarısız bağlantı oranı
- Ortalama hız (MB/s)
- Ortalama gecikme (ms)
- Hata oranı (%)
- En yüksek/düşük performans
- Sunucu stabilite durumu

## ⚠️ Uyarılar

- Bu tool sunucunuza yük bindirecektir
- Production sunucularda dikkatli kullanın
- Test sırasında diğer kullanıcıların performansı etkilenebilir

## 🔧 Özelleştirme

`vpn_load_test.go` dosyasındaki sabitleri değiştirerek test parametrelerini özelleştirebilirsiniz:

```go
const (
    numClients   = 50        // Kullanıcı sayısı
    testDuration = 60 * time.Second  // Test süresi
    testHost     = "www.google.com:443"  // Test hostu
    testDataSize = 1024 * 1024  // Test veri boyutu
)
```


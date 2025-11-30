package main

import (
	"context"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/Jigsaw-Code/outline-sdk/transport"
	"github.com/Jigsaw-Code/outline-sdk/x/configurl"
)

const (
	numClients   = 50
	testDuration = 60 * time.Second // 60 saniye test
	testHost     = "www.google.com:443"
	testDataSize = 1024 * 1024 // 1MB test verisi
)

type ClientResult struct {
	ID           int
	Connected    bool
	SpeedMBps    float64
	LatencyMs    float64
	Errors       int
	SuccessCount int
	StartTime    time.Time
	EndTime      time.Time
}

func main() {
	fmt.Println("🚀 Outline VPN Load Test Başlatılıyor...")
	fmt.Printf("📊 Test Parametreleri:\n")
	fmt.Printf("   • Eşzamanlı Kullanıcı: %d\n", numClients)
	fmt.Printf("   • Test Süresi: %v\n", testDuration)
	fmt.Printf("   • Test Host: %s\n", testHost)
	fmt.Println()

	// Access key'i kullanıcıdan al
	var accessKey string
	fmt.Print("🔑 Access Key girin (ss://...): ")
	fmt.Scanln(&accessKey)
	if accessKey == "" {
		fmt.Println("❌ Access key boş olamaz!")
		return
	}

	fmt.Println("\n⏳ Bağlantılar kuruluyor...")

	results := make([]ClientResult, numClients)
	var wg sync.WaitGroup
	var mu sync.Mutex

	startTime := time.Now()

	// Paralel bağlantılar kur
	for i := 0; i < numClients; i++ {
		wg.Add(1)
		go func(clientID int) {
			defer wg.Done()
			result := testClient(clientID, accessKey)
			mu.Lock()
			results[clientID] = result
			mu.Unlock()
		}(i)

		// Bağlantılar arası küçük gecikme
		time.Sleep(100 * time.Millisecond)
	}

	wg.Wait()

	endTime := time.Now()
	totalDuration := endTime.Sub(startTime)

	// Sonuçları analiz et
	analyzeResults(results, totalDuration)
}

func testClient(clientID int, accessKey string) ClientResult {
	result := ClientResult{
		ID:        clientID,
		StartTime: time.Now(),
	}

	ctx, cancel := context.WithTimeout(context.Background(), testDuration+10*time.Second)
	defer cancel()

	// Dialer'ları oluştur
	providers := configurl.NewDefaultProviders()
	streamDialer, err := providers.NewStreamDialer(ctx, accessKey)
	if err != nil {
		fmt.Printf("[Client %d] ❌ StreamDialer oluşturulamadı: %v\n", clientID, err)
		result.Errors++
		return result
	}

	fmt.Printf("[Client %d] ✅ Bağlantı kuruldu\n", clientID)
	result.Connected = true

	// Test döngüsü
	testEndTime := time.Now().Add(testDuration)
	testCount := 0

	for time.Now().Before(testEndTime) {
		// Latency test (bağlantı kurma süresi)
		latencyStart := time.Now()
		conn, err := streamDialer.DialStream(ctx, testHost)
		if err == nil {
			latency := time.Since(latencyStart).Seconds() * 1000
			if result.LatencyMs == 0 {
				result.LatencyMs = latency
			} else {
				result.LatencyMs = (result.LatencyMs + latency) / 2
			}

			// Speed test (veri transferi)
			if testCount%3 == 0 {
				speedStart := time.Now()
				// Test verisi yaz
				testData := make([]byte, testDataSize)
				written, writeErr := conn.Write(testData)
				if writeErr == nil && written > 0 {
					duration := time.Since(speedStart).Seconds()
					if duration > 0 {
						speedMBps := float64(written) / (1024 * 1024) / duration
						if result.SpeedMBps == 0 {
							result.SpeedMBps = speedMBps
						} else {
							result.SpeedMBps = (result.SpeedMBps + speedMBps) / 2
						}
					}
				} else {
					result.Errors++
				}
			}

			// Okuma testi
			buf := make([]byte, 1024)
			_, readErr := conn.Read(buf)
			if readErr != nil && readErr != io.EOF {
				result.Errors++
			}

			conn.Close()
			result.SuccessCount++
		} else {
			result.Errors++
		}

		testCount++
		time.Sleep(1 * time.Second)
	}

	result.EndTime = time.Now()
	fmt.Printf("[Client %d] ✅ Test tamamlandı - Speed: %.2f MB/s, Latency: %.2f ms, Errors: %d, Success: %d\n",
		result.ID, result.SpeedMBps, result.LatencyMs, result.Errors, result.SuccessCount)

	return result
}

func analyzeResults(results []ClientResult, totalDuration time.Duration) {
	fmt.Println("\n" + "============================================================")
	fmt.Println("📊 TEST SONUÇLARI")
	fmt.Println("============================================================")

	connectedCount := 0
	totalSpeed := 0.0
	totalLatency := 0.0
	totalErrors := 0
	totalSuccess := 0

	for _, r := range results {
		if r.Connected {
			connectedCount++
			totalSpeed += r.SpeedMBps
			totalLatency += r.LatencyMs
			totalErrors += r.Errors
			totalSuccess += r.SuccessCount
		}
	}

	fmt.Printf("\n📈 Genel İstatistikler:\n")
	fmt.Printf("   • Toplam Kullanıcı: %d\n", numClients)
	fmt.Printf("   • Başarılı Bağlantı: %d (%.1f%%)\n", connectedCount, float64(connectedCount)/float64(numClients)*100)
	fmt.Printf("   • Başarısız Bağlantı: %d\n", numClients-connectedCount)
	fmt.Printf("   • Toplam Test Süresi: %v\n", totalDuration)

	if connectedCount > 0 {
		avgSpeed := totalSpeed / float64(connectedCount)
		avgLatency := totalLatency / float64(connectedCount)
		avgErrors := float64(totalErrors) / float64(connectedCount)
		avgSuccess := float64(totalSuccess) / float64(connectedCount)

		fmt.Printf("\n⚡ Performans Metrikleri:\n")
		fmt.Printf("   • Ortalama Hız: %.2f MB/s\n", avgSpeed)
		fmt.Printf("   • Ortalama Gecikme: %.2f ms\n", avgLatency)
		fmt.Printf("   • Ortalama Hata Sayısı: %.1f\n", avgErrors)
		fmt.Printf("   • Ortalama Başarılı İstek: %.0f\n", avgSuccess)

		// En iyi ve en kötü performans
		bestSpeed := 0.0
		worstSpeed := 999999.0
		bestLatency := 999999.0
		worstLatency := 0.0
		for _, r := range results {
			if r.Connected {
				if r.SpeedMBps > bestSpeed {
					bestSpeed = r.SpeedMBps
				}
				if r.SpeedMBps < worstSpeed && r.SpeedMBps > 0 {
					worstSpeed = r.SpeedMBps
				}
				if r.LatencyMs < bestLatency && r.LatencyMs > 0 {
					bestLatency = r.LatencyMs
				}
				if r.LatencyMs > worstLatency {
					worstLatency = r.LatencyMs
				}
			}
		}

		fmt.Printf("\n🏆 Performans Aralığı:\n")
		fmt.Printf("   • En Yüksek Hız: %.2f MB/s\n", bestSpeed)
		if worstSpeed < 999999 {
			fmt.Printf("   • En Düşük Hız: %.2f MB/s\n", worstSpeed)
		}
		fmt.Printf("   • En Düşük Gecikme: %.2f ms\n", bestLatency)
		fmt.Printf("   • En Yüksek Gecikme: %.2f ms\n", worstLatency)

		// Hata oranı
		totalRequests := totalErrors + totalSuccess
		errorRate := 0.0
		if totalRequests > 0 {
			errorRate = (float64(totalErrors) / float64(totalRequests)) * 100
		}
		fmt.Printf("\n⚠️  Hata Analizi:\n")
		fmt.Printf("   • Toplam İstek: %d\n", totalRequests)
		fmt.Printf("   • Toplam Hata: %d\n", totalErrors)
		fmt.Printf("   • Hata Oranı: %.2f%%\n", errorRate)

		if errorRate > 10 {
			fmt.Printf("   ⚠️  YÜKSEK HATA ORANI! Sunucu yük altında sorun yaşıyor olabilir.\n")
		} else if errorRate > 5 {
			fmt.Printf("   ⚠️  ORTA HATA ORANI. Sunucu performansı düşük olabilir.\n")
		} else {
			fmt.Printf("   ✅ DÜŞÜK HATA ORANI. Sunucu stabil görünüyor.\n")
		}

		// Çökme kontrolü
		if connectedCount < numClients*0.8 {
			fmt.Printf("\n❌ ÇÖKME TESPİT EDİLDİ!\n")
			fmt.Printf("   • %d%%'den fazla bağlantı başarısız oldu.\n", (numClients-connectedCount)*100/numClients)
		} else if avgSpeed < 0.5 {
			fmt.Printf("\n⚠️  PERFORMANS SORUNU!\n")
			fmt.Printf("   • Ortalama hız çok düşük (%.2f MB/s). Sunucu yavaş olabilir.\n", avgSpeed)
		} else if avgLatency > 5000 {
			fmt.Printf("\n⚠️  GECİKME SORUNU!\n")
			fmt.Printf("   • Ortalama gecikme çok yüksek (%.2f ms). Sunucu yavaş olabilir.\n", avgLatency)
		} else {
			fmt.Printf("\n✅ SUNUCU STABİL!\n")
			fmt.Printf("   • Tüm bağlantılar başarılı ve performans kabul edilebilir seviyede.\n")
		}
	} else {
		fmt.Printf("\n❌ TÜM BAĞLANTILAR BAŞARISIZ!\n")
		fmt.Printf("   • Sunucu erişilemiyor veya access key geçersiz.\n")
	}

	fmt.Println("\n============================================================")
}

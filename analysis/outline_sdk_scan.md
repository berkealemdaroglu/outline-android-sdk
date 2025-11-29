# Outline SDK Paket Analizi

Bu dokümantasyon, Outline SDK reposundaki bağlantı kurma ile ilgili paketlerin public API'lerini listeler.

## 1. Transport Paketleri

### 1.1. transport/shadowsocks

**Bağlantı Kurma Fonksiyonları:**

- `NewStreamDialer(endpoint transport.StreamEndpoint, key *EncryptionKey) (*StreamDialer, error)`
  - Shadowsocks proxy üzerinden stream bağlantısı kurmak için StreamDialer oluşturur
  - `StreamDialer.DialStream()` metodu ile bağlantı kurulur

- `NewPacketListener(endpoint transport.PacketEndpoint, key *EncryptionKey) (PacketListener, error)`
  - Shadowsocks proxy üzerinden UDP paket bağlantısı kurmak için PacketListener oluşturur
  - `PacketListener.ListenPacket()` metodu ile bağlantı kurulur

- `NewPacketConn(conn net.Conn, key *EncryptionKey) net.PacketConn`
  - Mevcut bir net.Conn'u Shadowsocks şifrelemesi ile wrap ederek PacketConn oluşturur

**Yardımcı Fonksiyonlar:**

- `NewEncryptionKey(cipherName string, secretText string) (*EncryptionKey, error)`
  - Shadowsocks şifreleme anahtarı oluşturur

- `NewPrefixSaltGenerator(prefix []byte) SaltGenerator`
  - Özel salt generator oluşturur (fingerprinting önleme için)

**Public Struct'lar:**

- `StreamDialer` - Stream bağlantıları için dialer
  - `DialStream(ctx context.Context, remoteAddr string) (transport.StreamConn, error)` - Bağlantı kurar
  - `SaltGenerator` - Salt generator ayarlanabilir
  - `ClientDataWait` - İlk paket bekleme süresi ayarlanabilir

- `PacketListener` - UDP paket bağlantıları için listener
  - `ListenPacket(ctx context.Context) (net.PacketConn, error)` - Paket bağlantısı kurar
  - `SetSaltGenerator(sg SaltGenerator)` - Salt generator ayarlar

- `EncryptionKey` - Şifreleme anahtarı
  - `SaltSize() int` - Salt boyutu
  - `TagSize() int` - Tag boyutu
  - `NewAEAD(salt []byte) (cipher.AEAD, error)` - AEAD cipher oluşturur

### 1.2. transport/socks5

**Bağlantı Kurma Fonksiyonları:**

- `NewClient(streamEndpoint transport.StreamEndpoint) (*Client, error)`
  - SOCKS5 proxy client'ı oluşturur
  - `Client.DialStream()` metodu ile stream bağlantısı kurulur
  - `Client.ListenPacket()` metodu ile UDP bağlantısı kurulur (EnablePacket çağrıldıktan sonra)

**Public Struct'lar:**

- `Client` - SOCKS5 client
  - `DialStream(ctx context.Context, dstAddr string) (transport.StreamConn, error)` - Stream bağlantısı kurar
  - `ListenPacket(ctx context.Context) (net.PacketConn, error)` - UDP paket bağlantısı kurar (EnablePacket gerekli)
  - `SetCredentials(username, password []byte) error` - Kimlik doğrulama bilgileri ayarlar
  - `EnablePacket(packetDialer transport.PacketDialer)` - UDP desteğini etkinleştirir

- `ReplyCode` - SOCKS5 hata kodları için tip

### 1.3. transport/tlsfrag

**Bağlantı Kurma Fonksiyonları:**

- `NewStreamDialerFunc(base transport.StreamDialer, frag FragFunc) (transport.StreamDialer, error)`
  - TLS Client Hello paketini frag fonksiyonuna göre bölen StreamDialer oluşturur
  - Fingerprinting önleme için kullanılır

- `NewFixedLenStreamDialer(base transport.StreamDialer, splitLen int) (transport.StreamDialer, error)`
  - TLS Client Hello paketini sabit bir pozisyonda bölen StreamDialer oluşturur
  - splitLen pozitif ise ilk parça, negatif ise ikinci parça uzunluğunu belirler

- `WrapConnFragFunc(base transport.StreamConn, frag FragFunc) (transport.StreamConn, error)`
  - Mevcut bir StreamConn'u frag fonksiyonu ile wrap eder

- `WrapConnFixedLen(base transport.StreamConn, splitLen int) (transport.StreamConn, error)`
  - Mevcut bir StreamConn'u sabit uzunlukta bölme ile wrap eder

**Public Tipler:**

- `FragFunc func(record []byte) (n int)` - Fragmentation fonksiyonu tipi

### 1.4. transport/tls

**Bağlantı Kurma Fonksiyonları:**

- `NewStreamDialer(baseDialer transport.StreamDialer, options ...ClientOption) (*StreamDialer, error)`
  - TLS ile wrap edilmiş StreamDialer oluşturur
  - `StreamDialer.DialStream()` metodu ile bağlantı kurulur

- `WrapConn(ctx context.Context, conn transport.StreamConn, serverName string, options ...ClientOption) (transport.StreamConn, error)`
  - Mevcut bir StreamConn'u TLS ile wrap eder

**Public Struct'lar:**

- `StreamDialer` - TLS StreamDialer
  - `DialStream(ctx context.Context, remoteAddr string) (transport.StreamConn, error)` - TLS bağlantısı kurar

- `ClientConfig` - TLS client konfigürasyonu
  - `ServerName` - SNI hostname
  - `NextProtos` - ALPN protokol listesi
  - `SessionCache` - TLS session cache
  - `CertVerifier` - Sertifika doğrulayıcı
  - `ToGoTLSConfig() *tls.Config` - Standart tls.Config'e dönüştürür

- `StandardCertVerifier` - Standart sertifika doğrulayıcı
  - `VerifyCertificate(info *CertVerificationContext) error` - Sertifikayı doğrular

- `CertVerificationContext` - Sertifika doğrulama bağlamı
  - `PeerCertificates` - Peer sertifikaları

**Public Fonksiyonlar:**

- `WithSNI(hostName string) ClientOption` - SNI hostname ayarlar
- `IfHost(matchHost string, option ClientOption) ClientOption` - Host'a göre koşullu option
- `WithALPN(protocolNameList []string) ClientOption` - ALPN protokol listesi ayarlar
- `WithSessionCache(sessionCache tls.ClientSessionCache) ClientOption` - Session cache ayarlar
- `WithCertVerifier(verifier CertVerifier) ClientOption` - Sertifika doğrulayıcı ayarlar

**Public Interface:**

- `CertVerifier` - Sertifika doğrulayıcı interface
  - `VerifyCertificate(info *CertVerificationContext) error`

### 1.5. transport/split

**Bağlantı Kurma Fonksiyonları:**

- `NewStreamDialer(dialer transport.StreamDialer, nextSplit SplitIterator) (transport.StreamDialer, error)`
  - Stream'i belirli noktalarda bölen StreamDialer oluşturur
  - Trafik analizi önleme için kullanılır

**Yardımcı Fonksiyonlar:**

- `NewFixedSplitIterator(n int64) SplitIterator`
  - Sabit bir pozisyonda tek bölme yapan SplitIterator oluşturur

- `NewRepeatedSplitIterator(splits ...RepeatedSplit) SplitIterator`
  - Tekrarlayan bölme noktaları için SplitIterator oluşturur

- `NewWriter(writer io.Writer, nextSegmentLength SplitIterator) io.Writer`
  - Split mantığı ile Writer oluşturur

**Public Tipler:**

- `SplitIterator func() int64` - Split iterator fonksiyon tipi

- `RepeatedSplit` - Tekrarlayan split konfigürasyonu
  - `Count int` - Kaç kez tekrarlanacak
  - `Bytes int64` - Her split'teki byte sayısı

## 2. Network Paketleri

### 2.1. network/lwip2transport (tun2socks benzeri)

**Bağlantı Kurma Fonksiyonları:**

- `ConfigureDevice(sd transport.StreamDialer, pp network.PacketProxy) (network.IPDevice, error)`
  - LwIP tabanlı IP device oluşturur ve yapılandırır
  - TCP stream'ler için StreamDialer, UDP paketler için PacketProxy kullanır
  - Singleton pattern kullanır (önceki device kapatılır)

**Public Struct:**

- `lwIPDevice` (network.IPDevice interface'ini implement eder)
  - `Write(b []byte) (int, error)` - IP paketi yazar (TCP/UDP'ye çevrilir)
  - `Read(p []byte) (int, error)` - IP paketi okur (TCP/UDP'den gelir)
  - `WriteTo(w io.Writer) (int64, error)` - IP paketlerini Writer'a yazar
  - `MTU() int` - Maksimum paket boyutu döner
  - `Close() error` - Device'ı kapatır

## 3. x/configurl (Access-Key Parsing)

**Bağlantı Kurma Fonksiyonları:**

- `NewStreamDialer(ctx context.Context, configText string) (transport.StreamDialer, error)`
  - Config URL string'inden StreamDialer oluşturur
  - Pipe-separated URL formatını parse eder (örn: "ss://...|tls://...")

- `NewPacketDialer(ctx context.Context, configText string) (transport.PacketDialer, error)`
  - Config URL string'inden PacketDialer oluşturur

- `NewPacketListener(ctx context.Context, configText string) (transport.PacketListener, error)`
  - Config URL string'inden PacketListener oluşturur

**Yardımcı Fonksiyonlar:**

- `ParseConfig(configText string) (*Config, error)`
  - Config string'ini parse eder ve Config struct'ına dönüştürür

- `SanitizeConfig(configStr string) (string, error)`
  - Config'ten hassas bilgileri temizler (logging için)

**Public Struct'lar:**

- `Config` - Parse edilmiş config
  - `URL url.URL` - Mevcut katmanın URL'i
  - `BaseConfig *Config` - Alt katman config'i (nested)

- `ProviderContainer` - Provider container
  - `StreamDialers ExtensibleProvider[transport.StreamDialer]` - StreamDialer provider'ları
  - `PacketDialers ExtensibleProvider[transport.PacketDialer]` - PacketDialer provider'ları
  - `PacketListeners ExtensibleProvider[transport.PacketListener]` - PacketListener provider'ları
  - `NewStreamDialer(...)` - StreamDialer oluşturur
  - `NewPacketDialer(...)` - PacketDialer oluşturur
  - `NewPacketListener(...)` - PacketListener oluşturur

- `ExtensibleProvider[ObjectType comparable]` - Genişletilebilir provider
  - `RegisterType(subtype string, newInstance BuildFunc[ObjectType])` - Yeni tip kaydeder
  - `NewInstance(ctx context.Context, config *Config) (ObjectType, error)` - Instance oluşturur

**Public Fonksiyonlar:**

- `NewProviderContainer() *ProviderContainer` - Boş provider container oluşturur
- `NewDefaultProviders() *ProviderContainer` - Varsayılan provider'larla container oluşturur
- `RegisterDefaultProviders(c *ProviderContainer) *ProviderContainer` - Varsayılan provider'ları kaydeder

**Public Interface:**

- `TypeRegistry[ObjectType any]` - Tip kayıt interface'i
  - `RegisterType(subtype string, newInstance BuildFunc[ObjectType])`

- `BuildFunc[ObjectType any]` - Build fonksiyon tipi
  - `func(ctx context.Context, config *Config) (ObjectType, error)`

## 4. dns (Resolver)

**Bağlantı Kurma Fonksiyonları:**

- `NewStreamDialer(resolver Resolver, dialer transport.StreamDialer) (transport.StreamDialer, error)`
  - DNS resolver kullanan StreamDialer oluşturur
  - Happy Eyeballs v2 ile IPv4/IPv6 bağlantıları dener
  - Hostname'leri IP adreslerine çevirir

**DNS Resolver Oluşturma Fonksiyonları:**

- `NewUDPResolver(pd transport.PacketDialer, resolverAddr string) Resolver`
  - DNS-over-UDP resolver oluşturur (port 53)

- `NewTCPResolver(sd transport.StreamDialer, resolverAddr string) Resolver`
  - DNS-over-TCP resolver oluşturur (port 53)

- `NewTLSResolver(sd transport.StreamDialer, resolverAddr string, resolverName string) Resolver`
  - DNS-over-TLS resolver oluşturur (port 853)

- `NewHTTPSResolver(sd transport.StreamDialer, resolverAddr string, url string) Resolver`
  - DNS-over-HTTPS resolver oluşturur (port 443)

**Yardımcı Fonksiyonlar:**

- `NewQuestion(domain string, qtype dnsmessage.Type) (*dnsmessage.Question, error)`
  - DNS sorusu oluşturur (FQDN formatına çevirir)

**Public Interface:**

- `Resolver` - DNS resolver interface
  - `Query(ctx context.Context, q dnsmessage.Question) (*dnsmessage.Message, error)` - DNS sorgusu yapar

- `FuncResolver` - Fonksiyon tabanlı resolver
  - `Query(...)` - Interface'i implement eder

## 5. x/tools (Örnek CLI'lar)

Bu paket örnek CLI uygulamaları içerir:

- `fetch/` - Proxy üzerinden HTTP fetch yapan CLI
- `fetch-speed/` - Proxy hız testi yapan CLI
- `http2transport/` - HTTP/2 transport testi yapan CLI
- `resolve/` - DNS çözümleme testi yapan CLI
- `test-connectivity/` - Bağlantı testi yapan CLI

Bu araçlar bağlantı kurma için doğrudan API sağlamaz, ancak SDK'nın nasıl kullanılacağına dair örnekler içerir.

## Özet

### Stream Bağlantıları İçin Ana Fonksiyonlar:

1. **Shadowsocks**: `shadowsocks.NewStreamDialer()` → `StreamDialer.DialStream()`
2. **SOCKS5**: `socks5.NewClient()` → `Client.DialStream()`
3. **TLS**: `tls.NewStreamDialer()` → `StreamDialer.DialStream()`
4. **TLS Fragmentation**: `tlsfrag.NewStreamDialerFunc()` veya `tlsfrag.NewFixedLenStreamDialer()`
5. **Split**: `split.NewStreamDialer()`
6. **DNS Resolver**: `dns.NewStreamDialer()` (Happy Eyeballs ile)
7. **Config URL**: `configurl.NewStreamDialer()` (tüm katmanları birleştirir)

### UDP/Packet Bağlantıları İçin Ana Fonksiyonlar:

1. **Shadowsocks**: `shadowsocks.NewPacketListener()` → `PacketListener.ListenPacket()`
2. **SOCKS5**: `socks5.NewClient()` → `Client.EnablePacket()` → `Client.ListenPacket()`
3. **Config URL**: `configurl.NewPacketListener()` veya `configurl.NewPacketDialer()`

### TUN2SOCKS Benzeri:

1. **LwIP Device**: `lwip2transport.ConfigureDevice()` → `IPDevice.Write()` / `IPDevice.Read()`

### Config Parsing:

1. **Config URL**: `configurl.ParseConfig()` → `configurl.NewStreamDialer()` / `configurl.NewPacketDialer()` / `configurl.NewPacketListener()`


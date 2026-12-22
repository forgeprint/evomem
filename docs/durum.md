# Durum

Bu dosya **her oturum sonunda üzerine yazılır**: işler şu an nerede, sırada ne
var. Biten işin anlatısı burada durmaz — o `ilerleme.md`'de ve ilgili
`adr/` kaydındadır. Bir madde "tamam" olduğunda buradan silinir.

Son güncelleme: 2026-12-22 · Sürüm: **v0.2.0 yayında** (2026-12-14); imaj GHCR'de public

**Faz 6–13'ün kod işleri `main`'de** (d5014f8, 2026-12-13). Açık PR yok
(2026-12-14: #42–#47 birleşti; 2026-12-22: #53, #54). **Faz 14–25 sıralandı**
(2026-12-14); Faz 14 ve Faz 15'in testleri yapıldı, ötekilerin kararı
verilmedi.
`main`'in CI'ı yeşil: `go`, `crosscheck`, `flutter`, `race`, `postgres`.
Kalanların çoğu cihazda ya da gerçek hizmetle deneme **[SEN]**; kodda kalan
iki kutu (arka planda kayıt, paylaşım menüsü) kararı bekliyor.

---

## Fazlar

| Faz | Durum |
| - | - |
| 1 Monorepo + SQLite deposu | tamam |
| 2 MCP sunucusu | tamam |
| 3 Flutter uygulaması | tamam — tarayıcıda, iOS simülatöründe ve Android emülatöründe çalışıyor; gerçek bir telefonda denenmedi |
| 4 Telegram + Jira + HTTP girişi | tamam — gerçek bot / gerçek Jira ile denenmedi |
| 5 Sync + arşivleme | tamam |
| 6 Temizlik ve gerçeklik | kod işleri tamam; üç [SEN] maddesi açık |
| 7 MCP erişimi | kod işleri tamam (ADR-0041, ADR-0042); gerçek istemciyle deneme [SEN] |
| 8 Geri çağırma kalitesi | tamam; gerçek modelle ölçüldü (ADR-0043) |
| 9 Kaynaklar | Markdown (ADR-0044), GitHub bağlayıcısı ve Apple Notes tarifi (ADR-0047) tamam, `main`'de; toplu onay ölçümü bekliyor; gerçek deneme [SEN] |
| 10 Küme sync | Tamam (ADR-0049, `main`'de): telefonda salt okunur küme kopyası; cihazda uçak modu denemesi [SEN] |
| 11 Mobil | Kısmen (ADR-0050, `main`'de): Türkçe, 9 ekranda erişilebilirlik testi, Android release imzası; arka plan kaydı ve paylaşım menüsü yapılmadı; cihazda deneme [SEN] |
| 12 İşletim | Tamam (ADR-0048, `main`'de): CI'da `race` ve `postgres` işleri, log sınırı, yedek tarifi, GHCR iş akışı, kurulum betiği; v0.2.0 yayında, imaj public ve attestation'ı doğrulandı |
| 13 Uzun notlar, model olmadan geri çağırma | kod işleri tamam (ADR-0045), `main`'de; 1a [SEN] |
| 14 MCP uyum denetimi, `instructions` | kod işleri tamam (ADR-0051); stdio iptali karar bekliyor (ADR-0040) |
| 15 Köken regresyonu ve miras | testler tamam; miras, istem işareti ve zehirleme düzeneği karar bekliyor (ADR-0009) |
| 16 Geri çağırma ölçümü | başlamadı; karar istemez |
| 17 Türkçe normalleştirme | başlamadı; Faz 16'nın testine ve ADR-0003 kararına bağlı |
| 18 Düzeltme geçmişi, "yerini alır" | başlamadı; önce karar (ADR-0012/0019/0020, ADR-0013/0042) |
| 19 Notlar MCP kaynağı olarak | başlamadı; önce yeni ADR |
| 20 Hafıza taşınabilirliği | başlamadı; önce karar (`source_type`, döküm biçimi) |
| 21 Web'den yakalama | başlamadı; önce karar (ADR-0009, ADR-0010, ADR-0002) |
| 22 Öneriyi istemcide onaylama | başlamadı; önce karar (ADR-0042) |
| 23 Yeni çekme kaynakları | başlamadı; önce karar (hangisi; ADR-0002) |
| 24 İki cihazda düzenleme | başlamadı; önce karar (ADR-0012); Faz 18'in sayımına bağlı |
| 25 OAuth | başlamadı; istenmezse açılmaz (ADR-0041, ADR-0030) |

Plan dışı işler (`plan.md`'deki "Plan dışı" bölümleri): döküm, dağıtım,
kümeler, bağlayıcılar, panel, PostgreSQL göçü — oradaki tek açık kutu
(kümelerin senkronize olması) Faz 10'a bağlandı.

## Ne var

Tek statik Go ikilisi, çalışma zamanı bağımlılığı yok.

```
shared/models      Note, açık uçlu source_type, metadata uzatma noktası,
                   elde yazılmış ULID, tainted işareti
shared/audio       nota ait kayıtların dosya deposu
shared/database    SQLite (tek yazıcılı iki havuz, FTS5) ve PostgreSQL arka uçları,
                   delta izleme, tombstone, öneriler, kümeler, arşivleme
core/mcp           JSON-RPC, stdio ve HTTP; araçlar okur, önerir, gruplar
core/api           HTTP girişi, not/küme/token/bağlantı/öneri uçları, sync uçları,
                   `/mcp`, Telegram ve Jira webhook'ları
core/connect       çekme bağlayıcıları (Jira, GitHub), mühürlü kimlik bilgileri
core/organize      kümesiz notları bir modele gruplatır (OpenAI-uyumlu ya da Claude)
core/sync          Remote arayüzü, worker, PostgreSQL transportu
core/transcribe    ses dökümü, üç sonlu kuyruk
cmd/evomem         alt komutlar
apps/mobile        Flutter (Riverpod, go_router, sqflite, very_good_analysis, l10n);
                   aynı kod tarayıcıda da koşuyor (`apps/web` boş)
```

Go şema sürümü **8**, mobil şema **v7**. Go bağımlılıkları yalnızca
`modernc.org/sqlite` ve `jackc/pgx/v5`, ikisi de vendor'lı ve saf Go. Sürümler
`go.mod` ve `apps/mobile/pubspec.yaml`'da; dependabot güncelliyor, buraya
yazılmıyor.

## Çalıştırma

```sh
cp .env.example .env     # üç sır doldurulur
docker compose up -d     # db + server + web, hepsi loopback'te
docker compose run --rm sync
```

Web <http://localhost:8080>, sunucu <http://localhost:8787>, PostgreSQL
`127.0.0.1:5432`. Ayrıntı `docs/docker.md`'de.

**Bu makinede portlar farklı** (2026-12-22): 5432 ve 8787'yi başka projeler
tutuyor. `.env` bu yüzden `POSTGRES_PORT=5433` ve `EVOMEM_PORT=8788` diyor;
MCP kaydının DSN'i de 5433'te. Beş konteynerin beşi ayakta (hepsi
`restart: unless-stopped`). Önceki hâlin dökümü `~/.evomem/backups/` altında.

**MCP kaydı `dist/evomem`'i göstermemeli.** `scripts/release.sh` `dist/`'i
siler; kayıt `~/.local/bin/evomem`'de (`scripts/install.sh` oraya kurar) ve
yeni sürümden sonra `install.sh` tekrar çalıştırılır.

**MCP'yi aynı hafızaya bağlamayı unutma.** `evomem mcp` de her komut gibi depo
seçiyor: `EVOMEM_STORE_DSN` varsa PostgreSQL, yoksa `~/.evomem/evomem.db`.
Ortamı boş bir MCP yapılandırması dizüstünün dosyasını okur ve ajan **boş** bir
hafıza görür. `EVOMEM_POSTGRES_DSN` ayrı şey: `evomem sync`'in ittiği ayna.

## Komutlar

```sh
./scripts/ci.sh              # CI'ın Go tarafında çalıştırdığı her şey
./scripts/test-postgres.sh   # PostgreSQL'e karşı testler (CI dışında, bilinçli)
./scripts/build.sh           # dist/evomem
cd apps/mobile && dart format --output=none --set-exit-if-changed . \
  && flutter analyze && flutter test
```

Alt komutların listesi `evomem help`'te; buraya kopyalanmıyor.

## Yön (2026-10-09, kullanıcıdan)

**Web önce, mobil sonra.** Not döngüsünün tamamı — not oluşturma, notların
yapay zekâ ile kümelere oturması — önce tarayıcıda denenebilsin. Web bir yan
ürün değil, test yüzeyi.

**Mimari genişletilebilir olsun:** sırada notları organize eden yapay zekâ ve
onu Claude'a bağlayan MCP özellikleri var. Sökülmeden yerine konamayacak hiçbir
şey tasarlanmamalı.

## Sırada — [SEN]

1. **DCO GitHub App'i kaldır** (organizasyon ayarları → GitHub Apps). `dco`
   workflow'uyla aynı şeyi iki kez söylüyor; zorunlu olan yalnızca workflow.
2. **Tünel kur** (cloudflared ya da ngrok) → Telegram ve Jira webhook'ları
   `evomem serve`'e ulaşsın. `evomem serve` TLS sunmuyor, bilinçli (ADR-0010).
3. **Gerçek bot / gerçek Jira ile dene.** Adımlar `docs/api.md`'de.
4. **Flutter sabiti** (`ci.yml`'da 3.47.5): very_good_analysis 11.1.0
   Dart ^3.14 istiyor; #44 bu yüzden main'i kırdı, #45'te 11.0.0'a geri
   alındı. Dependabot yeniden açarsa, Flutter yükseltilmeden geçmez.
   Yükseltmek ayrı iş, yerel SDK da yükselmeli.
5. **Dependabot PR'larına bak.** `gomod` güncellemesi kabul edilirse elle
   `go mod vendor` ister.
6. **Faz 13 madde 1a:** gerçek istemcide 100.000 karakterlik notu
   `get_note` ile okumayı dene (yalnızca 1b'nin önceliğini belirler).
7. **ADR-0017 satır 58'e değişiklik notu** — "`ci.yml` uses `@v7`" diyor,
   `ci.yml` SHA'ya sabitli. Kayıt değişikliği senin kararın.
8. **Telefonda dene** (`docs/phone.md`): Android anahtarını üret,
   `key.properties` yaz, kur; uçak modunda Gruplar ekranı (ADR-0049); Türkçe
   metinleri ekranda oku.
9. **GitHub bağlayıcısını gerçek token'la dene**; Apple Notes kısayolunu
   cihazda kur (`docs/api.md`).
10. **Web uygulamasında sunucu adresini güncelle.** Tarayıcıda `:8787` kayıtlıysa
   `http://127.0.0.1:8788` olmalı; 8787 bu makinede başka bir projede.

## Sırada — kod

Sıra 2026-12-06'da verildi: **Faz 6–12**, kutularıyla `plan.md`'de.
2026-12-14'te **Faz 14–25** eklendi (2026-12-13 araştırmasından; gerekçe
`ilerleme.md`'de o tarihli bölümde). Öneri olarak yazıldı: her fazın "Önce
karar" satırı açık.

- **Karar beklemeden başlayabilen:** Faz 16 (ölçüm). Gerçek dış hizmet
  istemez; deneyleri yerel modelle koşar.
- **Açık soru (Faz 15'te bulundu):** `PUT /notes/{id}` metadata'yı bütünüyle
  değiştiriyor; `tainted`'ı içermeyen bir gövde işareti siler. Telefon
  notun tam metadata'sını gönderiyor, yani bugün kaybolmuyor. Sunucu
  işareti kendisi mi korumalı? ADR-0019 / ADR-0021 kararı.
- **Faz 14'ten kalan iki karar** (ADR-0051 "Not decided here"): stdio iptali
  (ADR-0040); araç çağrılarına hız sınırı.
- **Beklenen kararlar, sırayla:** türetilmiş
  içerikte köken mirası (ADR-0009); Türkçe normal biçimi (ADR-0003, şema 9);
  düzeltme geçmişinin kapsamı (ADR-0012/0019/0020); kaynak yeteneği (yeni
  ADR). Faz 20–25'inkiler `plan.md`'de.
- **Açık soru:** ADR-0003 "PostgreSQL has no built-in Turkish dictionary"
  diyor; araştırma notuna göre PostgreSQL belgesi `turkish`'i yerleşik
  Snowball dilleri arasında sayıyor. İkisi de çalıştırılmadı; Faz 16'nın iki
  kelimelik testi kapatır. ADR'ye dokunulmadı.
- **Tam rapor depoda izlenmiyor:** `reports/` ve `research_notes/`
  commit edilmedi; izlenip izlenmeyeceği karar bekliyor.

- **Faz 6'nın kod işleri bitti** (`ilerleme.md`, 2026-12-06 ikinci bölüm).
  Kalan iki madde senin: ADR-0017 notu, gerçek Telegram/Jira/uzak
  PostgreSQL denemesi.
- **Faz 7'nin kod işleri bitti** (`ilerleme.md`, 2026-12-06 son iki bölüm):
  `POST /mcp` (ADR-0041), `/proposals` uçları ve paneldeki Öneriler ekranı
  (ADR-0042). Kalan [SEN]: Claude Code'dan (`claude mcp add --transport
  http`) ve tünel arkasından claude.ai'dan gerçek istemciyle deneme.
- **Faz 13'ün kod işleri bitti** (`main`'de).
  `get_note` 20.000 karakterlik parçalar; "biri hariç hepsi" ikinci turu
  (`partial`); kelime parçası için trigram dizini, şema 8. Modelsiz tam
  metin: ADR-0043 kümesi 0.087 → 0.152, kelime parçası / tanımlayıcı / yol
  / fazla kelime → 1.0; hibrit 0.696 → 0.739; yok-konu sorguları tam
  metinde 0, hibritte 11, Faz 13'ten önceyle aynı (ADR-0045 §7). pg_trgm
  kuramayan bir PostgreSQL rolünün deposu yine açılıyor, yalnız kelime
  parçası araması kapalı.
- **Anlam tabanı: etiketlendi, giderilmedi** (ADR-0046, `main`'de). Hiçbir eşik
  konusuz sorguları doğru isabetlerden ayırmıyor (ölçüldü); taban 0.25'te
  kaldı. Yalnız anlamla bulunan isabet `meaning_only` + `similarity`
  taşıyor; `search_notes` "may not be about it" diyor. 11 sızıntının 11'i
  işaretli, recall değişmedi.
- **Faz 9–12 bitti**, hepsi `main`'de (11'in iki kutusu hariç). Her
  fazın kararı ve sapması `plan.md`'de, kayıtları ADR-0047–0050.
- **Faz 8 bitti** (PR #31'in ikinci commit'i). Gerçek modelle ölçüldü: recall@5 tam metin
  0.087, hibrit 0.696; anlam tabanı 0.25 (kullanıcı seçti), tekrar eşiği
  0.92 — ikisi de ADR-0043'te sayılarıyla. Taban 25 notluk kümede ölçüldü;
  büyük depoda konusu olmayan arama yine de bir iki not döndürebilir. Compose'daki `server` `embedder`'a ağ üzerinden
  ulaşıyor (2026-12-22'de görüldü: 11 not gömüldü).
- **Faz 11'de kalan iki kutu** (arka planda kayıt, paylaşım menüsü) cihaz
  ve yerel kod istiyor; paylaşım yeni bir eklenti, yani ADR-0002 kararı.
  Kullanıcı karar verene kadar açık.
- **Toplu onay — şimdilik yapılmamalı.** ADR-0021 bunu "sürtünme koruma mı
  tiyatro mu, kullanımla anlaşılacak" koşuluna bağladı. 2026-10-10'da ölçüldü:
  depoda 10 not, `tainted` olan 0. Faz 9'da yeniden ölçülecek.


**Hiç denenmedi:** gerçek bir Telegram botu, gerçek bir Jira instance'ı, uzak
bir PostgreSQL (`sslmode=require`), gerçek bir telefon. Neyin gerçekten
çalıştığının görüldüğü `ilerleme.md`'de "Doğrulama kaydı" bölümünde.

## Bilinen sınırlar (hata değil, karar)

- **Döküm dili sabit değil; whisper buluyor.** `.env`'de `WHISPER_LANGUAGE`
  ile yeniden sabitlenir. İstekteki `language` bu serviste etkisiz. → ADR-0039
- **Döküm kuyruğu üç sonla boşalıyor**: düştü (yeniden denenir), vazgeçildi
  (ses 24 saattir hiçbir yerde), içinde konuşma yok. `evomem transcribe
  -retry <id>` birini geri koyar. 24 saat seçilmiş bir sayı. → ADR-0039
- **Sunucu erişim logu 10 MiB'te `.1`'e dönüyor**, tek yedek. → ADR-0048
- **Proje adları cihazda tutuluyor.** Proje bir tabloda satır değil; altına
  not dosyalanınca her yerde var olur.
- **Web'de ayarlar origin başına.** `localhost:8080`'de kaydedilen adres
  `127.0.0.1:8080`'de yok.
- **Tarayıcıda kayıt sayfa yenilenirse gider** (`recording_lost` işaretiyle,
  sessizce değil). → ADR-0029
- **Kümeler çevrimdışı salt okunur**: son cevabın kopyası gösterilir,
  düzenleme kapalı. → ADR-0049
- **Giriş yok, cihaz başına token var; token'ın süresi dolmuyor**, iptal
  ediliyor. Yalnızca HTTP'yi korur — veritabanı dosyası ya da DSN elinde olan
  her şeye sahip. → ADR-0030
- **Tam metinde gövdeleme yok**; `ı` → `i` artık iki tarafta da katlanıyor.
  Model varsa anlamla arama boşluğun çoğunu kapatıyor. → ADR-0003, ADR-0043
- **Kelime parçası araması `ı`'yı katlamıyor ve sırasız** (yeniden eskiye,
  kelime eşleşmelerinin arkasında); 3 harften kısa parça yok sayılıyor;
  SQLite dosyası ~2 kat büyüyor. `I`/`ı` iki arka uçta da ayrı, `İ` → `i`.
  → ADR-0045 §3
- **İkinci tur yalnızca 3–8 farklı kelimelik sorguda**, "biri hariç hepsi";
  iki kelimelik sorgu boş dönebilir. → ADR-0045 §1
- **Anlam tabanı, bir notla kelime paylaşan konusuz aramaya not
  döndürüyor** (ölçüldü: 10 sorguya 11 not). Giderilmedi, işaretleniyor:
  `meaning_only`. Eşik ayırmıyor. → ADR-0046
- **Anlam tabanı 0.25 bazı doğru notları da dışarıda bırakıyor** (ölçümde
  recall 0.96 yerine 0.70); karşılığında konusu olmayan bir arama boş
  dönüyor. Çeviriyle yazılmış tekrar bulunmuyor (0.77). Uzun notun yalnızca
  başı anlamla aranıyor: Ollama girdiyi 2048 token'da kesiyor (ölçüldü;
  `num_ctx` 8192 verilince de), Türkçede ~8.400 karakter. → ADR-0043
- **Jira imzasında replay penceresi yok.** → ADR-0010
- **İçe aktarılmış yabancı bir Markdown dosyası sonradan düzenlenirse yeniden
  içe aktarımda yeni not olur** (id'si yok, içerik artık eşleşmiyor);
  `evomem duplicates` ikisini listeler. Vault özellikleri (`tags`) aranmıyor.
  Silinen notun dosyası, tombstone'u arşivlenene kadar atlanıyor; sonra eski
  export onu geri getirir. Gerçek Obsidian ile denenmedi. → ADR-0044
- **Yeni bir adaptör `MarkTainted` çağırmayı unutursa** özellik
  kaybolur. Yeni bir `SourceType` ya da çekme bağlayıcısı getiriyorsa test
  yakalıyor (`provenance_test.go`); var olan türü kullanan ikinci bir
  adaptörü yakalamıyor. → ADR-0009
- **Arşivleme senkronize edilmemiş notu silmiyor.** → ADR-0012
- **Flutter testleri `databaseFactoryFfiNoIsolate` kullanmak zorunda.** Yeni
  bir test dosyası `test/sqflite_test_setup.dart`'ı kullanmalı.
- **`evomem mcp -quiet` yalnızca stderr'i susturur.**
- **stdio'da bir sorgu iptal edilemiyor**; `notifications/cancelled`
  yok sayılıyor. HTTP'de istemcinin kapatması sorguyu iptal ediyor.
  → ADR-0040, ADR-0041
- **`/mcp` dizine listelenemez**: OAuth yok, cihaz token'ı statik başlık.
  claude.ai'ya bağlamak için herkese açık HTTPS (443) tünel şart. → ADR-0041
- **Sunucunun yazma zaman aşımı 15 sn**; `/mcp`'deki bir araç çağrısı da buna
  tabi (claude.ai 240 sn bekliyor). Kişisel depoda sorun görülmedi.
- **Saklanan ses kopyasını hiçbir şey budamıyor.** → ADR-0038
- **`main` korumalı**: zorunlu check `go`/`flutter`/`crosscheck`/`dco`, strict,
  doğrusal geçmiş, onay şartı yok, `enforce_admins: false`. Bot commit'leri
  `dco`'dan muaf.
- **`.claude/skills/` altındaki yedi skill genel uzman**, bu depo için
  yazılmadılar. Çeliştikleri yerde depo geçerli: `CLAUDE.md` §5 ve
  `.claude/rules/`.

## Yeni oturuma nasıl başlanır

`CLAUDE.md` §0'daki sıra. Kısaca: bu dosya, `CLAUDE.md`, `ilerleme.md`'nin son
bölümü, dokunacağın kararın `adr/` kaydı.

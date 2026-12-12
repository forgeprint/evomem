# Durum

Bu dosya **her oturum sonunda üzerine yazılır**: işler şu an nerede, sırada ne
var. Biten işin anlatısı burada durmaz — o `ilerleme.md`'de ve ilgili
`adr/` kaydındadır. Bir madde "tamam" olduğunda buradan silinir.

Son güncelleme: 2026-12-12 · Sürüm: **v0.1.1 yayında**

**Faz 9–12 yığılı PR'larda bitti** (2026-12-12): #35 Faz 9 → #36 Faz 12 →
#37 Faz 10 → Faz 11 PR'ı. Birleştirme sırası: #34 → #32 → #33 → #35 → #36 →
#37 → Faz 11. Hiçbiri birleşmedi.

`main`'de Faz 6–9'un kodu var: #31, 2026-12-11'de squash ile birleşti
(1d326dc). **Faz 13'ün kod işleri bitti**: PR #32 (`recall-without-model`),
ADR-0045. Üstüne **anlam tabanı** işi: PR #33 (`meaning-only-hits`, #32'nin
üstünde), ADR-0046. İkisi de birleşmeyi bekliyor; `flutter` kontrolü
`main`'de #29'dan beri kırmızı (very_good_analysis 11.1.0 Dart ^3.14
istiyor, CI 3.13.4'e sabitli). **PR #34** onu 11.0.0'a geri alıyor; önce o
birleşmeli. Yerel Flutter
SDK, `main`'deki very_good_analysis 11.1.0'ı (#29, Dart ^3.14 istiyor)
çözemiyor; mobil kontrolleri GitHub CI koşuyor.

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
| 9 Kaynaklar | Markdown (ADR-0044), GitHub bağlayıcısı ve Apple Notes tarifi (ADR-0047) tamam, PR #35; toplu onay ölçümü bekliyor; gerçek deneme [SEN] |
| 10 Küme sync | Tamam (ADR-0049, dal `phase-10-offline-clusters`): telefonda salt okunur küme kopyası; cihazda uçak modu denemesi [SEN] |
| 11 Mobil | Kısmen (ADR-0050, dal `phase-11-mobile`): Türkçe, 9 ekranda erişilebilirlik testi, Android release imzası; arka plan kaydı ve paylaşım menüsü yapılmadı; cihazda deneme [SEN] |
| 12 İşletim | Tamam (ADR-0048, dal `phase-12-ops`): CI'da `race` ve `postgres` işleri, log sınırı, yedek tarifi, GHCR iş akışı (koşmadı), kurulum betiği; v0.2.0 etiketi [SEN] |
| 13 Uzun notlar, model olmadan geri çağırma | kod işleri tamam (ADR-0045), PR #32; 1a [SEN] |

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
core/connect       çekme bağlayıcıları (Jira), mühürlü kimlik bilgileri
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
4. **Açık dependabot PR'larına bak.** `gomod` güncellemesi kabul edilirse elle
   `go mod vendor` ister.
5. **Eski dallar:** `instruction-layer`, `mcp-over-http`, `recall-quality`,
   `markdown-io` — hepsi `main`'de; silmek senin kararın.
5a. **Faz 13 madde 1a:** gerçek istemcide 100.000 karakterlik notu
   `get_note` ile okumayı dene (yalnızca 1b'nin önceliğini belirler).
6. **ADR-0017 satır 58'e değişiklik notu** — "`ci.yml` uses `@v7`" diyor,
   `ci.yml` SHA'ya sabitli. Kayıt değişikliği senin kararın.
7. Sonraki sürüm: `git tag -a vX.Y.Z -m "vX.Y.Z" && git push origin vX.Y.Z`,
   sonra taslağı oku ve yayınla (ADR-0017). İlk `v*` etiketi `image.yml`'ı
   ilk kez koşturur (hiç koşmadı); sonra GHCR'de `evomem` paketini public yap.
8. **Telefonda dene** (`docs/phone.md`): Android anahtarını üret,
   `key.properties` yaz, kur; uçak modunda Gruplar ekranı (ADR-0049); Türkçe
   metinleri ekranda oku.
9. **GitHub bağlayıcısını gerçek token'la dene**; Apple Notes kısayolunu
   cihazda kur (`docs/api.md`).

## Sırada — kod

Sıra 2026-12-06'da verildi: **Faz 6–12**, kutularıyla `plan.md`'de.

- **Faz 6'nın kod işleri bitti** (`ilerleme.md`, 2026-12-06 ikinci bölüm).
  Kalan iki madde senin: ADR-0017 notu, gerçek Telegram/Jira/uzak
  PostgreSQL denemesi.
- **Faz 7'nin kod işleri bitti** (`ilerleme.md`, 2026-12-06 son iki bölüm):
  `POST /mcp` (ADR-0041), `/proposals` uçları ve paneldeki Öneriler ekranı
  (ADR-0042). Kalan [SEN]: Claude Code'dan (`claude mcp add --transport
  http`) ve tünel arkasından claude.ai'dan gerçek istemciyle deneme.
- **Faz 13'ün kod işleri bitti** (`recall-without-model`, push edilmedi).
  `get_note` 20.000 karakterlik parçalar; "biri hariç hepsi" ikinci turu
  (`partial`); kelime parçası için trigram dizini, şema 8. Modelsiz tam
  metin: ADR-0043 kümesi 0.087 → 0.152, kelime parçası / tanımlayıcı / yol
  / fazla kelime → 1.0; hibrit 0.696 → 0.739; yok-konu sorguları tam
  metinde 0, hibritte 11, Faz 13'ten önceyle aynı (ADR-0045 §7). pg_trgm
  kuramayan bir PostgreSQL rolünün deposu yine açılıyor, yalnız kelime
  parçası araması kapalı. PR #32.
- **Anlam tabanı: etiketlendi, giderilmedi** (ADR-0046, PR #33). Hiçbir eşik
  konusuz sorguları doğru isabetlerden ayırmıyor (ölçüldü); taban 0.25'te
  kaldı. Yalnız anlamla bulunan isabet `meaning_only` + `similarity`
  taşıyor; `search_notes` "may not be about it" diyor. 11 sızıntının 11'i
  işaretli, recall değişmedi.
- **Faz 9–12'nin kararları verildi (2026-12-12)**, `plan.md`'de her fazın
  başında. Sıra: Faz 9 (Apple Notes tarifi, GitHub bağlayıcısı) → Faz 12
  (`-race`, yedek, log, PostgreSQL CI'da, GHCR) → Faz 10 (küme önbelleği) →
  Faz 11 (l10n, erişilebilirlik, imza, arka plan, paylaşım). Her faz
  #33'ün üstüne yığılan bir PR; #34'ün iki commit'i dala alındı (cherry-pick).
- **Faz 8 bitti** (PR #31'in ikinci commit'i). Gerçek modelle ölçüldü: recall@5 tam metin
  0.087, hibrit 0.696; anlam tabanı 0.25 (kullanıcı seçti), tekrar eşiği
  0.92 — ikisi de ADR-0043'te sayılarıyla. Taban 25 notluk kümede ölçüldü;
  büyük depoda konusu olmayan arama yine de bir iki not döndürebilir. Denenmedi: compose'daki `server`'ın `embedder`'a ağ
  üzerinden ulaşması (ölçüm geçici, loopback'e açılmış bir konteynerle
  yapıldı).
- **Faz 9 başladı: Markdown içe/dışa aktarım bitti** (PR #31'in üçüncü
  commit'i). `evomem import` /
  `evomem export`, ADR-0044. Faz 9'da kalan: Apple Notes (Shortcuts),
  ikinci çekme bağlayıcısı, toplu onayın yeniden ölçümü — her biri sırası
  gelince ayrı karar.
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
- **Yeni bir adaptör `MarkTainted` çağırmayı unutursa** özellik sessizce
  kaybolur; gözden geçirme maddesi. → ADR-0009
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

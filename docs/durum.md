# Durum

Bu dosya **her oturum sonunda üzerine yazılır**: işler şu an nerede, sırada ne
var. Biten işin anlatısı burada durmaz — o `ilerleme.md`'de ve ilgili
`adr/` kaydındadır. Bir madde "tamam" olduğunda buradan silinir.

Son güncelleme: 2026-12-05 · Sürüm: **v0.1.1 yayında**
CI: `main` yeşil (975027f, 2026-12-04). Çalışma dalı `instruction-layer`,
push edilmedi.

---

## Fazlar

| Faz | Durum |
| - | - |
| 1 Monorepo + SQLite deposu | tamam |
| 2 MCP sunucusu | tamam |
| 3 Flutter uygulaması | tamam — tarayıcıda, iOS simülatöründe ve Android emülatöründe çalışıyor; gerçek bir telefonda denenmedi |
| 4 Telegram + Jira + HTTP girişi | tamam — gerçek bot / gerçek Jira ile denenmedi |
| 5 Sync + arşivleme | tamam |

Plan dışı işler (`plan.md`'nin sonundaki bölümler): döküm, dağıtım, kümeler,
bağlayıcılar, panel, PostgreSQL göçü — açık kalan tek kutu kümelerin
senkronize olması.

## Ne var

Tek statik Go ikilisi, çalışma zamanı bağımlılığı yok.

```
shared/models      Note, açık uçlu source_type, metadata uzatma noktası,
                   elde yazılmış ULID, tainted işareti
shared/audio       nota ait kayıtların dosya deposu
shared/database    SQLite (tek yazıcılı iki havuz, FTS5) ve PostgreSQL arka uçları,
                   delta izleme, tombstone, öneriler, kümeler, arşivleme
core/mcp           stdio JSON-RPC; araçlar okur, önerir, gruplar
core/api           HTTP girişi, not/küme/token/bağlantı uçları, sync uçları,
                   Telegram ve Jira webhook'ları
core/connect       çekme bağlayıcıları (Jira), mühürlü kimlik bilgileri
core/organize      kümesiz notları bir modele gruplatır (OpenAI-uyumlu ya da Claude)
core/sync          Remote arayüzü, worker, PostgreSQL transportu
core/transcribe    ses dökümü, üç sonlu kuyruk
cmd/evomem         alt komutlar
apps/mobile        Flutter (Riverpod, go_router, sqflite, very_good_analysis, l10n);
                   aynı kod tarayıcıda da koşuyor (`apps/web` boş)
```

Go şema sürümü **6**, mobil şema **v6**. Go bağımlılıkları yalnızca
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
5. **`instruction-layer` dalını oku ve PR aç** — ajan talimat katmanının
   hizalanması (bu oturum).
6. Sonraki sürüm: `git tag -a vX.Y.Z -m "vX.Y.Z" && git push origin vX.Y.Z`,
   sonra taslağı oku ve yayınla (ADR-0017).

## Sırada — kod

Kararlaştırılmış, sırası verilmiş bir kod işi **yok**. Aday olanlar:

- **Kümelerin senkronize olması** — `plan.md`'deki son açık kutu. ADR-0012
  yalnızca not ve mezar taşı taşıyor; küme yalnızca sunucuda (ADR-0024).
  Karar ister.
- **Toplu onay — şimdilik yapılmamalı.** ADR-0021 bunu "sürtünme koruma mı
  tiyatro mu, kullanımla anlaşılacak" koşuluna bağladı. 2026-10-10'da ölçüldü:
  depoda 10 not, `tainted` olan 0. Gerçek Jira/Telegram notları birikince
  yeniden bakılır.
- **Telefon sunucunun tamamını çekiyor** (proje ya da tarih sınırı yok,
  ADR-0034).
- Bu oturumun skill taramasından çıkan ve dokunulmayan kod bulguları —
  `ilerleme.md`'nin son bölümünde, "Ayrı öneriler" altında.

**Hiç denenmedi:** gerçek bir Telegram botu, gerçek bir Jira instance'ı, uzak
bir PostgreSQL (`sslmode=require`), gerçek bir telefon. Neyin gerçekten
çalıştığının görüldüğü `ilerleme.md`'de "Doğrulama kaydı" bölümünde.

## Bilinen sınırlar (hata değil, karar)

- **Döküm dili sabit değil; whisper buluyor.** `.env`'de `WHISPER_LANGUAGE`
  ile yeniden sabitlenir. İstekteki `language` bu serviste etkisiz. → ADR-0039
- **Döküm kuyruğu üç sonla boşalıyor**: düştü (yeniden denenir), vazgeçildi
  (ses 24 saattir hiçbir yerde), içinde konuşma yok. `evomem transcribe
  -retry <id>` birini geri koyar. 24 saat seçilmiş bir sayı. → ADR-0039
- **Sunucu erişim logu dönmüyor.** → ADR-0035
- **Proje adları cihazda tutuluyor.** Proje bir tabloda satır değil; altına
  not dosyalanınca her yerde var olur.
- **Web'de ayarlar origin başına.** `localhost:8080`'de kaydedilen adres
  `127.0.0.1:8080`'de yok.
- **Tarayıcıda kayıt sayfa yenilenirse gider** (`recording_lost` işaretiyle,
  sessizce değil). → ADR-0029
- **Kümeler çevrimdışı görünmüyor**; her açılışta sunucuya soruluyor. → ADR-0024
- **Giriş yok, cihaz başına token var; token'ın süresi dolmuyor**, iptal
  ediliyor. Yalnızca HTTP'yi korur — veritabanı dosyası ya da DSN elinde olan
  her şeye sahip. → ADR-0030
- **Türkçe aramada `ı` → `i` SQLite'ta katlanmıyor**, PostgreSQL'de katlanıyor.
  Gövdeleme yok. → ADR-0003
- **Jira imzasında replay penceresi yok.** → ADR-0010
- **Yeni bir adaptör `MarkTainted` çağırmayı unutursa** özellik sessizce
  kaybolur; gözden geçirme maddesi. → ADR-0009
- **Arşivleme senkronize edilmemiş notu silmiyor.** → ADR-0012
- **Flutter testleri `databaseFactoryFfiNoIsolate` kullanmak zorunda.** Yeni
  bir test dosyası `test/sqflite_test_setup.dart`'ı kullanmalı.
- **`evomem mcp -quiet` yalnızca stderr'i susturur.**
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

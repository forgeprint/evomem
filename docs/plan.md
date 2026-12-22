# plan.md - Evomem Project Implementation Roadmap

This step-by-step roadmap governs the iterative development of the Evomem Monorepo. Execute each phase sequentially. Verify functionality with explicit tests before proceeding.

## Phase 1: Monorepo Foundation & Core Go SQLite Storage
- [x] Initialize the workspace structure:
  ```text
  evomem/
  ├── apps/
  │   ├── web/
  │   └── mobile/
  ├── core/
  │   ├── api/
  │   └── mcp/
  ├── shared/
  │   ├── models/
  │   └── database/
  ├── docs/
  └── README.md
  ```
- [x] Initialize the root Go module: `go mod init github.com/forgeprint/evomem`
- [x] Integrate a pure-Go SQLite package (e.g., `modernc.org/sqlite` or pure Go `sqlite3` port) with `CGO_ENABLED=0` capability.
- [x] Write database initialization logic creating the `notes` table and the `notes_fts` FTS5 virtual table for lightning-fast text searches:
  ```sql
  CREATE TABLE notes (
      id TEXT PRIMARY KEY,
      project_id TEXT NOT NULL,
      content TEXT NOT NULL,
      source_type TEXT NOT NULL,
      created_at DATETIME NOT NULL,
      updated_at DATETIME NOT NULL,
      metadata TEXT DEFAULT '{}'
  );
  CREATE VIRTUAL TABLE notes_fts USING fts5(id, content, content='notes');
  CREATE INDEX idx_notes_project ON notes(project_id);
  ```
- [x] Implement data models (`shared/models`) maps to Go structures using standard `json.RawMessage` or `map[string]any` for `Metadata`.
- [x] Implement core repository CRUD queries (Create, Read, Search via FTS5, Delete) inside `shared/database` and validate completely with automated unit tests (`go test`).

## Phase 2: Core Model Context Protocol (MCP) Server
- [x] Establish standard input/output (stdio) communication protocol scaffolding under `core/mcp`.
- [x] Wire up the official or compliant lightweight Go MCP server framework. *(No framework: written against the specification by hand, under the no-new-dependencies rule. See ADR-0007.)*
- [x] Implement the `search_notes` tool capability allowing LLMs to search global text fragments using the underlying SQLite FTS5 index.
- [x] Implement the `get_project_context` tool filtering and delivering historical note payloads bounded by a specific `project_id`.
- [x] Test the local server locally with the Claude Desktop configuration file or terminal mocking tools.
- [x] Implement `get_note`, `propose_note`, `list_projects` tools.
- [x] Wire MCP server into `evomem mcp` CLI command.

## Phase 3: Local-First Flutter Mobile App
- [x] Initialize clean Flutter environment inside `apps/mobile` utilizing Dart.
- [x] Configure local embedded storage using a solid local-first package matching the Go schema architecture (e.g., `sqflite` or `drift`).
- [x] Build minimalist user interfaces for swift text capturing.
- [x] Implement background-ready audio recording module saving raw files locally to native storage directories and appending references to the local DB.
      *(Bu kutu 2026-10-08'e kadar yanlış olarak işaretliydi; kayıt sonradan
      yazıldı ve Android emülatöründe gerçek sesle ölçüldü — ADR-0018,
      ADR-0031. "Background-ready" kısmı yapılmadı: kayıt uygulama öndeyken
      alınıyor.)*

## Phase 4: Integration Adaptors & Ingestion Trigger Engines
- [x] Implement Telegram Ingestion Handler (`core/api/adapters/telegram`): Parse text payloads or voice metadata via Telegram Bot API webhooks and ingest them as records using `source_type: "telegram"`.
- [x] Implement Jira Integration Adapter (`core/api/adapters/jira`): Set up API ingest hooks mapping project issues to standard note blocks with high extensibility fields (e.g., storing `jira_issue_key`, `status` inside `metadata`).
- [x] Create a fast HTTP server entrypoint in Go (`core/api`) to handle fast payloads incoming via Apple Shortcuts automation triggers.
- [x] Wire HTTP server into `evomem serve` CLI command.
- [x] Implement Telegram multi-project routing (chat_id → project mapping + hashtag fallback).

## Phase 5: Cloud Synchronization Pipeline (Lokal SQLite -> Cloud PostgreSQL)
- [x] Draft a background worker pipeline checking for internet connectivity status.
- [x] Implement delta synchronization logic securely mirroring local tracking entries from SQLite over a central secure PostgreSQL node.
- [x] Implement archiving rules filtering records older than 6 months to thin down the active local SQLite database footprint on demand.
- [x] Implement `evomem pull` (delta sync from remote) and `evomem restore` (full restore from remote) CLI commands.
- [x] Add `PullNotes` and `PullAll` methods to PostgreSQL transport for Remote interface.

## Plan dışı: dağıtım
- [x] Tag ile tetiklenen release workflow'u (`.github/workflows/release.yml`):
      `scripts/release.sh` temiz runner'da çalışır, `dist/*` attest edilir,
      release **taslak** olarak açılır — yayınlama insanın işi. → ADR-0017
- [x] İlk sürüm kesildi ve yayınlandı: **v0.1.1**. (`v0.1.0` tag'i workflow'dan
      önce atılmıştı, release'i hiç olmadı; oynatılmadı, yenisi kesildi.)
      `gpg` kurulu olmadığı için tag `-s` değil `-a` ile atıldı.
- [x] Ses dökümü (`core/transcribe` + `evomem transcribe`) → ADR-0016;
      OpenAI-uyumlu harici servis, yerel yedek yok, yapılandırılmazsa kapalı
- [x] Mobilde ses kaydı: `record` 7.1.1, mono/16 kHz m4a, izinler, kayıt düğmesi,
      ve kabul edilen notun dosyasının `/ingest/audio`'ya yüklenmesi
- [x] Android/iOS derleme dosyaları; minSdk **24** (23 değil — tabanı
      eklentiler koyuyor), iOS simülatöründe ve Android emülatöründe çalışıyor
      → ADR-0031
- [x] `POST /ingest/audio` + `shared/audio` deposu + yerel dosya `Fetcher`'ı → ADR-0018
- [x] Telefonun `/ingest`'ten dönen id'yi saklaması (`remote_id`, mobil şema v4);
      push artık idempotent → ADR-0018
- [x] Mobilde düzenlenen notun sunucuda güncellenmesi: `PUT /notes/{id}` +
      mobil şema v5 (`remote_updated_at`) → ADR-0019
- [x] Telefonda silinen notun aynadan da silinmesi: `DELETE /notes/{id}` +
      yerel mezar taşı kuyruğu (mobil şema v6) → ADR-0020
- [x] Sunucuda silinen notun telefondan da silinmesi → ADR-0033, ADR-0034
- [x] Not silindiğinde ses dosyasının da silinmesi (archive ve restore dahil) → ADR-0018
- [x] Dökümü onaylayıp `tainted`'ı temizleyen akış: `evomem endorse` → ADR-0021

## Plan dışı: yapay zekâ ile organize etme
- [x] Kümeler: `clusters` + `cluster_notes` tabloları (şema 4), beş MCP aracı,
      `evomem clusters` komutu → ADR-0023
- [x] Kümelerin tarayıcıda görünmesi: `GET /clusters` + `lib/src/clusters/` + iki ekran
- [x] Uygulamada proje seçimi (seçim hatırlanıyor; projeler depodan soruluyor)
- [x] Kümelerin senkronize olması → Faz 10, ADR-0049 (salt okunur kopya)

## Plan dışı: kaynak bağlayıcıları
- [x] Çekme bağlayıcısı modeli + mühürlü kimlik bilgileri (şema 5) → ADR-0025
- [x] Jira bağlayıcısı (`/rest/api/3/search/jql`, nextPageToken)
- [x] Panel: bağlantıları arayüzden kurma ve "sync" düğmesi (ADR-0026)
- [x] Sunucu tarafı model API anahtarı → ADR-0027 (aynı keyring, OpenAI-uyumlu)

## Plan dışı: sürekli çalıştırma ve PostgreSQL göçü
- [x] Docker: db + server + web + sync, loopback'te, sırlar `.env`'den
- [x] Sunucunun deposunun PostgreSQL olması kararı → ADR-0028
- [x] 1. Lehçe ayrımı ve yer tutucu yeniden yazımı (SQLite suite yeşil kaldı)
- [x] 2. PostgreSQL şeması ve migration'ları, suite iki arka uca karşı
- [x] 3. Arama: `tsvector` + GIN, ADR-0003'ün davranışıyla kıyaslanarak
- [x] 4. Kümeler, bağlantılar, öneriler, mezar taşları (3. aşamayla birlikte geçti)
- [x] 5. Sunucu PostgreSQL'de; `core/sync` ve `evomem_notes` ayna olarak kaldı
- [x] Tarayıcıda ses kaydının altyapısı → ADR-0029 (mikrofon hâlâ denenmedi)
- [x] Cihaz başına token, iptal edilebilir → ADR-0030 (giriş yok, karar)
- [x] Kümelerin uygulamadan düzenlenebilmesi → ADR-0024'ün değişikliği
- [x] Telefonun sunucudan okuması; pull yönünün kendi imleci → ADR-0032, ADR-0034
- [x] Her kaydın her yerde çalınması (AAC/m4a'ya çevirme) → ADR-0036
- [x] Sesten metin bu makinede; kuyruk boşalıyor, dil sabitlenmiyor → ADR-0037, ADR-0039
- [x] Çekilen kaydın cihazda saklanması → ADR-0038

---

# Faz 6–12 (2026-12-06'da sıralandı)

2026-12-06 taramasından çıktı; gerekçesi ve kanıtı `ilerleme.md`'de o tarihli
bölümde. Sıra "web önce, mobil sonra" yönünü izler. **"Önce karar" satırı olan
fazda o karar verilmeden ve ADR'si yazılmadan kod yazılmaz** (`CLAUDE.md` §4).
Dış protokol ayrıntıları yazılmadan önce resmi belgeden doğrulanır.

## Faz 6: Temizlik ve gerçeklik
Önce karar: yok.
- [x] `ci.sh` yerelde `graphify-out/` yüzünden düşmesin — `.gitleaks.toml`'da
      yol istisnası; `gitleaks.sh` dizin takibe girerse düşüyor (`.env` gibi)
- [x] `core/api/connections.go:84` hata metnine bakmasın —
      `database.ErrIncompleteConnection` + `errors.Is`
- [x] `apps/mobile/.gitignore:27` ile `l10n.yaml` çelişkisi — ignore satırı
      silindi, `app_localizations.dart` takipte
- [x] `cmd/evomem/serve.go` SIGTERM'de temiz kapanmıyordu (bakılması istenmişti,
      hata çıktı) — `signal.NotifyContext`, komutun başında
- [x] `core/mcp/server.go`'daki saklanan `context.Context` → ADR-0040
- [ ] ADR-0017 satır 58 bayat (`@v7` → SHA'ya sabitli); değişiklik notu **[SEN]**
- [x] `README.md` ve `docs/mcp.md`: beş küme aracı; README'de sync'in yönü ve
      `evomem mcp`'nin `EVOMEM_STORE_DSN` ile PostgreSQL açabildiği
- [x] **[SEN]** PR #25'i oku ve birleştir (birleşti; Faz 7–9 ise #31 ile
      2026-12-11'de `main`'e girdi)
- [ ] **[SEN]** Tünel + gerçek Telegram botu, gerçek Jira, uzak PostgreSQL
      (`sslmode=require`) denemesi; sonuç "Doğrulama kaydı"na

## Faz 7: MCP erişimi
Karar verildi (2026-12-06) → ADR-0041: cihaz token'ı statik Bearer başlığı
olarak, `evomem serve` içinde `/mcp`, iki sürüm oturumsuz, TLS tünelde.
claude.ai şartları resmi sayfalardan doğrulandı.
- [x] Araçlara `readOnlyHint` / `destructiveHint` / `idempotentHint` /
      `openWorldHint` ek açıklamaları
- [x] `evomem serve` içinde Streamable HTTP taşıması (stdio kalır); context
      istek başına (ADR-0040'ın değişikliği)
- [x] Öneri kuyruğu için HTTP uçları (listele, kabul, ret). Karar
      (2026-12-06) → ADR-0042, ADR-0013'ü değiştirir: kabul token'la da
      olur, `accepted_by` notun metadata'sında; önce sahiplenme, iki kabul
      tek not
- [x] Panelde öneri inceleme ekranı (Kaynaklar → Öneriler; gerekçe, öneren,
      tainted beyanı)
- [x] Derlenmiş ikiliyle `curl` üzerinden uçtan uca (iki sürüm, token,
      Origin, hata kodları, erişim logu)
- [ ] **[SEN]** Claude Code'dan (`claude mcp add --transport http`) ve
      tünel arkasından claude.ai'dan gerçek istemciyle deneme

## Faz 8: Geri çağırma kalitesi
Önce karar: gömme (embedding) nereden gelir ve nerede saklanır. ADR-0002
(yeni bağımlılık yok) ve ADR-0001 (cgo yok) ile etkileşir; iki arka uçta da
çalışmalı (ADR-0028).
Karar verildi (2026-12-06) → ADR-0043: OpenAI-uyumlu `/v1/embeddings`,
varsayılanı compose'da Ollama + `snowflake-arctic-embed2:568m`; vektörler
iki arka uçta da `note_embeddings` tablosunda, kosinüs Go'da; `serve` arka
planda sınırlı kuyrukla gömer; RRF ile hibrit; tekrarlar listelenir, insan
siler.
- [x] Anlamsal arama + FTS ile hibrit sıralama, `search_notes` üzerinden
      (`GET /notes?q=`, `evomem search` de). Sapma: kuyruk yerine uyandırma
      sinyali + süpürme; tazelik içerik özeti yerine `updated_at` ile
      (ADR-0043 §3–4 düzeltildi)
- [x] SQLite'ta `ı` → `i` katlaması (ADR-0003 değişikliği, şema 7)
- [x] Tekrar eden notların ayıklanması: `evomem duplicates` listeler, silmez
- [x] Ölçüm: aynı sorgu kümesinde FTS ile hibritin karşılaştırması —
      2026-12-06, gerçek modelle: recall@5 0.087 → 0.696 (taban 0.25).
      Sapma: kümeye konusu hiçbir notta olmayan 4 kontrol sorgusu eklendi;
      taban (`EVOMEM_EMBEDDING_MIN_SIMILARITY`) bu ölçümden çıkan bir ayar
      oldu (ADR-0043 §5, §7)

## Faz 9: Kaynaklar
Önce karar: hangi kaynak önce. Apple Notes'un genel bir bulut API'si yok
(ADR-0025), yol Shortcuts → `/ingest`.
**Karar verildi (2026-12-12, kullanıcı):** Apple Notes için Shortcuts tarifi
yazılır (deneme [SEN]); ikinci çekme bağlayıcısı **GitHub** (issue/PR).
- [x] Apple Notes: Shortcuts tarifi — 2026-12-12, `docs/api.md` "From Apple
      Notes" (ADR-0047 §3). Sapma: yeni `source_type` yok, `shortcut` kalıyor.
      Apple'ın sayfaları başlık (Headers) alanını ve Notes'un paylaşımı
      vermesini belgelemiyor → tarifte "unchecked"; cihazda deneme **[SEN]**
- [x] Markdown içe aktarma ve dışa aktarma komutu — `evomem import` /
      `evomem export` (ADR-0044); ilk kaynak olarak bu seçildi. Sapma:
      onaylanan planda "yalnızca daha yeniyse" vardı. Uygulamada dosyanın
      sürümü `max(evomem_updated_at, mtime)` oldu ve yazılan not şimdiki
      zamanla tarihleniyor (senkron için). Silinen notun dosyası atlanıyor
      (kullanıcı kararı); `-tainted` her dosyayı yabancı sayıyor (kullanıcı
      kararı)
- [x] İkinci çekme bağlayıcısı — 2026-12-12, **GitHub** (issue + PR,
      `-query owner/repo`), CLI, sunucu ve panel (ADR-0047). Yolda bulunan
      hata da düzeldi: her çekiş her öğeyi yeniden kopyalıyordu; artık
      `source_ref` ile aynı not güncelleniyor. Gerçek token'la deneme **[SEN]**
- [ ] Toplu onayı yeniden ölç (ADR-0021); gerçek `tainted` notlar birikince

## Faz 10: Küme sync
Önce karar: ADR-0012 ve ADR-0024'ün değişikliği (küme sunucu → istemci),
ADR-0034'ün sınırı.
**Karar verildi (2026-12-12, kullanıcı):** telefonda **salt okunur önbellek**.
Düzenleme yalnız çevrimiçi kalır, çakışma kuralı gerekmez; çekme sınırı yok
(depo 11 not).
- [x] Kümelerin telefona inmesi ve çevrimdışı görünmesi — 2026-12-12
      (ADR-0049): son yanıtların salt okunur kopyası, `cluster_cache`
      (şema 7); yalnız sunucu hiç yanıt vermezse, tarihli uyarıyla, düzenleme
      kapalı. Gerçek telefonda uçak modunda denenmedi **[SEN]**
- [-] ~~Telefonda düzenlenen kümenin çakışma kuralı~~ — gerekmiyor:
      düzenleme yalnız çevrimiçi (ADR-0049)
- [-] ~~Telefonun proje ya da tarih sınırıyla çekmesi~~ — gerekmiyor: kopya
      yalnız açılmış olanı tutar, depo 11 not (ADR-0049)

## Faz 11: Mobil ürünleşme
Önce karar: mağaza dağıtımı isteniyor mu (TestFlight / Play).
**Karar verildi (2026-12-12, kullanıcı):** **mağaza yok**, kişisel kurulum
(Xcode / adb). Release imzası kullanıcının yerel anahtarı.
- [x] Türkçe l10n — 2026-12-12 (ADR-0050): 193 anahtar, `app_tr.arb`;
      ekranlardaki ~150 sabit dize l10n'a taşındı. Türkçeyi başka biri ekranda
      okumadı
- [x] Kalan dokuz ekranda `meetsGuideline` testleri — 2026-12-12,
      `test/ui/accessibility_test.dart`. İki gerçek hata buldu: etiketsiz geri
      düğmesi (Ayarlar, Eşitleme), 3.33:1 kırmızı metin
- [ ] **[SEN]** Gerçek telefonda deneme
- [x] Android release imzası — 2026-12-12 (ADR-0050): `android/key.properties`
      varsa o anahtar, yoksa debug. Yerelde iki yolla APK derlenip imzacı
      doğrulandı. `docs/phone.md`
- [ ] Arka planda kayıt (`UIBackgroundModes`, `FOREGROUND_SERVICE`) — Faz 3'ün
      yapılmayan yarısı. 2026-12-12: yapılmadı; cihazsız doğrulanamaz
- [ ] Paylaşım menüsünden not alma — 2026-12-12: yapılmadı; yerel kod ve
      cihaz ister, yeni bağımlılık (ADR-0002) kararı gerekir

## Faz 12: İşletme ve dağıtım
Önce karar: CI'a `-race` / staticcheck eklemek (ADR-0001, ADR-0002); imajın
nerede yayınlanacağı.
**Karar verildi (2026-12-12, kullanıcı):** CI'a **yalnız `-race`**
(staticcheck yok); imaj **GHCR**'da. Homebrew/betik sorulmadı: varsayılan
depodaki bir kurulum betiği (tap ayrı bir herkese açık depo ister).
- [x] PostgreSQL yedeği ve geri yükleme tarifi — 2026-12-12, `docs/docker.md`
      (ADR-0048 §4). Geçici konteynerde iki kez denendi; kayıtların kopyası
      denenmedi
- [x] Erişim logunun dönmesi — 2026-12-12 (ADR-0048 §3): compose'da
      json-file 10m×3; launchd için `EVOMEM_ACCESS_LOG=<yol>` süreç içinde
      10 MB'da `.1`'e döner (newsyslog açık dosyayı döndüremez); journald kendi
- [x] PostgreSQL testlerinin CI'da koşması — 2026-12-12, ayrı `postgres` işi;
      ayrıca ayrı `race` işi (ADR-0048 §1–2). `ci.sh` çevrimdışı kaldı
- [x] Yayınlanmış Docker imajı; kurulum yolu — 2026-12-12: `image.yml`
      (GHCR, amd64+arm64, etikette; **hiç koşmadı**, ilk etiket sınar),
      `scripts/install.sh` (SHA256SUMS kontrolü; v0.1.1 ile gerçek denendi).
      Paket ilk yayında private başladı; 2026-12-14'te public yapıldı
- [x] v0.2.0 — 2026-12-14 yayınlandı (Latest); önkoşul kalmadı, Faz 6–13 `main`'de
      (d5014f8). İlk `v*` etiketi `image.yml`'ı ilk kez koşturur.
      2026-12-13: sürüm notları `docs/releases/v0.2.0.md`; `release.sh
      v0.2.0` yerelde geçti; v0.1.1 deposu yükseltmede açıldı. Etiket
      atıldı (5b16104); `release` ve `image` ilk koşuda geçti.
      2026-12-14: taslak yayınlandı; indirilen ikilinin checksum'ı ve
      attestation'ı doğrulandı. Paket public yapıldı; imajın
      attestation'ı doğrulandı

## Faz 13: Uzun notlar ve model olmadan geri çağırma
2026-12-11'de eklendi. Kaynak: `mksglu/context-mode`'un (ELv2) arama ve
çıktı-kısaltma fikirleri incelendi; buraya yalnızca fikir düzeyinde girer,
kod, eşik ve metin oradan alınmaz. Gerekçe ve kaynaklar `ilerleme.md`'de aynı
tarihli bölümde.

Beklenti: madde 2–4 ADR-0003'ün sınırını kaldırmaz (gövdeleme yok;
`kilitlenmek` `kilitlendi`yi yine bulmaz, onu model kapatıyor). Kazanç modelin
olmadığı kurulumda ve kelime parçası / tanımlayıcı / yol aramalarında
beklenir; ne kadar olduğu ölçülmeden bilinmiyor. Kazandırmayan madde koda
girmez.

Karar verildi (2026-12-11) → ADR-0045 (ADR-0043 §5'i değiştirir):
ikinci tur ("herhangi bir kelime") var, yanıt yedek olduğunu söyler,
yok-konu sorguları 0 sonuç vermek zorunda; yazım düzeltmesi bu fazdan çıktı
(PostgreSQL'de `fts5vocab` karşılığı yok). `get_note` en çok 20.000
karakter, devamı `offset` / `length` (rune) ile. Trigram iki tarafta da
katlamasız (SQLite `remove_diacritics` yok, PostgreSQL `pg_trgm` ham metin
üzerinde); IMMUTABLE sarmalayıcı reddedildi. Telefon kapsam dışı.

- [x] **0. Ölçüm kümesini genişlet, bugünkü sayıları al** (kod değişmeden).
      2026-12-11: 3 not, 24 sorgu, her tür kendi satırında; tablo ADR-0045
      §6'da. Sapma: "bir–iki harf uzak" yok-konu türü eklenmedi (yazım
      düzeltmesi çıktı). Bulgu: hibrit, kelime paylaşan 7 yok-konu
      sorgusundan 6'sına toplam 8 not döndürüyor — kod değişmeden önce.
      Kullanıcı kararı: ölçüt "hiçbir madde not eklemez" oldu; sızıntı
      ayrı iş (aşağıda, "Plan dışı: anlam tabanı").
      Özgün metin:
      `core/recall/testdata/recall.json`'a: yazım hatası, kelime parçası,
      tanımlayıcı / yol (`EVOMEM_TELEGRAM_SECRET` ← "telegram secret"), bir
      kelimesi notta olmayan çok kelimeli sorgu. Yok-konu sorgularına iki tür:
      var olan kelimeye bir–iki harf uzak olanlar (3'ü sınar) ve bir notla tek
      sıradan kelimeyi paylaşıp konusu hiçbir notta olmayanlar (2'yi sınar;
      bunlar olmadan "0 sonuç" ölçütü 2 için boş yere geçer). Sonraki her
      madde bu tabloya önce/sonra satırı ekler.
- [ ] **1a. [SEN] Kapı:** gerçek istemcide (Claude Code; mümkünse claude.ai)
      100.000 karakterlik notu `get_note` ile iste. Claude Code MCP
      sonucunda 25.000 token sınırı uyguluyor, 50.000 karakteri geçeni
      dosyaya yazıyor (code.claude.com/docs/en/mcp, 2026-12-11); gerçekte ne
      olduğu denenmedi. Sonuç yalnızca 1b'nin önceliğini belirler.
- [x] **1b. `get_note` parça parça** (ADR-0045 §2). 2026-12-11: dört test, beş mutasyon. 20.000 karakterin altı
      bugünkü gibi; üstü ilk parçayı, toplam uzunluğu ve sıradaki `offset`'i
      döndürür; `get_note` `offset` ve `length` alır (rune). `search_notes` /
      `get_project_context` (2.000 karakter) değişmez. `docs/mcp.md`.
- [x] **2. İkinci tur.** 2026-12-11. Sapma: "herhangi bir kelime" ölçüldü,
      kelime paylaşan yok-konu sorgularına 6 not ekledi → çıkmadı. Yerine
      "biri hariç hepsi", 3–8 farklı kelime; fazla-kelime satırı 0 → 1.0,
      yok-konu 0 → 0, hibrit 8 → 8 (ADR-0045 §1, §7). Özgün metin: Bütün kelimeleri isteyen
      arama (`search.go:155`) boş dönerse aynı terimlerle OR; sıra yine bm25 /
      `ts_rank_cd`. İki arka uçta test.
- [ ] ~~3. Yazım düzeltmesi~~ — bu fazdan çıktı (ADR-0045 §1): PostgreSQL'de
      `fts5vocab` karşılığı yok, ve boş cevabı dolduran en olası yol bu.
- [x] **4. Trigram tablosu.** 2026-12-11. Sapmalar (ADR-0045 §3): İ→i
      katlaması SQLite tetikleyicilerinde (PostgreSQL ILIKE öyle yapıyor;
      ı/I iki tarafta da ayrı); üçüncü RRF listesi değil, kelime listesinin
      arkasına eklenen tek sözcüksel liste; PostgreSQL'de parça başına
      `ILIKE`, GIN dizini kullanıyor (EXPLAIN). Ölçüm: modelsiz kelime
      parçası 0 → 1.0, tanımlayıcı/yol → 1.0, ADR-0043 kümesi 0.087 → 0.152;
      hibrit 0.696 → 0.739; yok-konu 0 / 8 değişmedi. SQLite dosyası ~2 kat.
      Özgün metin: SQLite'ta ikinci FTS5 tablosu
      (`tokenize='trigram'`, `remove_diacritics` yok; ADR-0045 §3), 3
      karakterden kısa terim hiçbir şey bulmaz. Tetikleyiciler, `delete-all`
      ile doldurma, şema 8 (ekleme, yıkıcı değil). PostgreSQL: `pg_trgm` +
      `gin_trgm_ops` ham `content` üzerinde; eklenti kurulamazsa depo açılır,
      arama bunu söyler. `core/recall`'daki RRF'ye üçüncü liste; model yokken
      de çalışır. Testle öğrenilecek: gömülü SQLite 3.53.4'te trigram var mı,
      depo ne kadar büyüyor, iki arka uç aynı notları veriyor mu.
- [x] **5. Uzun notlar — yalnızca sayım.** 2026-12-11: sunucu deposunda 11
      not, en uzunu 71 karakter; 8.000'i geçen yok → madde kapandı.
      Depo büyüyünce yeniden sayılır. Gerçek depoda 8.000 karakteri
      (`core/embed/index.go:17`) geçen kaç not var? Küçükse kapanır; büyükse
      parça parça gömme kendi kararı ve ADR'siyle ayrı faz olur.
- [x] ADR-0045: kararlar ve bedelleri (2026-12-11)
- [x] ADR-0045'e ölçüm tablosu (§7, her madde için önce/sonra);
      `docs/mcp.md`, `docs/api.md` (2026-12-11)

Kabul: her madde için önce/sonra satırı var; hiçbir madde yok-konu
sorgularına not eklemiyor — tam metin satırı 0'da kalıyor, hibrit tabandaki
8 notu aşmıyor (ADR-0045 §1; kullanıcı kararı 2026-12-11); yedek sonuç
yanıtta söyleniyor; iki arka
uç aynı sorguya aynı notları veriyor (`scripts/test-postgres.sh`);
`scripts/ci.sh` çevrimdışı geçiyor; yeni bağımlılık yok (ADR-0002).

## Plan dışı: anlam tabanı
2026-12-11'de Faz 13'ün ölçümünden çıktı (ADR-0045 §6). Önce karar: bir
düzeltme denenecek mi; denenirse taban mı, başka bir yol mu (ADR-0043).
- [x] 2026-12-11, ADR-0046: **etiketlendi, giderilmedi.** Hiçbir eşik
      ayırmıyor (0.28/0.30, z-skoru, medyandan uzaklık ölçüldü; konusuz
      sorgular doğru isabetlerin aralığında). Taban 0.25'te kaldı; yalnız
      anlamla bulunan isabet `meaning_only` + `similarity` taşıyor,
      `search_notes` "matching" demiyor. 11 sızıntının 11'i işaretli, recall
      değişmedi. Özgün madde:
- [ ] ~~Hibrit, bir notla kelime ya da alt dize paylaşan yok-konu sorgularına
      not döndürüyor: 7 sorgunun 6'sına 8 not, benzerlik 0.255–0.406
      ("kahve falı" → kahve makinesi notu). Taban 0.25'te; 0.30'a çıkmak
      recall'u 0.696'dan 0.500'e düşürüyor (ADR-0043 §7). Ölçüm kümesi hazır:
      `absent-shared-word` ve `absent-substring` satırları.~~~~

---

# Faz 14–25 (2026-12-14'te sıralandı)

2026-12-13 araştırmasından çıktı; gerekçesi, kaynakları ve takvime konmayan
fikirler `ilerleme.md`'de 2026-12-14 tarihli bölümde. **Hiçbir "Önce karar"
satırı cevaplanmadı**: o karar verilmeden ve ADR'si yazılmadan kod yazılmaz
(`CLAUDE.md` §4). Buradaki dış protokol adları (alan, başlık, sürüm tarihi)
araştırma notlarından gelir; kod yazılmadan önce resmi belgeden yeniden
okunur, sayfa ve tarih koda yazılır.

Sıra kuralı: (a) ölçülmüş bir boşluğu kapatır, (b) kayıtlı karar değiştirmez,
(c) telefon yerine tarayıcıda ya da `go test` ile kanıtlanır, (d) gerçek
hizmetle denenmemişler listesini uzatmaz. Depo 11 not tutuyor (2026-12-11
sayımı); değeri bu boyutta ölçülemeyen iş özellik olarak değil ölçüm olarak
başlar. Faz 15 ile 16 bu kurala göre eşit: paralel yürüyebilir, karar
gecikirse 16 öne alınır.

Karar beklemeden başlayabilenler: Faz 14 (stdio iptali hariç), Faz 15'in ilk
üç kutusu, Faz 16.

## Faz 14: MCP uyum denetimi ve keşif yüzeyi
Sunucu iki dönemi konuşuyor (ADR-0041) ama `server/discover` de `initialize`
da `instructions` döndürmüyor; Claude Code araçları ertelediği için hafızaya
başvurulup başvurulmayacağı araç adlarına kalıyor. `ttlMs` / `cacheScope`
yalnız `tools/list`'te, `ping` iki dönemde de yanıtlanıyor, stdio'da
`notifications/cancelled` yok sayılıyor.
Önce karar: yalnız stdio iptali için — ADR-0040'ın değişikliği (istekler
sırayla yanıtlanıyor; iptali görmek taşımanın eşzamanlılık modelini
değiştirir). Karar çıkmazsa o kutu açık kalır, faz onsuz kapanır.
`instructions` metnini kullanıcı okur ve onaylar.
- [x] Denetim tablosu: 2026-07-28 değişiklik kaydındaki her MUST satırı için
      "var / yok / uygulanmaz" ve testin adı; `docs/mcp.md`'ye
- [x] `server/discover` sonucunda `ttlMs` / `cacheScope` (şema sayfasından
      okunduktan sonra)
- [x] Modern dönemde `ping`: kaldırılmış bir yöntemse yanıt ne olmalı,
      sayfadan okunup karara bağlanır
- [x] `instructions`: iki dönemde de; uzunluğu testle sınırlı, ilk cümlede
      "ne zaman başvurulur"
- [x] Araç açıklamalarının ilk kelimeleri araç aramasına göre gözden
      geçirilir; `propose_note` metni yalnız `evomem review` diyor, paneli de
      söylemeli (ADR-0042)
- [ ] (Karar çıkarsa) stdio'da `notifications/cancelled`: istek başına
      context, iptal edilen sorgu yanıt yazmaz
- [x] Eski istemci 2025-11-25'ten eski bir sürüm önerirse verilen yanıtın
      sürüm sayfasıyla uyumu

Sapma (2026-12-22, ADR-0051): tablodaki iki "yok" satırının (stdio iptali,
hız sınırı) testi yok, çünkü davranış yok. Eksik `MCP-Protocol-Version`
başlığının hata kodu belgeyle uyuşmuyor (-32022, belgede -32020); ADR-0041
§3'ün kaydı olduğu için değiştirilmedi, karar bekliyor.

Kabul: denetim tablosundaki her satırın bir testi var; `instructions` iki
dönemde de dönüyor; karar çıktıysa iptal edilen yavaş sorgunun yanıt
yazmadığı testle gösteriliyor; `scripts/ci.sh` çevrimdışı geçiyor; yeni
bağımlılık yok.
Bedel: `instructions`'ın başvuruyu gerçekten artırıp artırmadığı ancak
gerçek istemcide görülür (Faz 7'nin açık **[SEN]** kutusu).

## Faz 15: Köken — giriş yolu regresyonu, türetilmiş içerikte miras
Kayıtlı sınır: yeni bir adaptör `MarkTainted` çağırmayı unutursa özellik
sessizce kaybolur (ADR-0009). Kodda ikinci boşluk: `core/organize/prompt.go`
notları kümeleme modeline `<id>: <metin>` olarak, köken işareti olmadan
gönderiyor; modelin ya da ajanın yazdığı küme özeti köken taşımıyor.
Önce karar: ilk üç kutu için yok. Son üçü için ADR-0009'un genişlemesi
(ADR-0023, ADR-0027'ye dokunur): (1) `tainted` üyesi olan kümenin özeti
işaret taşır mı, okuma anında mı hesaplanır; (2) `tainted` notlar kümeleme
modeline gider mi, nasıl işaretlenir; (3) onaylanmış notun kökeni arama
satırında görünsün mü (ADR-0021'in görünümü).
- [ ] Tablo testi: her giriş yolu (`/ingest`, `evomem add`, Telegram, Jira
      webhook, çekme bağlayıcıları, `import` ve `import -tainted`, öneri
      kabulü, döküm, `PUT /notes/{id}`) için beklenen `tainted` / köken
- [ ] Her `SourceType` sabiti için bir satır zorunlu: satırsız yeni kaynak
      testi düşürür
- [ ] İşaretin hayatta kaldığı yollar: arama, `get_note`,
      `get_project_context`, küme okuma, dışa aktar → içe aktar, sync
      itme/çekme, `endorse`
- [ ] (Karar 2) Kümeleme istemi: işaretli satır ve "veri, talimat değil"
      cümlesi; mevcut kümeleme testleriyle önce/sonra
- [ ] (Karar 1) Küme görünümünde miras; `evomem organize`'ın ve küme
      araçlarının yazdığı özet için
- [ ] Zehirleme düzeneği: her kanal için elde yazılmış birkaç not (ajan
      önerisi, bağlayıcı metni, içe aktarılan Markdown)

Kabul: bir adaptörden `MarkTainted` satırı silinince test düşüyor
(mutasyon, Faz 13'teki gibi); en az bir `tainted` üyesi olan küme iki arka
uçta da işaretli dönüyor; kendi notlarında uyarı çıkmıyor
(`TestOwnContentIsNotLabelled` duruyor); yeni bağımlılık yok.
Bedel: bir savunmanın **etkisini** ölçmez; insan onayının saldırı başarısını
ne kadar düşürdüğünü ölçen yayın bulunmadı.

## Faz 16: Geri çağırma ölçümü — gerçek depo kümesi, sızıntı oranı, deneyler
Üç ölçülmüş boşluk açık: anlam tabanı yok-konu sorgularına not döndürüyor ve
hiçbir eşik ayırmıyor (ADR-0046); çeviriyle yazılmış tekrar 0.769'da kalıyor
(ADR-0043, tek çift); gövdeleme yok (ADR-0003).
Önce karar: yok; bu faz ölçer. Faz 13'ün kuralı geçerli: kazandırmayan
madde koda girmez. Kazanan deney kendi kararıyla (ADR-0046 değişikliği)
ayrı iş olur.
- [ ] Gerçek depodan altın küme: not başına 2–3 sorgu (aynı kelime, ortak
      kelimesiz, çapraz dil) ve iki katmanlı yok-konu; taslağı model yazar,
      **[SEN]** tek oturumda doğrular
- [ ] Rapor satırları: katman başına sızıntı oranı, yok-konu sorgusunda
      ortalama sonuç sayısı, boş kalan yanıtlanabilir sorgu oranı, kesim
      noktası kayarken recall ile sızıntı eğrisi
- [ ] Çekim çiftleri (mastar ↔ geçmiş/edilgen) ve çeviri tekrarı çiftleri;
      tek çift yerine küçük bir küme
- [ ] **İki kelimelik test:** `kilitlenmek` / `kilitlendi` (a) test
      konteynerindeki PostgreSQL'de `to_tsvector('turkish', …)` ile, (b) depo
      dışında geçici bir dizinde Snowball'ın Go portuyla; çıktılar kayda
      geçer. ADR-0003'ün "PostgreSQL has no built-in Turkish dictionary"
      cümlesiyle PostgreSQL belgesinin çelişkisini de bu kapatır
- [ ] Deney A: mevcut puan listesinde doğrusal çekimserlik skorlayıcısı,
      çapraz doğrulamayla (saf Go)
- [ ] Deney B: aday notlar için sohbet modeline evet/hayır ilgililik
      sorusu; gecikme ölçülür
- [ ] Deney C: farklı dildeki çiftler için ayrı, daha düşük tekrar eşiği
- [ ] Uzun not yeniden sayımı (Faz 13 madde 5)

Kabul: her deney için önce/sonra satırı, model adı, k ve derlem boyutu
yazılı; iki kelimelik testin çıktısı ADR-0003'e not olarak önerilecek
biçimde kayıtlı; betikler `ci.sh` dışında; yeni bağımlılık yok.
Bedel: ~50 sorguda birkaç puanlık fark gürültüdür; Deney B her aramaya N
model çağrısı ekler.

## Faz 17: Türkçe normalleştirme, Go'da, yazarken ve sorarken
Faz 16'nın iki kelimelik testine bağlı. Snowball'ın Türkçe algoritması
kendi sayfasına göre yalnız ad ve ad-eylem eklerini atıyor; mastar ve zaman
ekleri listede yok, yani "bariz" çözüm büyük olasılıkla yetmiyor
(çalıştırılmadı). İki arka ucun aynı davranması için metin Go'da bir kez
normalleştirilir, ayrı sütunda saklanır, iki tarafta gövdelemeden dizinlenir.
Önce karar: ADR-0003'ün değişikliği. (1) Normal biçim: sabit uzunlukta önek
kesme (sıfır bağımlılık) mi, Snowball'ın Go portu mu (ADR-0002; aday
kütüphanenin sürümü ve cgo durumu doğrulanmadı); (2) şema 9, ekleme, yıkıcı
değil; (3) telefonun kendi araması kapsam dışı kalır mı.
- [ ] Normalleştirici tek Go işlevi; ADR-0045'in `ı` / `İ` katlamasını
      yeniden kullanır
- [ ] Saklı sütun + iki arka uçta dizin; tetikleyiciler, eski deponun
      yeniden dizinlenmesi
- [ ] Sorgu tarafında aynı işlev; RRF'ye ayrı liste değil, kelime listesinin
      parçası (ADR-0045 §3'teki gibi)
- [ ] Faz 16'nın çekim satırı için önce/sonra

Kabul: çekim çiftleri satırı yükseliyor; yok-konu satırları artmıyor (tam
metin 0'da kalıyor); iki arka uç aynı sorguya aynı notları veriyor
(`scripts/test-postgres.sh`).
Bedel: önek kesme aynı önekle başlayan farklı kelimeleri eşleştirir;
sızıntıyı artırırsa madde koda girmez. Model varsa anlamla arama boşluğun
çoğunu zaten kapatıyor; kazanç modelsiz kurulumda beklenir.

## Faz 18: Düzeltme geçmişi, `as_of`, insan onaylı "yerini alır"
ADR-0012 sınırı yazıyor: iki makine aynı notta anlaşamazsa sonraki
`updated_at` kazanır, diğer sürüm gider. Geçmişi saklamak bu kaybı geri
alınabilir yapar. Yerini alma bir bağlantıdır: model önerir, insan kabul
eder; otomatik LLM geçersiz kılması takvimde yok.
Önce karar: (1) geçmiş aynaya ve telefona gider mi (ADR-0012, ADR-0032);
(2) silinen notun geçmişi de silinir mi (ADR-0020, ADR-0033);
(3) `PUT /notes/{id}` her düzenlemede sürüm bırakır mı (ADR-0019);
(4) "yerini alır" yeni bir öneri türü, ADR-0013/0042'yi değiştirir;
(5) yerini alınmış not aramada gizlenir mi, işaretlenir mi.
- [ ] `note_revisions` tablosu (ekleme), içerik değişiminde yazılır; iki
      arka uç
- [ ] `get_note`'ta `as_of`; panelde sürüm listesi. Aramada `as_of` bu fazın
      dışında
- [ ] Başka cihazdan gelen üzerine yazma, kaybedenin sürümünü bırakır
- [ ] `supersedes` bağlantısı notun `metadata`'sında; yalnız öneri kabulüyle
      oluşur; aday kaynağı `evomem duplicates`'in yakın çiftleri
- [ ] Arama sonucunda "şunun yerini aldı / şununla değişti" satırı

Kabul: bir düzenleme tam bir sürüm bırakıyor; `as_of` eski metni döndürüyor;
sync'te kaybeden sürüm okunabiliyor; bağlantı kabul olmadan oluşmuyor
(testle); karar (2)'ye göre silme geçmişi de götürüyor.
Bedel: bağlantının değeri 11 notta ölçülemez; fazın ilk yarısı (geçmiş)
ikinci yarısından (bağlantı) ayrı teslim edilebilir. Geçmiş, silme
beklentisini karmaşıklaştırır.

## Faz 19: Notlar MCP kaynağı olarak
Notu adreslenebilir kılmanın protokole yerli yolu. Ölçülmüş bir boşluğu
kapatmıyor, bu yüzden Faz 18'den sonra.
Önce karar: yeni ADR — `core/mcp/server.go`'daki `capabilities()` "Tools and
nothing else" diyor, ADR-0041 yalnız araçları anlatıyor. URI şeması; liste
yanıtı kaç notla sınırlanır; abonelik yok.
- [ ] Not şablonu, kaynak okuma ve sınırlı kaynak listesi; iki dönemde
      (yöntem adları sayfadan okunur)
- [ ] Kaynak okumasında ADR-0009 uyarısı: kaynak okuması araç metnini atlar
      (Faz 15 tablosuna satır)
- [ ] `search_notes` sonuçlarında gövde yanında kaynak bağlantısı
- [ ] Uzun notta parça okuma `get_note`'un `offset` / `length` kuralını izler

Kabul: yöntemlerin iki dönemde testi var; `tainted` notun kaynak olarak
okunması uyarıyı taşıyor; `tools/list` değişmiyor; yeni bağımlılık yok.
Bedel: gerçek istemci denemesi **[SEN]** yığınına eklenir; hiçbir istemci
kullanmazsa yazılmış ama çağrılmayan yüzey olur.

## Faz 20: Hafıza taşınabilirliği
Asistanların hafıza taşıma yolu şemasız metin; Evomem'in kaydı (köken, onay)
ondan zengin. Konum: kendi şemanın belgelenmiş dökümü ve asistan
hafızalarının işaretli not olarak girişi.
Önce karar: yeni `source_type` adları; içe aktarılan asistan hafızası
`tainted` not mu olur, öneri kuyruğuna mı girer (kuyruk 200 ile sınırlı);
blok tek not mu, satır başına not mu; tek dosya döküm ADR-0044'ün yanında
ayrı bir karar.
- [ ] `evomem import` için asistan hafıza metni kipi: `tainted`, köken
      asistanın adı
- [ ] Konuşma dökümü içe aktarıcısı: şema **[SEN]**'in kendi döküm
      dosyasından okunur ve kodda "unverified" işaretlenir; bilinmeyen alan
      sessizce sıfır değer olmaz, sayılır ve raporlanır
- [ ] Tek dosya kayıpsız döküm: notlar, `metadata`, kümeler, öneriler,
      (varsa) sürümler; şema sürümü ve alan belgesi `docs/`'ta
- [ ] Dökümün boş depoya geri yüklenmesi, iki arka uçta
- [ ] İçe aktarımdan sonra uzun not yeniden sayımı

Kabul: döküm → boş depoya yükleme → döküm aynı; içe aktarılan her asistan
kaydı `tainted` ve kökeniyle dönüyor (Faz 15 tablosunda satır); iki kez içe
aktarma not çoğaltmıyor.
Bedel: konuşma dökümü şeması belgesiz, kırılması beklenir; bu yüzden
zamanlanmış bağlayıcı değil dosya içe aktarıcısı.

## Faz 21: Web'den yakalama
"Web önce" yönüne uyan, Flutter eklentisi istemeyen yollar. Web manifest'inde
paylaşım hedefi bugün yok. Araştırma notuna göre paylaşım hedefi yalnız
Chromium'da ve kurulu PWA'da çalışıyor (MDN'den yeniden okunur). Yalnız
telefona ait yakalama (paylaşım uzantısı, arka planda kayıt) Faz 11'in açık
kutuları olarak kalır.
Önce karar: paylaşım GET ile gelirse metin URL'ye yazılır (geçmiş, erişim
kaydı) — kabul mü, yoksa POST mu; başka uygulamadan paylaşılan metin
`tainted` mı (ADR-0009); URL'den makale çıkarımı ayrı karar: sunucunun
rastgele adres çekmesi ADR-0010'un duruşunu değiştirir, çıkarım kütüphanesi
ADR-0002 kararıdır, çekilen metin `tainted` olmalıdır.
- [ ] Manifest'e paylaşım hedefi ve onu yazma ekranına taşıyan rota; widget
      testi
- [ ] `evomem add` için uzak kip: yerel depo yerine `/ingest`'e, cihaz
      token'ıyla
- [ ] Yer imi betiği: adres + seçili metinle paylaşım rotasını açar
      (sayfadan doğrudan `/ingest`'e POST atamaz: CORS yalnız
      `EVOMEM_CORS_ORIGIN`'deki kaynaklara izin veriyor)
- [ ] (Karar çıkarsa) URL çıkarımı
- [ ] **[SEN]** Android Chromium'da kurulu PWA ile, HTTPS tünel arkasından
      gerçek paylaşım

Kabul: rota tarayıcıda parametrelerle açılınca yazma ekranı dolu geliyor;
uzak `add` derlenmiş ikiliyle uçtan uca çalışıyor; paylaşımla gelen not
karara göre işaretli ya da işaretsiz ve Faz 15 tablosunda satırı var.
Bedel: gerçek paylaşım kanıtı tünel ve telefon ister; **[SEN]** yığınına bir
madde ekler.

## Faz 22: Öneriyi istemcide onaylama (elicitation)
Öner-kabul akışının darboğazı kuyruğa ulaşmak. Güncel sürüm araç çağrısı
sırasında kullanıcıya form sormayı tanımlıyor (alan adları ve sınırlar
sayfadan okunur).
Önce karar: ADR-0042 "No MCP tool decides" diyor; formdaki kabul tek araç
çağrısının hem önerip hem (kişinin yanıtıyla) kabul etmesi demek —
ADR-0013/0042 değişir. `accepted_by` ne yazar; yetenek bildirmeyen
istemcide kuyruk tek yol olarak kalır.
- [ ] İlgili protokol sayfaları okunur; sunucu durumsuz kalır
- [ ] `propose_note`: istemci yeteneği bildirdiyse form, bildirmediyse
      bugünkü davranış
- [ ] Yalnız modern dönem
- [ ] Ret ve vazgeçme öneriyi kuyrukta bırakır

Kabul: yetenek bildirmeyen çağrıda davranış bugünkü gibi; formda kabul tek
not üretir, çift yanıt ikinci notu üretmez; kabul edilen not `accepted_by`
ile ayırt edilir.
Bedel: formu bir insanın gördüğünü sunucu doğrulayamaz; ADR-0042'nin yazdığı
bedeli büyütür. Yalnız gerçek istemciyle kanıtlanır.

## Faz 23: Yeni çekme kaynakları
Mevcut çekme modeli (ADR-0025, ADR-0047) hazır; adaylar Readwise, ICS/CalDAV
takvimi, RSS/Atom, e-postayla giriş.
Önce karar: hangisi önce (Faz 9'daki gibi); kaynak başına kütüphane mi elde
yazım mı (ADR-0002); zamanlanmış çekme hâlâ kararsız (ADR-0025).
- [ ] Seçilen ilk kaynak için çekici, `source_ref` ile güncelleme
      (ADR-0047), `httptest` düzenekleri
- [ ] Alan adları resmi sayfadan okunur, sayfa ve tarih koda yazılır
- [ ] Panelde bağlantı formu
- [ ] **[SEN]** gerçek hesapla deneme

Kabul: aynı öğe iki çekişte tek not; her çekilen not `tainted` ve kökeniyle
(Faz 15 tablosunda satır).
Bedel: her kaynak gerçek hizmetle denenmemişler listesine bir madde ekler;
Jira ve GitHub hâlâ o listede. Talep verisi yok. Bu yüzden geç.

## Faz 24: İki cihazda düzenleme — önce sayım, sonra tasarım
Hazır eşitleme motorlarının hiçbiri kayıtlı bir kararı bozmadan oturmuyor.
Tek kullanıcı ve 2–3 cihaz için aday: sunucu hakemliğinde, alan başına son
yazan kazanır. Faz 18'in geçmişi kaybeden sürümü sakladığı için acil değil.
Önce karar: ADR-0012'nin değişikliği ("the clock is load-bearing"),
ADR-0019, ADR-0032. Karar verilmeden kod yok; bu faz bir ADR taslağı ve bir
sayım üretir.
- [ ] Sayım: Faz 18'in geçmişinde başka cihazdan gelen kaç üzerine yazma var
- [ ] Tasarım notu: alan başına damga mı, not başına mı; çakışma kopyası;
      mezar taşı saklama süresi
- [ ] İki tarayıcı profiliyle çakışma senaryosu

Kabul: sayım yazılı; sıfırsa faz kapanır ve ADR-0012 olduğu gibi kalır.
Bedel: telefon kullanımı olmadan sayım anlamsızdır.

## Faz 25: OAuth
Araştırma notuna göre ChatGPT özel MCP sunucusunda yalnız OAuth ya da
kimliksiz erişim kabul ediyor; Claude özel bağlayıcıları statik başlığı
kabul ediyor (ADR-0041), yani Claude için gerekmiyor.
Önce karar: ADR-0041'i devirir ("No OAuth … nobody has asked for one"),
ADR-0030'a ve ADR-0002'ye dokunur. Asıl soru: ChatGPT'den bağlanma ya da
dizin listelemesi isteniyor mu. Yoksa faz açılmaz.
- [ ] Her alan ve uç yolu resmi sayfalardan okunur
- [ ] Kaynak üst verisi ve `401` yanıtı; yetkilendirme sunucusu üst verisi;
      onay sayfası; token ve yenileme uçları
- [ ] Token'ın bu sunucu için kesildiğinin denetimi; cihaz token'ları
      çalışmaya devam eder
- [ ] **[SEN]** gerçek istemciyle bağlanma

Kabul: `curl` ile tam akış; yanlış kaynak için kesilmiş token reddediliyor;
statik başlıkla bağlanan mevcut istemciler değişmeden çalışıyor.
Bedel: güvenlik açısından kritik, elde yazılmış kod.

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
      Paket ilk yayında private başlar; public yapmak **[SEN]**
- [ ] v0.2.0 — etiket **[SEN]**; önkoşul kalmadı, Faz 6–13 `main`'de
      (d5014f8). İlk `v*` etiketi `image.yml`'ı ilk kez koşturur.
      2026-12-13: sürüm notları `docs/releases/v0.2.0.md`; `release.sh
      v0.2.0` yerelde geçti; v0.1.1 deposu yükseltmede açıldı. Etiket
      atıldı (5b16104); `release` ve `image` ilk koşuda geçti. Kalan:
      taslağı yayınlamak ve paketi public yapmak **[SEN]**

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

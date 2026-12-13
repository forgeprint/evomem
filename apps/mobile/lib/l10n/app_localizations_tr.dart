// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for Turkish (`tr`).
class AppLocalizationsTr extends AppLocalizations {
  AppLocalizationsTr([String locale = 'tr']) : super(locale);

  @override
  String get appTitle => 'Evomem';

  @override
  String get homeScreenTitle => 'Hafıza';

  @override
  String get searchHint => 'Notlarda ara...';

  @override
  String get addNote => 'Not ekle';

  @override
  String get noteContentLabel => 'Not';

  @override
  String get saveNote => 'Kaydet';

  @override
  String get cancel => 'Vazgeç';

  @override
  String get noteSaved => 'Not kaydedildi';

  @override
  String get noteDeleted => 'Not silindi';

  @override
  String get deleteNote => 'Notu sil';

  @override
  String get deleteConfirm => 'Bu not silinsin mi?';

  @override
  String get projectLabel => 'Proje';

  @override
  String get sourceTypeLabel => 'Kaynak';

  @override
  String get settings => 'Ayarlar';

  @override
  String get syncStatus => 'Eşitleme durumu';

  @override
  String lastSynced(String time) {
    return 'Son eşitleme: $time';
  }

  @override
  String get syncNow => 'Şimdi eşitle';

  @override
  String get syncing => 'Eşitleniyor...';

  @override
  String syncFailed(String error) {
    return 'Eşitleme başarısız: $error';
  }

  @override
  String get noNotes => 'Henüz not yok. Eklemek için + simgesine dokunun.';

  @override
  String noteTooLong(int max) {
    return 'Not çok uzun (en çok $max karakter).';
  }

  @override
  String get noteBlank => 'Not boş olamaz.';

  @override
  String get openNote => 'Notu aç';

  @override
  String get backToList => 'Listeye dön';

  @override
  String get noteNotFound => 'Not bulunamadı.';

  @override
  String get pageMissing => 'Böyle bir sayfa yok.';

  @override
  String get recordVoiceNote => 'Kaydı başlat';

  @override
  String get stopRecording => 'Durdur';

  @override
  String get recordVoiceNoteTooltip => 'Sesli not kaydet';

  @override
  String get stopRecordingTooltip => 'Kaydı durdur';

  @override
  String get recordingNeedsMicrophone =>
      'Sesli not kaydetmek için Evomem\'in mikrofona erişmesi gerekiyor.';

  @override
  String get recordingFailed => 'Kayıt başlatılamadı.';

  @override
  String get recordingWasEmpty => 'Kayıt boştu.';

  @override
  String get sources => 'Kaynaklar';

  @override
  String get groups => 'Gruplar';

  @override
  String get log => 'Günlük';

  @override
  String get delete => 'Sil';

  @override
  String get unpin => 'Sabitlemeyi kaldır';

  @override
  String get pin => 'Sabitle';

  @override
  String get copyAll => 'Tümünü kopyala';

  @override
  String get copied => 'kopyalandı';

  @override
  String get clear => 'Temizle';

  @override
  String get logEmpty =>
      'Henüz bir şey yok. Uygulamanın yaptıkları — bir kaydın başlaması, bir eşitlemenin başarısız olması — burada görünür.';

  @override
  String get serverUnreachable =>
      'Sunucuya ulaşılamadı ve bu cihazda ondan saklanmış bir şey yok.';

  @override
  String get serverUnreadable =>
      'Sunucu, bu sürümün okuyamadığı bir yanıt verdi.';

  @override
  String get sameAppOtherAddress =>
      '\n\nBunları zaten girdiyseniz adres çubuğuna bakın: localhost\'ta kaydedilen ayarlar 127.0.0.1\'de görünmez, tersi de geçerli.';

  @override
  String get groupsNotConfigured =>
      'Ayarlar\'da sunucu adresini ve token\'ı girin. Gruplar sunucuda oluşturulur, bu ekranın bir sunucuya ihtiyacı var.';

  @override
  String get reload => 'Yenile';

  @override
  String get groupsLoadFailed => 'Gruplar yüklenemedi.';

  @override
  String get groupsEmpty =>
      'Henüz bir şey gruplanmadı. Grupları MCP ile bağlanan bir ajan oluşturur; bu ekran onun yaptığını gösterir.';

  @override
  String offlineCopy(String when) {
    return 'Çevrimdışı: sunucuya ulaşılamadı. Bu, $when itibarıyla görünen hâli; sunucu yeniden yanıt verene kadar hiçbir şey değiştirilemez.';
  }

  @override
  String get tryAgain => 'Yeniden dene';

  @override
  String get keptAsNote => 'Not olarak saklandı';

  @override
  String get turnedDown => 'Reddedildi';

  @override
  String get proposals => 'Öneriler';

  @override
  String get proposalsLoadFailed => 'Öneriler yüklenemedi.';

  @override
  String get proposalsEmpty =>
      'Bekleyen bir şey yok. Bir ajan not önerdiğinde, siz kabul edene ya da reddedene kadar burada görünür.';

  @override
  String proposalWhy(String reason) {
    return 'Neden: $reason';
  }

  @override
  String get proposalFromOutside =>
      'Ajan bunun projenin dışından geldiğini söylüyor: bir web sayfası, bir dosya, başka bir araç.';

  @override
  String get reject => 'Reddet';

  @override
  String get accept => 'Kabul et';

  @override
  String get edit => 'Düzenle';

  @override
  String get togglePin => 'Sabitlemeyi değiştir';

  @override
  String get metadata => 'Üst veri';

  @override
  String get editNote => 'Notu düzenle';

  @override
  String get nothingToPlay =>
      'Çalınacak bir şey yok. Tarayıcıda yapılan bir kayıt sayfa yenilenince kaybolur; eşitleme onu saklar.';

  @override
  String couldNotPlay(String error) {
    return 'Çalınamadı: $error';
  }

  @override
  String get switchProject => 'Proje değiştir';

  @override
  String get forgetName => 'Bu adı unut';

  @override
  String get newProjectEllipsis => 'Yeni proje…';

  @override
  String get newProject => 'Yeni proje';

  @override
  String get name => 'Ad';

  @override
  String get keptUntilWritten => 'İçine yazana kadar burada tutulur';

  @override
  String get switchToIt => 'Ona geç';

  @override
  String get renameGroup => 'Bu grubu yeniden adlandır';

  @override
  String get summary => 'Özet';

  @override
  String get summaryHelp => 'Bu grubun ne hakkında olduğu. Boş olabilir.';

  @override
  String get takenOut => 'gruptan çıkarıldı; not yerinde duruyor';

  @override
  String get deleteGroupQ => 'Bu grup silinsin mi?';

  @override
  String get deleteGroupBody =>
      'Gruplama gider, notlar kalır. Bir ajan ya da siz onu yeniden oluşturabilirsiniz.';

  @override
  String get deleteTheGroup => 'Grubu sil';

  @override
  String get group => 'Grup';

  @override
  String get rename => 'Yeniden adlandır';

  @override
  String get deleteThisGroup => 'Bu grubu sil';

  @override
  String get groupLoadFailed => 'Bu grup yüklenemedi.';

  @override
  String noteCount(int count) {
    return '$count not';
  }

  @override
  String get markFromOutside => 'dışarıdan';

  @override
  String get markTranscribed => 'makine dökümü';

  @override
  String get markEndorsed => 'onaylı';

  @override
  String get takeOutOfGroup => 'Bu gruptan çıkar';

  @override
  String pullOutcome(int pulled, int considered) {
    return '$considered kaynaktan $pulled not';
  }

  @override
  String pullFailedPart(int failed) {
    return ', $failed başarısız';
  }

  @override
  String idsDropped(int count) {
    return ', $count kimlik atıldı';
  }

  @override
  String get allGrouped => 'her not zaten bir grupta';

  @override
  String organizeOutcome(int created, int grouped) {
    return '$grouped not üzerinde $created grup';
  }

  @override
  String forgotSource(String source) {
    return '$source unutuldu, token\'ı da';
  }

  @override
  String get devices => 'Cihazlar';

  @override
  String get grouping => 'Gruplanıyor…';

  @override
  String get groupNotes => 'Notları grupla';

  @override
  String get pulling => 'Çekiliyor…';

  @override
  String get syncNowSources => 'Şimdi çek';

  @override
  String get sourcesLoadFailed => 'Kaynaklar yüklenemedi.';

  @override
  String get noSources =>
      'Bağlı kaynak yok. Başkasına ait bir kaynak — Jira ya da GitHub — bu sunucunun onların API\'sini çağırmasıyla çekilir.';

  @override
  String asAccount(String account) {
    return '$account olarak';
  }

  @override
  String groupsWith(String model) {
    return 'notları şununla gruplar: $model';
  }

  @override
  String asksFor(String query) {
    return 'istediği: $query';
  }

  @override
  String lastPulled(String at) {
    return 'son çekiş $at';
  }

  @override
  String lastFailure(String error) {
    return 'son hata: $error';
  }

  @override
  String get forgetModelKey => 'Bu model anahtarını unut';

  @override
  String get forgetSource => 'Bu kaynağı unut';

  @override
  String get connected => 'bağlandı';

  @override
  String get connectSource => 'Bir kaynak bağla';

  @override
  String get siteAddress => 'Site adresi';

  @override
  String get githubHostHelp =>
      'github.com için boş bırakın; değilse bir Enterprise adresi';

  @override
  String get accountEmail => 'Hesap e-postası';

  @override
  String get jiraEmailHelp => 'Jira kullanıcı adını değil e-postayı ister';

  @override
  String get accessToken => 'Erişim token\'ı';

  @override
  String get apiToken => 'API token\'ı';

  @override
  String get sealedOnce =>
      'Bir kez gönderilir ve sunucuda mühürlenir; bir daha gösterilmez';

  @override
  String get repository => 'Depo';

  @override
  String get fileUnderProject => 'Notları şu projeye koy';

  @override
  String get connecting => 'Bağlanıyor…';

  @override
  String get connect => 'Bağla';

  @override
  String get modelConnected => 'model bağlandı';

  @override
  String get connectModel => 'Bir model bağla';

  @override
  String get modelWarning =>
      'Bir model bağlıyken \"Notları grupla\"ya basmak, gruplanan notların metnini bu adrese gönderir. MCP ile bağlanan bir ajan notları bunların hiçbiri olmadan gruplayabilir.';

  @override
  String get serverAddress => 'Sunucu adresi';

  @override
  String get model => 'Model';

  @override
  String get apiKey => 'API anahtarı';

  @override
  String get groupInProject => 'Notları şu projede grupla';

  @override
  String get connectModelButton => 'Modeli bağla';

  @override
  String get nameTheDevice => 'Diğerlerinden ayırabilmek için bir ad verin.';

  @override
  String tokenFor(String name) {
    return '$name için token';
  }

  @override
  String get tokenShownOnce =>
      'Yalnızca bu kez gösterilir. Sunucu bir özet tutar, geri okunamaz — kaybolursa iptal edip yenisini oluşturun.';

  @override
  String get copyAndClose => 'Kopyala ve kapat';

  @override
  String get close => 'Kapat';

  @override
  String revokedNext(String name) {
    return '$name bir sonraki isteğinden itibaren reddedilir';
  }

  @override
  String get devicesLoadFailed => 'Cihazlar yüklenemedi.';

  @override
  String get noAccounts =>
      'Evomem\'de hesap yok. Bir cihaz sizin olduğunu token\'la söyler; her birinin ayrı token\'ı olması, bir telefonu kaybetmenin yalnızca o telefona mal olmasını sağlar.';

  @override
  String get addDevice => 'Bir cihaz ekle';

  @override
  String get deviceNameHint => 'telefon, tarayıcı, kestirme';

  @override
  String get making => 'Oluşturuluyor…';

  @override
  String get makeToken => 'Token oluştur';

  @override
  String revokedOn(String day) {
    return '$day tarihinde iptal edildi';
  }

  @override
  String lastUsedOn(String day) {
    return 'son kullanım $day';
  }

  @override
  String get neverUsed => 'hiç kullanılmadı';

  @override
  String get revoke => 'İptal et';

  @override
  String get settingsSaved => 'Ayarlar kaydedildi';

  @override
  String get enterServerFirst => 'Önce sunucu adresini ve API token\'ını girin';

  @override
  String get connectionOk => 'Bağlantı başarılı!';

  @override
  String connectionFailed(int status) {
    return 'Bağlantı başarısız: $status';
  }

  @override
  String connectionError(String error) {
    return 'Bağlantı hatası: $error';
  }

  @override
  String get apiConfiguration => 'API ayarları';

  @override
  String get serverUrlLabel => 'Sunucu adresi (ör. http://192.168.1.100:8765)';

  @override
  String get apiTokenLabel => 'API token\'ı (Bearer)';

  @override
  String get apiTokenHint => 'Bearer token\'ınızı girin';

  @override
  String get saveSettings => 'Ayarları kaydet';

  @override
  String get testing => 'Deneniyor...';

  @override
  String get testConnection => 'Bağlantıyı dene';

  @override
  String get syncConfiguration => 'Eşitleme ayarları';

  @override
  String get status => 'Durum';

  @override
  String get configured => 'Ayarlı';

  @override
  String get notConfigured => 'Ayarlı değil';

  @override
  String get server => 'Sunucu';

  @override
  String get batchSize => 'Toplu boyut';

  @override
  String batchNotes(int count) {
    return '$count not';
  }

  @override
  String get timeout => 'Zaman aşımı';

  @override
  String get localStorage => 'Yerel depolama';

  @override
  String get databasePath => 'Veritabanı yolu';

  @override
  String get clearAllLocal => 'Tüm yerel verileri sil';

  @override
  String get about => 'Hakkında';

  @override
  String get version => 'Sürüm';

  @override
  String get openSource => 'Açık kaynak';

  @override
  String get licence => 'Apache-2.0 lisansı';

  @override
  String get databaseInfo => 'Veritabanı bilgisi';

  @override
  String dbPath(String path) {
    return 'Yol: $path';
  }

  @override
  String get dbType => 'Tür: SQLite (sqflite)';

  @override
  String get dbSchema => 'Şema: Evomem Go arka ucuyla uyumlu';

  @override
  String get ok => 'Tamam';

  @override
  String get clearAllQ => 'Tüm veriler silinsin mi?';

  @override
  String get clearAllBody =>
      'Bu, tüm yerel notları ve ayarları siler. Geri alınamaz.';

  @override
  String get allCleared => 'Tüm yerel veriler silindi';

  @override
  String get syncNotConfigured =>
      'Eşitleme ayarlı değil. Ayarlar\'da sunucu adresini ve API token\'ını girin.';

  @override
  String syncedCame(int notes, int deletions) {
    return 'Eşitlendi — sunucudan $notes not ve $deletions silme geldi';
  }

  @override
  String get unknownError => 'Bilinmeyen hata';

  @override
  String get lastSyncedLabel => 'Son eşitleme';

  @override
  String get never => 'Hiç';

  @override
  String get pendingChanges => 'Bekleyen değişiklikler';

  @override
  String pendingCounts(int notes, int deletions) {
    return '$notes not, $deletions silme';
  }

  @override
  String get error => 'Hata';

  @override
  String get idle => 'Boşta';

  @override
  String get syncConfigureHint =>
      'Bulut eşitlemesini açmak için Ayarlar\'da Evomem sunucu adresini ve API token\'ını girin.';

  @override
  String get syncExplained =>
      'Eşitleme iki yönlüdür. Bu cihazın yazdığı yukarı gönderilir; sunucuda olup bu cihazda olmayan — başka yerde silinmiş notlar dahil — aşağı iner. Not yine bir cihazda yazılır, sunucuda değil. Arşivlenmiş notlar (6 aydan eski) cihazda seyreltilir ama bulutta tutulur.';
}

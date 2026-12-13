// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for English (`en`).
class AppLocalizationsEn extends AppLocalizations {
  AppLocalizationsEn([String locale = 'en']) : super(locale);

  @override
  String get appTitle => 'Evomem';

  @override
  String get homeScreenTitle => 'Memory';

  @override
  String get searchHint => 'Search notes...';

  @override
  String get addNote => 'Add Note';

  @override
  String get noteContentLabel => 'Note content';

  @override
  String get saveNote => 'Save';

  @override
  String get cancel => 'Cancel';

  @override
  String get noteSaved => 'Note saved';

  @override
  String get noteDeleted => 'Note deleted';

  @override
  String get deleteNote => 'Delete note';

  @override
  String get deleteConfirm => 'Are you sure you want to delete this note?';

  @override
  String get projectLabel => 'Project';

  @override
  String get sourceTypeLabel => 'Source';

  @override
  String get settings => 'Settings';

  @override
  String get syncStatus => 'Sync Status';

  @override
  String lastSynced(String time) {
    return 'Last synced: $time';
  }

  @override
  String get syncNow => 'Sync Now';

  @override
  String get syncing => 'Syncing...';

  @override
  String syncFailed(String error) {
    return 'Sync failed: $error';
  }

  @override
  String get noNotes => 'No notes yet. Tap + to add one.';

  @override
  String noteTooLong(int max) {
    return 'Note is too long (max $max characters).';
  }

  @override
  String get noteBlank => 'Note cannot be empty.';

  @override
  String get openNote => 'Open note';

  @override
  String get backToList => 'Back to list';

  @override
  String get noteNotFound => 'Note not found.';

  @override
  String get pageMissing => 'That page does not exist.';

  @override
  String get recordVoiceNote => 'Record';

  @override
  String get stopRecording => 'Stop';

  @override
  String get recordVoiceNoteTooltip => 'Record a voice note';

  @override
  String get stopRecordingTooltip => 'Stop recording';

  @override
  String get recordingNeedsMicrophone =>
      'Evomem needs the microphone to record a voice note.';

  @override
  String get recordingFailed => 'The recording could not be started.';

  @override
  String get recordingWasEmpty => 'That recording was empty.';

  @override
  String get sources => 'Sources';

  @override
  String get groups => 'Groups';

  @override
  String get log => 'Log';

  @override
  String get delete => 'Delete';

  @override
  String get unpin => 'Unpin';

  @override
  String get pin => 'Pin';

  @override
  String get copyAll => 'Copy all';

  @override
  String get copied => 'copied';

  @override
  String get clear => 'Clear';

  @override
  String get logEmpty =>
      'Nothing yet. What the app does — a recording starting, a sync failing — shows up here.';

  @override
  String get serverUnreachable =>
      'The server could not be reached, and nothing from it has been kept on this device yet.';

  @override
  String get serverUnreadable =>
      'The server answered something this version cannot read.';

  @override
  String get sameAppOtherAddress =>
      '\n\nIf you have set them already, check the address bar: settings saved at localhost are not visible at 127.0.0.1, or the other way round.';

  @override
  String get groupsNotConfigured =>
      'Set the server address and token in Settings. Groupings are made on the server, so this screen needs one.';

  @override
  String get reload => 'Reload';

  @override
  String get groupsLoadFailed => 'Could not load the groupings.';

  @override
  String get groupsEmpty =>
      'Nothing has been grouped yet. An agent connected over MCP makes the groups; this screen shows what it did.';

  @override
  String offlineCopy(String when) {
    return 'Offline: the server could not be reached. This is how it was at $when, and nothing can be changed until it answers again.';
  }

  @override
  String get tryAgain => 'Try again';

  @override
  String get keptAsNote => 'Kept as a note';

  @override
  String get turnedDown => 'Turned down';

  @override
  String get proposals => 'Proposals';

  @override
  String get proposalsLoadFailed => 'Could not load the proposals.';

  @override
  String get proposalsEmpty =>
      'Nothing is waiting. When an agent proposes a note, it shows here until you accept or reject it.';

  @override
  String proposalWhy(String reason) {
    return 'Why: $reason';
  }

  @override
  String get proposalFromOutside =>
      'The agent says this came from outside the project: a web page, a file, another tool.';

  @override
  String get reject => 'Reject';

  @override
  String get accept => 'Accept';

  @override
  String get edit => 'Edit';

  @override
  String get togglePin => 'Toggle pin';

  @override
  String get metadata => 'Metadata';

  @override
  String get editNote => 'Edit Note';

  @override
  String get nothingToPlay =>
      'There is nothing to play. A recording made in a browser does not survive a reload; syncing keeps it.';

  @override
  String couldNotPlay(String error) {
    return 'Could not play it: $error';
  }

  @override
  String get switchProject => 'Switch project';

  @override
  String get forgetName => 'Forget this name';

  @override
  String get newProjectEllipsis => 'New project…';

  @override
  String get newProject => 'New project';

  @override
  String get name => 'Name';

  @override
  String get keptUntilWritten => 'Kept here until you write in it';

  @override
  String get switchToIt => 'Switch to it';

  @override
  String get renameGroup => 'Rename this group';

  @override
  String get summary => 'Summary';

  @override
  String get summaryHelp => 'What this group is about. May be empty.';

  @override
  String get takenOut => 'taken out of the group; the note is still there';

  @override
  String get deleteGroupQ => 'Delete this group?';

  @override
  String get deleteGroupBody =>
      'The grouping goes and the notes stay. An agent can make it again, or you can.';

  @override
  String get deleteTheGroup => 'Delete the group';

  @override
  String get group => 'Group';

  @override
  String get rename => 'Rename';

  @override
  String get deleteThisGroup => 'Delete this group';

  @override
  String get groupLoadFailed => 'Could not load this group.';

  @override
  String noteCount(int count) {
    return '$count note(s)';
  }

  @override
  String get markFromOutside => 'from outside';

  @override
  String get markTranscribed => 'machine transcription';

  @override
  String get markEndorsed => 'endorsed';

  @override
  String get takeOutOfGroup => 'Take out of this group';

  @override
  String pullOutcome(int pulled, int considered) {
    return '$pulled note(s) from $considered source(s)';
  }

  @override
  String pullFailedPart(int failed) {
    return ', $failed failed';
  }

  @override
  String idsDropped(int count) {
    return ', $count id(s) dropped';
  }

  @override
  String get allGrouped => 'every note is already in a group';

  @override
  String organizeOutcome(int created, int grouped) {
    return '$created group(s) over $grouped note(s)';
  }

  @override
  String forgotSource(String source) {
    return 'forgot $source, and its token with it';
  }

  @override
  String get devices => 'Devices';

  @override
  String get grouping => 'Grouping…';

  @override
  String get groupNotes => 'Group notes';

  @override
  String get pulling => 'Pulling…';

  @override
  String get syncNowSources => 'Sync now';

  @override
  String get sourcesLoadFailed => 'Could not load the sources.';

  @override
  String get noSources =>
      'No sources connected. A source somebody else owns — Jira or GitHub — is pulled by this server calling their API.';

  @override
  String asAccount(String account) {
    return 'as $account';
  }

  @override
  String groupsWith(String model) {
    return 'groups notes with: $model';
  }

  @override
  String asksFor(String query) {
    return 'asks for: $query';
  }

  @override
  String lastPulled(String at) {
    return 'last pulled $at';
  }

  @override
  String lastFailure(String error) {
    return 'last failure: $error';
  }

  @override
  String get forgetModelKey => 'Forget this model key';

  @override
  String get forgetSource => 'Forget this source';

  @override
  String get connected => 'connected';

  @override
  String get connectSource => 'Connect a source';

  @override
  String get siteAddress => 'Site address';

  @override
  String get githubHostHelp =>
      'Leave empty for github.com; an Enterprise host otherwise';

  @override
  String get accountEmail => 'Account email';

  @override
  String get jiraEmailHelp => 'Jira takes the email, not the username';

  @override
  String get accessToken => 'Access token';

  @override
  String get apiToken => 'API token';

  @override
  String get sealedOnce =>
      'Sent once and sealed on the server; never shown again';

  @override
  String get repository => 'Repository';

  @override
  String get fileUnderProject => 'File notes under project';

  @override
  String get connecting => 'Connecting…';

  @override
  String get connect => 'Connect';

  @override
  String get modelConnected => 'model connected';

  @override
  String get connectModel => 'Connect a model';

  @override
  String get modelWarning =>
      'With a model connected, pressing \"Group notes\" sends the text of the notes being grouped to this address. An agent connected over MCP can group notes without any of this.';

  @override
  String get serverAddress => 'Server address';

  @override
  String get model => 'Model';

  @override
  String get apiKey => 'API key';

  @override
  String get groupInProject => 'Group notes in project';

  @override
  String get connectModelButton => 'Connect model';

  @override
  String get nameTheDevice =>
      'Give it a name, so you can tell it from the others.';

  @override
  String tokenFor(String name) {
    return 'Token for $name';
  }

  @override
  String get tokenShownOnce =>
      'This is the only time it is shown. The server keeps a hash, so nothing can read it back — if it is lost, revoke it and make another.';

  @override
  String get copyAndClose => 'Copy and close';

  @override
  String get close => 'Close';

  @override
  String revokedNext(String name) {
    return '$name is refused from its next request';
  }

  @override
  String get devicesLoadFailed => 'Could not load the devices.';

  @override
  String get noAccounts =>
      'Evomem has no accounts. A token is how a device says it is yours, and having one each is what makes losing a phone cost a phone.';

  @override
  String get addDevice => 'Add a device';

  @override
  String get deviceNameHint => 'phone, browser, shortcut';

  @override
  String get making => 'Making…';

  @override
  String get makeToken => 'Make a token';

  @override
  String revokedOn(String day) {
    return 'revoked $day';
  }

  @override
  String lastUsedOn(String day) {
    return 'last used $day';
  }

  @override
  String get neverUsed => 'never used';

  @override
  String get revoke => 'Revoke';

  @override
  String get settingsSaved => 'Settings saved';

  @override
  String get enterServerFirst => 'Please enter server URL and API token first';

  @override
  String get connectionOk => 'Connection successful!';

  @override
  String connectionFailed(int status) {
    return 'Connection failed: $status';
  }

  @override
  String connectionError(String error) {
    return 'Connection error: $error';
  }

  @override
  String get apiConfiguration => 'API Configuration';

  @override
  String get serverUrlLabel => 'Server URL (e.g., http://192.168.1.100:8765)';

  @override
  String get apiTokenLabel => 'API Token (Bearer)';

  @override
  String get apiTokenHint => 'Enter your bearer token';

  @override
  String get saveSettings => 'Save Settings';

  @override
  String get testing => 'Testing...';

  @override
  String get testConnection => 'Test Connection';

  @override
  String get syncConfiguration => 'Sync Configuration';

  @override
  String get status => 'Status';

  @override
  String get configured => 'Configured';

  @override
  String get notConfigured => 'Not configured';

  @override
  String get server => 'Server';

  @override
  String get batchSize => 'Batch Size';

  @override
  String batchNotes(int count) {
    return '$count notes';
  }

  @override
  String get timeout => 'Timeout';

  @override
  String get localStorage => 'Local Storage';

  @override
  String get databasePath => 'Database Path';

  @override
  String get clearAllLocal => 'Clear All Local Data';

  @override
  String get about => 'About';

  @override
  String get version => 'Version';

  @override
  String get openSource => 'Open Source';

  @override
  String get licence => 'Apache-2.0 License';

  @override
  String get databaseInfo => 'Database Info';

  @override
  String dbPath(String path) {
    return 'Path: $path';
  }

  @override
  String get dbType => 'Type: SQLite (sqflite)';

  @override
  String get dbSchema => 'Schema: Compatible with Evomem Go backend';

  @override
  String get ok => 'OK';

  @override
  String get clearAllQ => 'Clear All Data?';

  @override
  String get clearAllBody =>
      'This will delete all local notes and settings. This cannot be undone.';

  @override
  String get allCleared => 'All local data cleared';

  @override
  String get syncNotConfigured =>
      'Sync not configured. Set server URL and API token in Settings.';

  @override
  String syncedCame(int notes, int deletions) {
    return 'Synced — $notes note(s) and $deletions deletion(s) came from the server';
  }

  @override
  String get unknownError => 'Unknown error';

  @override
  String get lastSyncedLabel => 'Last synced';

  @override
  String get never => 'Never';

  @override
  String get pendingChanges => 'Pending Changes';

  @override
  String pendingCounts(int notes, int deletions) {
    return '$notes notes, $deletions deletions';
  }

  @override
  String get error => 'Error';

  @override
  String get idle => 'Idle';

  @override
  String get syncConfigureHint =>
      'Configure the Evomem server URL and API token in Settings to enable cloud synchronization.';

  @override
  String get syncExplained =>
      'Sync goes both ways. What this device wrote is sent up; what the server has that this device does not — including notes somebody deleted elsewhere — comes back down. A note is still written on a device, not on the server. Archived notes (older than 6 months) are thinned locally but kept in the cloud.';
}

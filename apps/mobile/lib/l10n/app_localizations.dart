import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:intl/intl.dart' as intl;

import 'app_localizations_en.dart';
import 'app_localizations_tr.dart';

// ignore_for_file: type=lint

/// Callers can lookup localized strings with an instance of AppLocalizations
/// returned by `AppLocalizations.of(context)`.
///
/// Applications need to include `AppLocalizations.delegate()` in their app's
/// `localizationDelegates` list, and the locales they support in the app's
/// `supportedLocales` list. For example:
///
/// ```dart
/// import 'l10n/app_localizations.dart';
///
/// return MaterialApp(
///   localizationsDelegates: AppLocalizations.localizationsDelegates,
///   supportedLocales: AppLocalizations.supportedLocales,
///   home: MyApplicationHome(),
/// );
/// ```
///
/// ## Update pubspec.yaml
///
/// Please make sure to update your pubspec.yaml to include the following
/// packages:
///
/// ```yaml
/// dependencies:
///   # Internationalization support.
///   flutter_localizations:
///     sdk: flutter
///   intl: any # Use the pinned version from flutter_localizations
///
///   # Rest of dependencies
/// ```
///
/// ## iOS Applications
///
/// iOS applications define key application metadata, including supported
/// locales, in an Info.plist file that is built into the application bundle.
/// To configure the locales supported by your app, you’ll need to edit this
/// file.
///
/// First, open your project’s ios/Runner.xcworkspace Xcode workspace file.
/// Then, in the Project Navigator, open the Info.plist file under the Runner
/// project’s Runner folder.
///
/// Next, select the Information Property List item, select Add Item from the
/// Editor menu, then select Localizations from the pop-up menu.
///
/// Select and expand the newly-created Localizations item then, for each
/// locale your application supports, add a new item and select the locale
/// you wish to add from the pop-up menu in the Value field. This list should
/// be consistent with the languages listed in the AppLocalizations.supportedLocales
/// property.
abstract class AppLocalizations {
  AppLocalizations(String locale)
    : localeName = intl.Intl.canonicalizedLocale(locale.toString());

  final String localeName;

  static AppLocalizations of(BuildContext context) {
    return Localizations.of<AppLocalizations>(context, AppLocalizations)!;
  }

  static const LocalizationsDelegate<AppLocalizations> delegate =
      _AppLocalizationsDelegate();

  /// A list of this localizations delegate along with the default localizations
  /// delegates.
  ///
  /// Returns a list of localizations delegates containing this delegate along with
  /// GlobalMaterialLocalizations.delegate, GlobalCupertinoLocalizations.delegate,
  /// and GlobalWidgetsLocalizations.delegate.
  ///
  /// Additional delegates can be added by appending to this list in
  /// MaterialApp. This list does not have to be used at all if a custom list
  /// of delegates is preferred or required.
  static const List<LocalizationsDelegate<dynamic>> localizationsDelegates =
      <LocalizationsDelegate<dynamic>>[
        delegate,
        GlobalMaterialLocalizations.delegate,
        GlobalCupertinoLocalizations.delegate,
        GlobalWidgetsLocalizations.delegate,
      ];

  /// A list of this localizations delegate's supported locales.
  static const List<Locale> supportedLocales = <Locale>[
    Locale('en'),
    Locale('tr'),
  ];

  /// The application name, shown in the app bar and the task switcher.
  ///
  /// In en, this message translates to:
  /// **'Evomem'**
  String get appTitle;

  /// Title of the home screen showing notes list.
  ///
  /// In en, this message translates to:
  /// **'Memory'**
  String get homeScreenTitle;

  /// Placeholder text for the search field.
  ///
  /// In en, this message translates to:
  /// **'Search notes...'**
  String get searchHint;

  /// Label of the button that adds a new note.
  ///
  /// In en, this message translates to:
  /// **'Add Note'**
  String get addNote;

  /// Label of the text field a new note content is typed into.
  ///
  /// In en, this message translates to:
  /// **'Note content'**
  String get noteContentLabel;

  /// Label of the button that saves the note.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get saveNote;

  /// Label of the cancel button.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get cancel;

  /// Toast message when a note is saved successfully.
  ///
  /// In en, this message translates to:
  /// **'Note saved'**
  String get noteSaved;

  /// Toast message when a note is deleted.
  ///
  /// In en, this message translates to:
  /// **'Note deleted'**
  String get noteDeleted;

  /// Confirmation dialog title for deleting a note.
  ///
  /// In en, this message translates to:
  /// **'Delete note'**
  String get deleteNote;

  /// Confirmation message for deleting a note.
  ///
  /// In en, this message translates to:
  /// **'Are you sure you want to delete this note?'**
  String get deleteConfirm;

  /// Label for project selection.
  ///
  /// In en, this message translates to:
  /// **'Project'**
  String get projectLabel;

  /// Label for source type selection.
  ///
  /// In en, this message translates to:
  /// **'Source'**
  String get sourceTypeLabel;

  /// Label for settings menu item.
  ///
  /// In en, this message translates to:
  /// **'Settings'**
  String get settings;

  /// Label for sync status screen.
  ///
  /// In en, this message translates to:
  /// **'Sync Status'**
  String get syncStatus;

  /// Shows when the last sync occurred.
  ///
  /// In en, this message translates to:
  /// **'Last synced: {time}'**
  String lastSynced(String time);

  /// Button to trigger manual sync.
  ///
  /// In en, this message translates to:
  /// **'Sync Now'**
  String get syncNow;

  /// Text shown during sync operation.
  ///
  /// In en, this message translates to:
  /// **'Syncing...'**
  String get syncing;

  /// Error message when sync fails.
  ///
  /// In en, this message translates to:
  /// **'Sync failed: {error}'**
  String syncFailed(String error);

  /// Empty state message when there are no notes.
  ///
  /// In en, this message translates to:
  /// **'No notes yet. Tap + to add one.'**
  String get noNotes;

  /// Error when note exceeds max length.
  ///
  /// In en, this message translates to:
  /// **'Note is too long (max {max} characters).'**
  String noteTooLong(int max);

  /// Error when note content is empty.
  ///
  /// In en, this message translates to:
  /// **'Note cannot be empty.'**
  String get noteBlank;

  /// Tooltip for opening a note detail.
  ///
  /// In en, this message translates to:
  /// **'Open note'**
  String get openNote;

  /// Label of the button that returns to the notes list.
  ///
  /// In en, this message translates to:
  /// **'Back to list'**
  String get backToList;

  /// Shown when a note ID is not found.
  ///
  /// In en, this message translates to:
  /// **'Note not found.'**
  String get noteNotFound;

  /// Shown when a link names a location the router cannot match.
  ///
  /// In en, this message translates to:
  /// **'That page does not exist.'**
  String get pageMissing;

  /// Label of the button that starts recording a voice note.
  ///
  /// In en, this message translates to:
  /// **'Record'**
  String get recordVoiceNote;

  /// Label of the button that stops a recording in progress.
  ///
  /// In en, this message translates to:
  /// **'Stop'**
  String get stopRecording;

  /// Tooltip of the record button when nothing is being recorded.
  ///
  /// In en, this message translates to:
  /// **'Record a voice note'**
  String get recordVoiceNoteTooltip;

  /// Tooltip of the record button while a recording is running.
  ///
  /// In en, this message translates to:
  /// **'Stop recording'**
  String get stopRecordingTooltip;

  /// Shown when the microphone was refused.
  ///
  /// In en, this message translates to:
  /// **'Evomem needs the microphone to record a voice note.'**
  String get recordingNeedsMicrophone;

  /// Shown when the recorder itself failed.
  ///
  /// In en, this message translates to:
  /// **'The recording could not be started.'**
  String get recordingFailed;

  /// Shown when a recording captured no audio.
  ///
  /// In en, this message translates to:
  /// **'That recording was empty.'**
  String get recordingWasEmpty;

  /// No description provided for @sources.
  ///
  /// In en, this message translates to:
  /// **'Sources'**
  String get sources;

  /// No description provided for @groups.
  ///
  /// In en, this message translates to:
  /// **'Groups'**
  String get groups;

  /// No description provided for @log.
  ///
  /// In en, this message translates to:
  /// **'Log'**
  String get log;

  /// No description provided for @delete.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get delete;

  /// No description provided for @unpin.
  ///
  /// In en, this message translates to:
  /// **'Unpin'**
  String get unpin;

  /// No description provided for @pin.
  ///
  /// In en, this message translates to:
  /// **'Pin'**
  String get pin;

  /// No description provided for @copyAll.
  ///
  /// In en, this message translates to:
  /// **'Copy all'**
  String get copyAll;

  /// No description provided for @copied.
  ///
  /// In en, this message translates to:
  /// **'copied'**
  String get copied;

  /// No description provided for @clear.
  ///
  /// In en, this message translates to:
  /// **'Clear'**
  String get clear;

  /// No description provided for @logEmpty.
  ///
  /// In en, this message translates to:
  /// **'Nothing yet. What the app does — a recording starting, a sync failing — shows up here.'**
  String get logEmpty;

  /// No description provided for @serverUnreachable.
  ///
  /// In en, this message translates to:
  /// **'The server could not be reached, and nothing from it has been kept on this device yet.'**
  String get serverUnreachable;

  /// No description provided for @serverUnreadable.
  ///
  /// In en, this message translates to:
  /// **'The server answered something this version cannot read.'**
  String get serverUnreadable;

  /// No description provided for @sameAppOtherAddress.
  ///
  /// In en, this message translates to:
  /// **'\n\nIf you have set them already, check the address bar: settings saved at localhost are not visible at 127.0.0.1, or the other way round.'**
  String get sameAppOtherAddress;

  /// No description provided for @groupsNotConfigured.
  ///
  /// In en, this message translates to:
  /// **'Set the server address and token in Settings. Groupings are made on the server, so this screen needs one.'**
  String get groupsNotConfigured;

  /// No description provided for @reload.
  ///
  /// In en, this message translates to:
  /// **'Reload'**
  String get reload;

  /// No description provided for @groupsLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not load the groupings.'**
  String get groupsLoadFailed;

  /// No description provided for @groupsEmpty.
  ///
  /// In en, this message translates to:
  /// **'Nothing has been grouped yet. An agent connected over MCP makes the groups; this screen shows what it did.'**
  String get groupsEmpty;

  /// No description provided for @offlineCopy.
  ///
  /// In en, this message translates to:
  /// **'Offline: the server could not be reached. This is how it was at {when}, and nothing can be changed until it answers again.'**
  String offlineCopy(String when);

  /// No description provided for @tryAgain.
  ///
  /// In en, this message translates to:
  /// **'Try again'**
  String get tryAgain;

  /// No description provided for @keptAsNote.
  ///
  /// In en, this message translates to:
  /// **'Kept as a note'**
  String get keptAsNote;

  /// No description provided for @turnedDown.
  ///
  /// In en, this message translates to:
  /// **'Turned down'**
  String get turnedDown;

  /// No description provided for @proposals.
  ///
  /// In en, this message translates to:
  /// **'Proposals'**
  String get proposals;

  /// No description provided for @proposalsLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not load the proposals.'**
  String get proposalsLoadFailed;

  /// No description provided for @proposalsEmpty.
  ///
  /// In en, this message translates to:
  /// **'Nothing is waiting. When an agent proposes a note, it shows here until you accept or reject it.'**
  String get proposalsEmpty;

  /// No description provided for @proposalWhy.
  ///
  /// In en, this message translates to:
  /// **'Why: {reason}'**
  String proposalWhy(String reason);

  /// No description provided for @proposalFromOutside.
  ///
  /// In en, this message translates to:
  /// **'The agent says this came from outside the project: a web page, a file, another tool.'**
  String get proposalFromOutside;

  /// No description provided for @reject.
  ///
  /// In en, this message translates to:
  /// **'Reject'**
  String get reject;

  /// No description provided for @accept.
  ///
  /// In en, this message translates to:
  /// **'Accept'**
  String get accept;

  /// No description provided for @edit.
  ///
  /// In en, this message translates to:
  /// **'Edit'**
  String get edit;

  /// No description provided for @togglePin.
  ///
  /// In en, this message translates to:
  /// **'Toggle pin'**
  String get togglePin;

  /// No description provided for @metadata.
  ///
  /// In en, this message translates to:
  /// **'Metadata'**
  String get metadata;

  /// No description provided for @editNote.
  ///
  /// In en, this message translates to:
  /// **'Edit Note'**
  String get editNote;

  /// No description provided for @nothingToPlay.
  ///
  /// In en, this message translates to:
  /// **'There is nothing to play. A recording made in a browser does not survive a reload; syncing keeps it.'**
  String get nothingToPlay;

  /// No description provided for @couldNotPlay.
  ///
  /// In en, this message translates to:
  /// **'Could not play it: {error}'**
  String couldNotPlay(String error);

  /// No description provided for @switchProject.
  ///
  /// In en, this message translates to:
  /// **'Switch project'**
  String get switchProject;

  /// No description provided for @forgetName.
  ///
  /// In en, this message translates to:
  /// **'Forget this name'**
  String get forgetName;

  /// No description provided for @newProjectEllipsis.
  ///
  /// In en, this message translates to:
  /// **'New project…'**
  String get newProjectEllipsis;

  /// No description provided for @newProject.
  ///
  /// In en, this message translates to:
  /// **'New project'**
  String get newProject;

  /// No description provided for @name.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get name;

  /// No description provided for @keptUntilWritten.
  ///
  /// In en, this message translates to:
  /// **'Kept here until you write in it'**
  String get keptUntilWritten;

  /// No description provided for @switchToIt.
  ///
  /// In en, this message translates to:
  /// **'Switch to it'**
  String get switchToIt;

  /// No description provided for @renameGroup.
  ///
  /// In en, this message translates to:
  /// **'Rename this group'**
  String get renameGroup;

  /// No description provided for @summary.
  ///
  /// In en, this message translates to:
  /// **'Summary'**
  String get summary;

  /// No description provided for @summaryHelp.
  ///
  /// In en, this message translates to:
  /// **'What this group is about. May be empty.'**
  String get summaryHelp;

  /// No description provided for @takenOut.
  ///
  /// In en, this message translates to:
  /// **'taken out of the group; the note is still there'**
  String get takenOut;

  /// No description provided for @deleteGroupQ.
  ///
  /// In en, this message translates to:
  /// **'Delete this group?'**
  String get deleteGroupQ;

  /// No description provided for @deleteGroupBody.
  ///
  /// In en, this message translates to:
  /// **'The grouping goes and the notes stay. An agent can make it again, or you can.'**
  String get deleteGroupBody;

  /// No description provided for @deleteTheGroup.
  ///
  /// In en, this message translates to:
  /// **'Delete the group'**
  String get deleteTheGroup;

  /// No description provided for @group.
  ///
  /// In en, this message translates to:
  /// **'Group'**
  String get group;

  /// No description provided for @rename.
  ///
  /// In en, this message translates to:
  /// **'Rename'**
  String get rename;

  /// No description provided for @deleteThisGroup.
  ///
  /// In en, this message translates to:
  /// **'Delete this group'**
  String get deleteThisGroup;

  /// No description provided for @groupLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not load this group.'**
  String get groupLoadFailed;

  /// No description provided for @noteCount.
  ///
  /// In en, this message translates to:
  /// **'{count} note(s)'**
  String noteCount(int count);

  /// No description provided for @markFromOutside.
  ///
  /// In en, this message translates to:
  /// **'from outside'**
  String get markFromOutside;

  /// No description provided for @markTranscribed.
  ///
  /// In en, this message translates to:
  /// **'machine transcription'**
  String get markTranscribed;

  /// No description provided for @markEndorsed.
  ///
  /// In en, this message translates to:
  /// **'endorsed'**
  String get markEndorsed;

  /// No description provided for @takeOutOfGroup.
  ///
  /// In en, this message translates to:
  /// **'Take out of this group'**
  String get takeOutOfGroup;

  /// No description provided for @pullOutcome.
  ///
  /// In en, this message translates to:
  /// **'{pulled} note(s) from {considered} source(s)'**
  String pullOutcome(int pulled, int considered);

  /// No description provided for @pullFailedPart.
  ///
  /// In en, this message translates to:
  /// **', {failed} failed'**
  String pullFailedPart(int failed);

  /// No description provided for @idsDropped.
  ///
  /// In en, this message translates to:
  /// **', {count} id(s) dropped'**
  String idsDropped(int count);

  /// No description provided for @allGrouped.
  ///
  /// In en, this message translates to:
  /// **'every note is already in a group'**
  String get allGrouped;

  /// No description provided for @organizeOutcome.
  ///
  /// In en, this message translates to:
  /// **'{created} group(s) over {grouped} note(s)'**
  String organizeOutcome(int created, int grouped);

  /// No description provided for @forgotSource.
  ///
  /// In en, this message translates to:
  /// **'forgot {source}, and its token with it'**
  String forgotSource(String source);

  /// No description provided for @devices.
  ///
  /// In en, this message translates to:
  /// **'Devices'**
  String get devices;

  /// No description provided for @grouping.
  ///
  /// In en, this message translates to:
  /// **'Grouping…'**
  String get grouping;

  /// No description provided for @groupNotes.
  ///
  /// In en, this message translates to:
  /// **'Group notes'**
  String get groupNotes;

  /// No description provided for @pulling.
  ///
  /// In en, this message translates to:
  /// **'Pulling…'**
  String get pulling;

  /// No description provided for @syncNowSources.
  ///
  /// In en, this message translates to:
  /// **'Sync now'**
  String get syncNowSources;

  /// No description provided for @sourcesLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not load the sources.'**
  String get sourcesLoadFailed;

  /// No description provided for @noSources.
  ///
  /// In en, this message translates to:
  /// **'No sources connected. A source somebody else owns — Jira or GitHub — is pulled by this server calling their API.'**
  String get noSources;

  /// No description provided for @asAccount.
  ///
  /// In en, this message translates to:
  /// **'as {account}'**
  String asAccount(String account);

  /// No description provided for @groupsWith.
  ///
  /// In en, this message translates to:
  /// **'groups notes with: {model}'**
  String groupsWith(String model);

  /// No description provided for @asksFor.
  ///
  /// In en, this message translates to:
  /// **'asks for: {query}'**
  String asksFor(String query);

  /// No description provided for @lastPulled.
  ///
  /// In en, this message translates to:
  /// **'last pulled {at}'**
  String lastPulled(String at);

  /// No description provided for @lastFailure.
  ///
  /// In en, this message translates to:
  /// **'last failure: {error}'**
  String lastFailure(String error);

  /// No description provided for @forgetModelKey.
  ///
  /// In en, this message translates to:
  /// **'Forget this model key'**
  String get forgetModelKey;

  /// No description provided for @forgetSource.
  ///
  /// In en, this message translates to:
  /// **'Forget this source'**
  String get forgetSource;

  /// No description provided for @connected.
  ///
  /// In en, this message translates to:
  /// **'connected'**
  String get connected;

  /// No description provided for @connectSource.
  ///
  /// In en, this message translates to:
  /// **'Connect a source'**
  String get connectSource;

  /// No description provided for @siteAddress.
  ///
  /// In en, this message translates to:
  /// **'Site address'**
  String get siteAddress;

  /// No description provided for @githubHostHelp.
  ///
  /// In en, this message translates to:
  /// **'Leave empty for github.com; an Enterprise host otherwise'**
  String get githubHostHelp;

  /// No description provided for @accountEmail.
  ///
  /// In en, this message translates to:
  /// **'Account email'**
  String get accountEmail;

  /// No description provided for @jiraEmailHelp.
  ///
  /// In en, this message translates to:
  /// **'Jira takes the email, not the username'**
  String get jiraEmailHelp;

  /// No description provided for @accessToken.
  ///
  /// In en, this message translates to:
  /// **'Access token'**
  String get accessToken;

  /// No description provided for @apiToken.
  ///
  /// In en, this message translates to:
  /// **'API token'**
  String get apiToken;

  /// No description provided for @sealedOnce.
  ///
  /// In en, this message translates to:
  /// **'Sent once and sealed on the server; never shown again'**
  String get sealedOnce;

  /// No description provided for @repository.
  ///
  /// In en, this message translates to:
  /// **'Repository'**
  String get repository;

  /// No description provided for @fileUnderProject.
  ///
  /// In en, this message translates to:
  /// **'File notes under project'**
  String get fileUnderProject;

  /// No description provided for @connecting.
  ///
  /// In en, this message translates to:
  /// **'Connecting…'**
  String get connecting;

  /// No description provided for @connect.
  ///
  /// In en, this message translates to:
  /// **'Connect'**
  String get connect;

  /// No description provided for @modelConnected.
  ///
  /// In en, this message translates to:
  /// **'model connected'**
  String get modelConnected;

  /// No description provided for @connectModel.
  ///
  /// In en, this message translates to:
  /// **'Connect a model'**
  String get connectModel;

  /// No description provided for @modelWarning.
  ///
  /// In en, this message translates to:
  /// **'With a model connected, pressing \"Group notes\" sends the text of the notes being grouped to this address. An agent connected over MCP can group notes without any of this.'**
  String get modelWarning;

  /// No description provided for @serverAddress.
  ///
  /// In en, this message translates to:
  /// **'Server address'**
  String get serverAddress;

  /// No description provided for @model.
  ///
  /// In en, this message translates to:
  /// **'Model'**
  String get model;

  /// No description provided for @apiKey.
  ///
  /// In en, this message translates to:
  /// **'API key'**
  String get apiKey;

  /// No description provided for @groupInProject.
  ///
  /// In en, this message translates to:
  /// **'Group notes in project'**
  String get groupInProject;

  /// No description provided for @connectModelButton.
  ///
  /// In en, this message translates to:
  /// **'Connect model'**
  String get connectModelButton;

  /// No description provided for @nameTheDevice.
  ///
  /// In en, this message translates to:
  /// **'Give it a name, so you can tell it from the others.'**
  String get nameTheDevice;

  /// No description provided for @tokenFor.
  ///
  /// In en, this message translates to:
  /// **'Token for {name}'**
  String tokenFor(String name);

  /// No description provided for @tokenShownOnce.
  ///
  /// In en, this message translates to:
  /// **'This is the only time it is shown. The server keeps a hash, so nothing can read it back — if it is lost, revoke it and make another.'**
  String get tokenShownOnce;

  /// No description provided for @copyAndClose.
  ///
  /// In en, this message translates to:
  /// **'Copy and close'**
  String get copyAndClose;

  /// No description provided for @close.
  ///
  /// In en, this message translates to:
  /// **'Close'**
  String get close;

  /// No description provided for @revokedNext.
  ///
  /// In en, this message translates to:
  /// **'{name} is refused from its next request'**
  String revokedNext(String name);

  /// No description provided for @devicesLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not load the devices.'**
  String get devicesLoadFailed;

  /// No description provided for @noAccounts.
  ///
  /// In en, this message translates to:
  /// **'Evomem has no accounts. A token is how a device says it is yours, and having one each is what makes losing a phone cost a phone.'**
  String get noAccounts;

  /// No description provided for @addDevice.
  ///
  /// In en, this message translates to:
  /// **'Add a device'**
  String get addDevice;

  /// No description provided for @deviceNameHint.
  ///
  /// In en, this message translates to:
  /// **'phone, browser, shortcut'**
  String get deviceNameHint;

  /// No description provided for @making.
  ///
  /// In en, this message translates to:
  /// **'Making…'**
  String get making;

  /// No description provided for @makeToken.
  ///
  /// In en, this message translates to:
  /// **'Make a token'**
  String get makeToken;

  /// No description provided for @revokedOn.
  ///
  /// In en, this message translates to:
  /// **'revoked {day}'**
  String revokedOn(String day);

  /// No description provided for @lastUsedOn.
  ///
  /// In en, this message translates to:
  /// **'last used {day}'**
  String lastUsedOn(String day);

  /// No description provided for @neverUsed.
  ///
  /// In en, this message translates to:
  /// **'never used'**
  String get neverUsed;

  /// No description provided for @revoke.
  ///
  /// In en, this message translates to:
  /// **'Revoke'**
  String get revoke;

  /// No description provided for @settingsSaved.
  ///
  /// In en, this message translates to:
  /// **'Settings saved'**
  String get settingsSaved;

  /// No description provided for @enterServerFirst.
  ///
  /// In en, this message translates to:
  /// **'Please enter server URL and API token first'**
  String get enterServerFirst;

  /// No description provided for @connectionOk.
  ///
  /// In en, this message translates to:
  /// **'Connection successful!'**
  String get connectionOk;

  /// No description provided for @connectionFailed.
  ///
  /// In en, this message translates to:
  /// **'Connection failed: {status}'**
  String connectionFailed(int status);

  /// No description provided for @connectionError.
  ///
  /// In en, this message translates to:
  /// **'Connection error: {error}'**
  String connectionError(String error);

  /// No description provided for @apiConfiguration.
  ///
  /// In en, this message translates to:
  /// **'API Configuration'**
  String get apiConfiguration;

  /// No description provided for @serverUrlLabel.
  ///
  /// In en, this message translates to:
  /// **'Server URL (e.g., http://192.168.1.100:8765)'**
  String get serverUrlLabel;

  /// No description provided for @apiTokenLabel.
  ///
  /// In en, this message translates to:
  /// **'API Token (Bearer)'**
  String get apiTokenLabel;

  /// No description provided for @apiTokenHint.
  ///
  /// In en, this message translates to:
  /// **'Enter your bearer token'**
  String get apiTokenHint;

  /// No description provided for @saveSettings.
  ///
  /// In en, this message translates to:
  /// **'Save Settings'**
  String get saveSettings;

  /// No description provided for @testing.
  ///
  /// In en, this message translates to:
  /// **'Testing...'**
  String get testing;

  /// No description provided for @testConnection.
  ///
  /// In en, this message translates to:
  /// **'Test Connection'**
  String get testConnection;

  /// No description provided for @syncConfiguration.
  ///
  /// In en, this message translates to:
  /// **'Sync Configuration'**
  String get syncConfiguration;

  /// No description provided for @status.
  ///
  /// In en, this message translates to:
  /// **'Status'**
  String get status;

  /// No description provided for @configured.
  ///
  /// In en, this message translates to:
  /// **'Configured'**
  String get configured;

  /// No description provided for @notConfigured.
  ///
  /// In en, this message translates to:
  /// **'Not configured'**
  String get notConfigured;

  /// No description provided for @server.
  ///
  /// In en, this message translates to:
  /// **'Server'**
  String get server;

  /// No description provided for @batchSize.
  ///
  /// In en, this message translates to:
  /// **'Batch Size'**
  String get batchSize;

  /// No description provided for @batchNotes.
  ///
  /// In en, this message translates to:
  /// **'{count} notes'**
  String batchNotes(int count);

  /// No description provided for @timeout.
  ///
  /// In en, this message translates to:
  /// **'Timeout'**
  String get timeout;

  /// No description provided for @localStorage.
  ///
  /// In en, this message translates to:
  /// **'Local Storage'**
  String get localStorage;

  /// No description provided for @databasePath.
  ///
  /// In en, this message translates to:
  /// **'Database Path'**
  String get databasePath;

  /// No description provided for @clearAllLocal.
  ///
  /// In en, this message translates to:
  /// **'Clear All Local Data'**
  String get clearAllLocal;

  /// No description provided for @about.
  ///
  /// In en, this message translates to:
  /// **'About'**
  String get about;

  /// No description provided for @version.
  ///
  /// In en, this message translates to:
  /// **'Version'**
  String get version;

  /// No description provided for @openSource.
  ///
  /// In en, this message translates to:
  /// **'Open Source'**
  String get openSource;

  /// No description provided for @licence.
  ///
  /// In en, this message translates to:
  /// **'Apache-2.0 License'**
  String get licence;

  /// No description provided for @databaseInfo.
  ///
  /// In en, this message translates to:
  /// **'Database Info'**
  String get databaseInfo;

  /// No description provided for @dbPath.
  ///
  /// In en, this message translates to:
  /// **'Path: {path}'**
  String dbPath(String path);

  /// No description provided for @dbType.
  ///
  /// In en, this message translates to:
  /// **'Type: SQLite (sqflite)'**
  String get dbType;

  /// No description provided for @dbSchema.
  ///
  /// In en, this message translates to:
  /// **'Schema: Compatible with Evomem Go backend'**
  String get dbSchema;

  /// No description provided for @ok.
  ///
  /// In en, this message translates to:
  /// **'OK'**
  String get ok;

  /// No description provided for @clearAllQ.
  ///
  /// In en, this message translates to:
  /// **'Clear All Data?'**
  String get clearAllQ;

  /// No description provided for @clearAllBody.
  ///
  /// In en, this message translates to:
  /// **'This will delete all local notes and settings. This cannot be undone.'**
  String get clearAllBody;

  /// No description provided for @allCleared.
  ///
  /// In en, this message translates to:
  /// **'All local data cleared'**
  String get allCleared;

  /// No description provided for @syncNotConfigured.
  ///
  /// In en, this message translates to:
  /// **'Sync not configured. Set server URL and API token in Settings.'**
  String get syncNotConfigured;

  /// No description provided for @syncedCame.
  ///
  /// In en, this message translates to:
  /// **'Synced — {notes} note(s) and {deletions} deletion(s) came from the server'**
  String syncedCame(int notes, int deletions);

  /// No description provided for @unknownError.
  ///
  /// In en, this message translates to:
  /// **'Unknown error'**
  String get unknownError;

  /// No description provided for @lastSyncedLabel.
  ///
  /// In en, this message translates to:
  /// **'Last synced'**
  String get lastSyncedLabel;

  /// No description provided for @never.
  ///
  /// In en, this message translates to:
  /// **'Never'**
  String get never;

  /// No description provided for @pendingChanges.
  ///
  /// In en, this message translates to:
  /// **'Pending Changes'**
  String get pendingChanges;

  /// No description provided for @pendingCounts.
  ///
  /// In en, this message translates to:
  /// **'{notes} notes, {deletions} deletions'**
  String pendingCounts(int notes, int deletions);

  /// No description provided for @error.
  ///
  /// In en, this message translates to:
  /// **'Error'**
  String get error;

  /// No description provided for @idle.
  ///
  /// In en, this message translates to:
  /// **'Idle'**
  String get idle;

  /// No description provided for @syncConfigureHint.
  ///
  /// In en, this message translates to:
  /// **'Configure the Evomem server URL and API token in Settings to enable cloud synchronization.'**
  String get syncConfigureHint;

  /// No description provided for @syncExplained.
  ///
  /// In en, this message translates to:
  /// **'Sync goes both ways. What this device wrote is sent up; what the server has that this device does not — including notes somebody deleted elsewhere — comes back down. A note is still written on a device, not on the server. Archived notes (older than 6 months) are thinned locally but kept in the cloud.'**
  String get syncExplained;
}

class _AppLocalizationsDelegate
    extends LocalizationsDelegate<AppLocalizations> {
  const _AppLocalizationsDelegate();

  @override
  Future<AppLocalizations> load(Locale locale) {
    return SynchronousFuture<AppLocalizations>(lookupAppLocalizations(locale));
  }

  @override
  bool isSupported(Locale locale) =>
      <String>['en', 'tr'].contains(locale.languageCode);

  @override
  bool shouldReload(_AppLocalizationsDelegate old) => false;
}

AppLocalizations lookupAppLocalizations(Locale locale) {
  // Lookup logic when only language code is specified.
  switch (locale.languageCode) {
    case 'en':
      return AppLocalizationsEn();
    case 'tr':
      return AppLocalizationsTr();
  }

  throw FlutterError(
    'AppLocalizations.delegate failed to load unsupported locale "$locale". This is likely '
    'an issue with the localizations generation tool. Please file an issue '
    'on GitHub with a reproducible sample app and the gen-l10n configuration '
    'that was used.',
  );
}

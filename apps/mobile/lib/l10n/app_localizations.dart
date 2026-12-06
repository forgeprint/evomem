import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:intl/intl.dart' as intl;

import 'app_localizations_en.dart';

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
  static const List<Locale> supportedLocales = <Locale>[Locale('en')];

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
      <String>['en'].contains(locale.languageCode);

  @override
  bool shouldReload(_AppLocalizationsDelegate old) => false;
}

AppLocalizations lookupAppLocalizations(Locale locale) {
  // Lookup logic when only language code is specified.
  switch (locale.languageCode) {
    case 'en':
      return AppLocalizationsEn();
  }

  throw FlutterError(
    'AppLocalizations.delegate failed to load unsupported locale "$locale". This is likely '
    'an issue with the localizations generation tool. Please file an issue '
    'on GitHub with a reproducible sample app and the gen-l10n configuration '
    'that was used.',
  );
}

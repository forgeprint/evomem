import 'package:evomem_mobile/l10n/app_localizations.dart';
import 'package:flutter/widgets.dart';

/// The strings for the locale this context is in.
extension Strings on BuildContext {
  /// What `AppLocalizations.of(this)` returns, shorter.
  AppLocalizations get l10n => AppLocalizations.of(this);
}

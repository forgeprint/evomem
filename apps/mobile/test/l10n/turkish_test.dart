import 'dart:convert';
import 'dart:io';

import 'package:evomem_mobile/l10n/app_localizations.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

Map<String, dynamic> _arb(String name) =>
    json.decode(File('lib/l10n/$name').readAsStringSync())
        as Map<String, dynamic>;

void main() {
  test('every English string has a Turkish one', () {
    final en = _arb('app_en.arb').keys.where((k) => !k.startsWith('@'));
    final tr = _arb('app_tr.arb');
    final missing = en.where((k) => !tr.containsKey(k)).toList();
    expect(missing, isEmpty, reason: 'untranslated: $missing');
  });

  test('a Turkish phone is spoken to in Turkish', () {
    expect(AppLocalizations.supportedLocales, contains(const Locale('tr')));
    final tr = lookupAppLocalizations(const Locale('tr'));
    expect(tr.cancel, 'Vazgeç');
    expect(tr.noteTooLong(4000), contains('4000'));
    expect(tr.syncFailed('timeout'), contains('timeout'));
  });
}

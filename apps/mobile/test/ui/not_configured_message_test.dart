import 'package:evomem_mobile/l10n/app_localizations.dart';
import 'package:evomem_mobile/src/clusters/cluster_service.dart';
import 'package:evomem_mobile/src/ui/clusters_screen.dart';
import 'package:flutter/foundation.dart' show kIsWeb;
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

/// What [explainClusterProblem] says for [problem], in [locale].
Future<String> explain(
  WidgetTester tester,
  ClusterProblem problem, {
  Locale locale = const Locale('en'),
}) async {
  late String text;
  await tester.pumpWidget(
    MaterialApp(
      locale: locale,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      home: Builder(
        builder: (context) {
          text = explainClusterProblem(context, problem);
          return const SizedBox.shrink();
        },
      ),
    ),
  );
  return text;
}

void main() {
  testWidgets('an unconfigured screen says where to set it', (tester) async {
    final text = await explain(tester, ClusterProblem.notConfigured);
    expect(text, contains('Settings'));
  });

  // The half-hour this sentence saves: flutter_secure_storage on the web is
  // localStorage, which belongs to the origin. Settings saved at localhost
  // are invisible at 127.0.0.1, and the app looks as though it was never
  // configured.
  testWidgets('in a browser it warns about the address bar', (tester) async {
    final text = await explain(tester, ClusterProblem.notConfigured);
    if (kIsWeb) {
      expect(text, contains('address bar'));
    } else {
      expect(text, isNot(contains('address bar')));
    }
  });

  testWidgets('every problem explains itself, in both languages', (
    tester,
  ) async {
    for (final problem in ClusterProblem.values) {
      expect(await explain(tester, problem), isNotEmpty);
      expect(
        await explain(tester, problem, locale: const Locale('tr')),
        isNotEmpty,
      );
    }
  });

  testWidgets('a Turkish phone is told in Turkish', (tester) async {
    final text = await explain(
      tester,
      ClusterProblem.notConfigured,
      locale: const Locale('tr'),
    );
    expect(text, contains('Ayarlar'));
  });
}

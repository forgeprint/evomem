import 'dart:convert';

import 'package:evomem_mobile/src/app.dart';
import 'package:evomem_mobile/src/clusters/cluster_cache.dart';
import 'package:evomem_mobile/src/clusters/cluster_providers.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import '../app_harness.dart';
import '../sqflite_test_setup.dart' as sqflite_setup;

/// A server with one of everything, so each screen has rows to check.
final _server = MockClient((request) async {
  final body = switch (request.url.path) {
    '/connections' => {
      'connections': [
        {
          'id': 'c1',
          'source_type': 'jira',
          'project_id': 'default',
          'base_url': 'https://you.atlassian.net',
          'account': 'you@example.com',
          'query': 'project = EVO',
        },
      ],
    },
    '/tokens' => {
      'tokens': [
        {'id': 't1', 'name': 'phone', 'prefix': 'abcd'},
      ],
    },
    '/clusters' => {
      'clusters': [
        {'id': 'g1', 'project_id': 'default', 'name': 'Deployment', 'size': 1},
      ],
    },
    '/clusters/g1' => {
      'cluster': {'id': 'g1', 'project_id': 'default', 'name': 'Deployment'},
      'notes': [
        {
          'id': 'n1',
          'project_id': 'default',
          'content': 'the tunnel has to be up',
          'source_type': 'jira',
          'created_at': '2026-12-01T10:00:00Z',
          'updated_at': '2026-12-01T10:00:00Z',
          'metadata': {'tainted': true},
        },
      ],
    },
    _ => <String, Object?>{},
  };
  return http.Response(json.encode(body), 200);
});

Future<void> pumpAt(WidgetTester tester, String location) async {
  await tester.pumpWidget(
    ProviderScope(
      key: UniqueKey(),
      overrides: [
        serverSettingsProvider.overrideWith(
          (ref) async => (url: 'http://server', token: 'tok'),
        ),
        httpClientProvider.overrideWithValue(_server),
        clusterCacheProvider.overrideWithValue(MemoryClusterCache()),
      ],
      child: EvomemApp(initialLocation: location),
    ),
  );
  await tester.pumpAndSettle();
}

/// The four checks a widget test can make: every tappable node has a label a
/// screen reader can read out, is at least 48 by 48 (Android) and 44 by 44
/// (iOS), and text has enough contrast against what is behind it.
Future<void> meetsTheGuidelines(WidgetTester tester) async {
  await expectLater(tester, meetsGuideline(labeledTapTargetGuideline));
  await expectLater(tester, meetsGuideline(androidTapTargetGuideline));
  await expectLater(tester, meetsGuideline(iOSTapTargetGuideline));
  await expectLater(tester, meetsGuideline(textContrastGuideline));
}

void main() {
  sqflite_setup.setupSqfliteFfi();
  // Settings reads the keychain itself, not through a provider.
  setUp(
    () => FlutterSecureStorage.setMockInitialValues({
      'evomem_server_url': 'http://server',
    }),
  );

  // The list and the proposals have their own, beside their other tests.
  // Each with what must be on screen first, so a screen that fell back to
  // its empty or error state cannot pass with nothing in it to check.
  for (final (location, shows) in [
    ('/settings', 'http://server'),
    ('/sync', 'Sync Status'),
    ('/sources', 'you@example.com'),
    ('/devices', 'phone'),
    ('/log', 'Log'),
    ('/clusters', 'Deployment'),
    ('/clusters/g1', 'the tunnel has to be up'),
    ('/nowhere', 'does not exist'),
  ]) {
    testWidgets('$location meets the accessibility guidelines', (tester) async {
      final handle = tester.ensureSemantics();
      await tester.binding.setSurfaceSize(const Size(800, 2400));
      addTearDown(() => tester.binding.setSurfaceSize(null));
      await pumpAt(tester, location);
      expect(find.textContaining(shows), findsWidgets);
      await meetsTheGuidelines(tester);
      handle.dispose();
    });
  }

  testWidgets('a note meets the accessibility guidelines', (tester) async {
    final handle = tester.ensureSemantics();
    await pumpApp(tester);
    await addNote(tester, 'buy milk');
    await tester.tap(find.text('buy milk'));
    await tester.pumpAndSettle();
    expect(find.byTooltip('Edit'), findsOneWidget);
    await meetsTheGuidelines(tester);
    handle.dispose();
  });
}

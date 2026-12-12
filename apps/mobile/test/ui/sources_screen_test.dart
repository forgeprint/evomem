import 'dart:convert';

import 'package:evomem_mobile/src/app.dart';
import 'package:evomem_mobile/src/clusters/cluster_providers.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import '../sqflite_test_setup.dart' as sqflite_setup;

void main() {
  sqflite_setup.setupSqfliteFfi();

  testWidgets('connects a GitHub repository through api.github.com', (
    tester,
  ) async {
    final posted = <Map<String, dynamic>>[];
    final client = MockClient((request) async {
      if (request.method == 'POST' && request.url.path == '/connections') {
        posted.add(json.decode(request.body) as Map<String, dynamic>);
        return http.Response('{"connection":{"id":"c1"}}', 201);
      }
      return http.Response('{"connections":[]}', 200);
    });

    await tester.binding.setSurfaceSize(const Size(800, 2400));
    addTearDown(() => tester.binding.setSurfaceSize(null));
    await tester.pumpWidget(
      ProviderScope(
        overrides: [
          serverSettingsProvider.overrideWith(
            (ref) async => (url: 'http://server', token: 'tok'),
          ),
          httpClientProvider.overrideWithValue(client),
        ],
        child: const EvomemApp(initialLocation: '/sources'),
      ),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.text('GitHub'));
    await tester.pumpAndSettle();
    expect(find.text('Account email'), findsNothing);

    await tester.enterText(
      find.widgetWithText(TextField, 'Repository'),
      'forgeprint/evomem',
    );
    await tester.enterText(
      find.widgetWithText(TextField, 'Access token'),
      'gh-token',
    );
    await tester.tap(find.widgetWithText(FilledButton, 'Connect'));
    await tester.pumpAndSettle();

    expect(posted, hasLength(1));
    expect(posted.single['source_type'], 'github');
    expect(posted.single['base_url'], 'https://api.github.com');
    expect(posted.single['query'], 'forgeprint/evomem');
    expect(posted.single['secret'], 'gh-token');
  });
}

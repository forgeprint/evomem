import 'dart:convert';
import 'dart:io';

import 'package:evomem_mobile/src/app.dart';
import 'package:evomem_mobile/src/clusters/cluster_cache.dart';
import 'package:evomem_mobile/src/clusters/cluster_providers.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import '../sqflite_test_setup.dart' as sqflite_setup;

/// A server that answers once, then is out of reach.
class GoesAway {
  bool up = true;

  late final http.Client client = MockClient((request) async {
    if (!up) throw const SocketException('no route to host');
    if (request.url.path == '/clusters') {
      return http.Response(
        json.encode({
          'clusters': [
            {'id': 'c1', 'project_id': 'default', 'name': 'Deployment'},
          ],
        }),
        200,
      );
    }
    return http.Response(
      json.encode({
        'cluster': {'id': 'c1', 'project_id': 'default', 'name': 'Deployment'},
        'notes': [
          {
            'id': 'n1',
            'project_id': 'default',
            'content': 'the tunnel has to be up',
            'source_type': 'manual',
            'created_at': '2026-12-01T10:00:00Z',
            'updated_at': '2026-12-01T10:00:00Z',
          },
        ],
      }),
      200,
    );
  });
}

Future<void> pumpAt(
  WidgetTester tester,
  String location,
  GoesAway server,
  ClusterCache cache,
) async {
  await tester.pumpWidget(
    // A scope of its own each time: an app opened again, not the same one
    // with its answers still held.
    ProviderScope(
      key: UniqueKey(),
      overrides: [
        serverSettingsProvider.overrideWith(
          (ref) async => (url: 'http://server', token: 'tok'),
        ),
        httpClientProvider.overrideWithValue(server.client),
        clusterCacheProvider.overrideWithValue(cache),
      ],
      child: EvomemApp(initialLocation: location),
    ),
  );
  await tester.pumpAndSettle();
}

void main() {
  sqflite_setup.setupSqfliteFfi();

  testWidgets('with no signal the groups are shown as they were, marked', (
    tester,
  ) async {
    final server = GoesAway();
    final cache = MemoryClusterCache();
    await pumpAt(tester, '/clusters', server, cache);
    expect(find.text('Deployment'), findsOneWidget);
    expect(find.textContaining('Offline'), findsNothing);

    server.up = false;
    await pumpAt(tester, '/clusters/c1', GoesAway(), cache);
    await pumpAt(tester, '/clusters', server, cache);
    expect(find.text('Deployment'), findsOneWidget);
    expect(find.textContaining('Offline'), findsOneWidget);
  });

  testWidgets('a kept group can be read but not changed', (tester) async {
    final cache = MemoryClusterCache();
    await pumpAt(tester, '/clusters/c1', GoesAway(), cache);
    expect(find.text('the tunnel has to be up'), findsOneWidget);

    await pumpAt(tester, '/clusters/c1', GoesAway()..up = false, cache);
    expect(find.text('the tunnel has to be up'), findsOneWidget);
    expect(find.textContaining('Offline'), findsOneWidget);

    IconButton button(String tooltip) => tester.widget<IconButton>(
      find.widgetWithIcon(
        IconButton,
        {
          'Rename': Icons.edit_outlined,
          'Delete this group': Icons.delete_outline,
          'Take out of this group': Icons.playlist_remove,
        }[tooltip]!,
      ),
    );
    expect(button('Rename').onPressed, isNull);
    expect(button('Delete this group').onPressed, isNull);
    expect(button('Take out of this group').onPressed, isNull);
  });
}

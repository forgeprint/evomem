import 'dart:convert';

import 'package:evomem_mobile/src/app.dart';
import 'package:evomem_mobile/src/clusters/cluster_providers.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import '../sqflite_test_setup.dart' as sqflite_setup;

/// A server with a queue that empties as proposals are decided.
class FakeQueue {
  new(this.proposals);

  final List<Map<String, Object?>> proposals;
  final List<String> seen = [];

  late final http.Client client = MockClient((request) async {
    seen.add('${request.method} ${request.url.path}');
    final path = request.url.path;
    if (request.method == 'GET' && path == '/proposals') {
      return http.Response(json.encode({'proposals': proposals}), 200);
    }
    final decided = RegExp(r'^/proposals/([^/]+)/(accept|reject)$');
    final match = decided.firstMatch(path);
    if (request.method == 'POST' && match != null) {
      proposals.removeWhere((p) => p['id'] == match.group(1));
      return match.group(2) == 'accept'
          ? http.Response('{"note":{"id":"n1"}}', 200)
          : http.Response('', 204);
    }
    return http.Response('not found', 404);
  });
}

Map<String, Object?> proposal(
  String id,
  String content, {
  bool tainted = false,
}) => {
  'id': id,
  'project_id': 'evomem',
  'content': content,
  'reason': 'worth keeping',
  'proposed_by': 'claude 1',
  'proposed_at': '2026-12-06T10:00:00Z',
  'status': 'pending',
  'tainted': tainted,
};

Future<void> pumpProposals(
  WidgetTester tester,
  http.Client client, {
  String url = 'http://server',
}) async {
  await tester.pumpWidget(
    ProviderScope(
      overrides: [
        serverSettingsProvider.overrideWith(
          (ref) async => (url: url, token: url.isEmpty ? '' : 'tok'),
        ),
        httpClientProvider.overrideWithValue(client),
      ],
      child: const EvomemApp(initialLocation: '/proposals'),
    ),
  );
  await tester.pumpAndSettle();
}

void main() {
  sqflite_setup.setupSqfliteFfi();

  testWidgets('shows what the agent said, and its tainted claim', (
    tester,
  ) async {
    final server = FakeQueue([
      proposal('p1', 'from a web page', tainted: true),
      proposal('p2', 'from the project'),
    ]);
    await pumpProposals(tester, server.client);

    expect(find.text('from a web page'), findsOneWidget);
    expect(find.text('from the project'), findsOneWidget);
    expect(find.textContaining('worth keeping'), findsNWidgets(2));
    expect(find.textContaining('claude 1'), findsNWidgets(2));
    // The claim is said where the person deciding will read it.
    expect(find.textContaining('outside the project'), findsOneWidget);
  });

  testWidgets('accepting sends it and takes it off the list', (tester) async {
    final server = FakeQueue([proposal('p1', 'keep this')]);
    await pumpProposals(tester, server.client);

    await tester.tap(find.widgetWithText(FilledButton, 'Accept'));
    await tester.pumpAndSettle();

    expect(server.seen, contains('POST /proposals/p1/accept'));
    expect(find.text('keep this'), findsNothing);
  });

  testWidgets('rejecting sends it and takes it off the list', (tester) async {
    final server = FakeQueue([proposal('p1', 'not this')]);
    await pumpProposals(tester, server.client);

    await tester.tap(find.widgetWithText(OutlinedButton, 'Reject'));
    await tester.pumpAndSettle();

    expect(server.seen, contains('POST /proposals/p1/reject'));
    expect(find.text('not this'), findsNothing);
  });

  testWidgets('an empty queue says so', (tester) async {
    await pumpProposals(tester, FakeQueue([]).client);
    expect(find.textContaining('Nothing is waiting'), findsOneWidget);
  });

  testWidgets('with no server set it asks nothing and says why', (
    tester,
  ) async {
    final server = FakeQueue([proposal('p1', 'unseen')]);
    await pumpProposals(tester, server.client, url: '');
    expect(server.seen, isEmpty);
    expect(find.text('unseen'), findsNothing);
  });

  testWidgets('meets the accessibility guidelines a test can check', (
    tester,
  ) async {
    final handle = tester.ensureSemantics();
    await pumpProposals(
      tester,
      FakeQueue([proposal('p1', 'keep this', tainted: true)]).client,
    );

    await expectLater(tester, meetsGuideline(labeledTapTargetGuideline));
    await expectLater(tester, meetsGuideline(androidTapTargetGuideline));
    await expectLater(tester, meetsGuideline(iOSTapTargetGuideline));
    await expectLater(tester, meetsGuideline(textContrastGuideline));
    handle.dispose();
  });
}

import 'dart:convert';
import 'dart:io';

import 'package:evomem_mobile/src/clusters/cluster_cache.dart';
import 'package:evomem_mobile/src/clusters/cluster_service.dart';
import 'package:evomem_mobile/src/storage/database.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import '../sqflite_test_setup.dart' as sqflite_setup;

const Map<String, Object?> _list = {
  'clusters': [
    {'id': 'c1', 'project_id': 'evomem', 'name': 'Deployment', 'size': 2},
  ],
};

const Map<String, Object?> _detail = {
  'cluster': {'id': 'c1', 'project_id': 'evomem', 'name': 'Deployment'},
  'notes': [
    {
      'id': 'n1',
      'project_id': 'evomem',
      'content': 'the tunnel has to be up',
      'source_type': 'manual',
      'created_at': '2026-12-01T10:00:00Z',
      'updated_at': '2026-12-01T10:00:00Z',
    },
  ],
};

/// A server that answers until it is switched off, then cannot be reached.
class Flaky {
  bool up = true;
  int status = 200;
  Map<String, Object?> detail = _detail;

  late final http.Client client = MockClient((request) async {
    if (!up) throw const SocketException('no route to host');
    if (status != 200) return http.Response('no', status);
    final path = request.url.path;
    if (request.method == 'PUT') {
      detail = {
        'cluster': {'id': 'c1', 'project_id': 'evomem', 'name': 'Renamed'},
        'notes': <Object>[],
      };
      return http.Response(json.encode(detail), 200);
    }
    if (path == '/clusters') return http.Response(json.encode(_list), 200);
    return http.Response(json.encode(detail), 200);
  });
}

ClusterService serviceOver(
  Flaky server,
  ClusterCache cache, {
  String url = 'http://server',
  DateTime? now,
}) => ClusterService(
  serverUrl: url,
  apiToken: 'tok',
  client: server.client,
  cache: cache,
  clock: () => now ?? DateTime.utc(2026, 12, 12, 9, 30),
);

void main() {
  group('a copy for when the server cannot be reached (ADR-0049)', () {
    test('answers from the server while it is up, and says so', () async {
      final server = Flaky();
      final fetched = await serviceOver(
        server,
        MemoryClusterCache(),
      ).listKept(projectId: 'evomem');
      expect(fetched.value.single.name, 'Deployment');
      expect(fetched.savedAt, isNull);
    });

    test('answers from the copy, with its age, once it is not', () async {
      final server = Flaky();
      final cache = MemoryClusterCache();
      await serviceOver(server, cache).listKept(projectId: 'evomem');
      await serviceOver(server, cache).getKept('c1');

      server.up = false;
      final later = DateTime.utc(2026, 12, 13);
      final list = await serviceOver(
        server,
        cache,
        now: later,
      ).listKept(projectId: 'evomem');
      expect(list.value.single.name, 'Deployment');
      expect(list.savedAt, DateTime.utc(2026, 12, 12, 9, 30));

      final detail = await serviceOver(server, cache, now: later).getKept('c1');
      expect(detail.value.notes.single.content, 'the tunnel has to be up');
      expect(detail.savedAt, isNotNull);
    });

    test(
      'a server that answers with a refusal is not hidden by a copy',
      () async {
        final server = Flaky();
        final cache = MemoryClusterCache();
        await serviceOver(server, cache).listKept(projectId: 'evomem');

        server.status = 401;
        await expectLater(
          serviceOver(server, cache).listKept(projectId: 'evomem'),
          throwsA(isA<ClusterFailure>()),
        );
      },
    );

    test('nothing kept means the failure stands', () async {
      final server = Flaky()..up = false;
      await expectLater(
        serviceOver(server, MemoryClusterCache()).listKept(projectId: 'evomem'),
        throwsA(
          isA<ClusterFailure>().having(
            (f) => f.problem,
            'problem',
            ClusterProblem.unreachable,
          ),
        ),
      );
    });

    test('a copy belongs to its server and its project', () async {
      final server = Flaky();
      final cache = MemoryClusterCache();
      await serviceOver(server, cache).listKept(projectId: 'evomem');

      server.up = false;
      await expectLater(
        serviceOver(
          server,
          cache,
          url: 'http://another',
        ).listKept(projectId: 'evomem'),
        throwsA(isA<ClusterFailure>()),
      );
      await expectLater(
        serviceOver(server, cache).listKept(projectId: 'other'),
        throwsA(isA<ClusterFailure>()),
      );
    });

    test('an edit replaces the copy, and a delete forgets it', () async {
      final server = Flaky();
      final cache = MemoryClusterCache();
      final service = serviceOver(server, cache);
      await service.getKept('c1');
      await service.edit('c1', name: 'Renamed');

      server.up = false;
      final kept = await service.getKept('c1');
      expect(kept.value.cluster.name, 'Renamed');

      server.up = true;
      await service.delete('c1');
      server.up = false;
      await expectLater(service.getKept('c1'), throwsA(isA<ClusterFailure>()));
    });
  });

  group('the copy on disk', () {
    sqflite_setup.setupSqfliteFfi();

    test('survives the connection closing', () async {
      final cache = SqliteClusterCache();
      final at = DateTime.utc(2026, 12, 12, 9, 30);
      await cache.put('k', '{"a":1}', at);
      await DatabaseHelper.instance.close();

      final kept = await SqliteClusterCache().read('k');
      expect(kept!.body, '{"a":1}');
      expect(kept.savedAt, at);

      await cache.put('k', '{"a":2}', at);
      expect((await cache.read('k'))!.body, '{"a":2}');
      await cache.forget('k');
      expect(await cache.read('k'), isNull);
    });
  });
}

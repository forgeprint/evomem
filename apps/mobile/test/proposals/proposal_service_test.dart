import 'dart:convert';

import 'package:evomem_mobile/src/clusters/cluster_service.dart';
import 'package:evomem_mobile/src/proposals/proposal.dart';
import 'package:evomem_mobile/src/proposals/proposal_service.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

final String waiting = json.encode({
  'proposals': [
    {
      'id': '01M95KME32K0Q36CJ9C0GYYR7F',
      'project_id': 'evomem',
      'content': 'the writer pool has one connection',
      'reason': 'so the next session does not look again',
      'proposed_by': 'claude-code 2.1',
      'proposed_at': '2026-12-06T10:00:00Z',
      'status': 'pending',
      'tainted': true,
    },
    {'id': ''},
  ],
});

ProposalService serviceWith(
  List<String> seen,
  Future<http.Response> Function(http.Request) answer,
) => ProposalService(
  serverUrl: 'http://server',
  apiToken: 'tok',
  client: MockClient((request) {
    seen.add('${request.method} ${request.url.path}');
    return answer(request);
  }),
);

void main() {
  test('the queue carries what a person decides on', () async {
    final seen = <String>[];
    final list = await serviceWith(
      seen,
      (_) async => http.Response(waiting, 200),
    ).pending();

    expect(seen, ['GET /proposals']);
    // The row with no id is one this version cannot act on, so it is left
    // out rather than shown with buttons that would fail.
    expect(list, hasLength(1));
    final p = list.single;
    expect(p.content, 'the writer pool has one connection');
    expect(p.reason, 'so the next session does not look again');
    expect(p.proposedBy, 'claude-code 2.1');
    expect(p.tainted, isTrue);
    expect(p.projectId, 'evomem');
  });

  test('accepting and rejecting go to their own paths', () async {
    final seen = <String>[];
    final service = serviceWith(seen, (request) async {
      return request.url.path.endsWith('/accept')
          ? http.Response('{"note":{"id":"n1"}}', 200)
          : http.Response('', 204);
    });

    await service.accept('p1');
    await service.reject('p2');

    expect(seen, ['POST /proposals/p1/accept', 'POST /proposals/p2/reject']);
  });

  test(
    'a decision taken elsewhere first is said in the server words',
    () async {
      final service = serviceWith(
        [],
        (_) async => http.Response('this proposal was already decided\n', 409),
      );
      await expectLater(
        service.accept('p1'),
        throwsA(
          isA<ClusterFailure>().having(
            (f) => f.detail,
            'detail',
            'this proposal was already decided',
          ),
        ),
      );
    },
  );

  test('with no server set nothing is sent', () async {
    final seen = <String>[];
    final service = ProposalService(
      serverUrl: '',
      apiToken: '',
      client: MockClient((request) async {
        seen.add(request.url.path);
        return http.Response('{}', 200);
      }),
    );
    await expectLater(service.pending(), throwsA(isA<ClusterFailure>()));
    expect(seen, isEmpty);
  });

  test('a proposal the server sent in an unknown shape is not read', () {
    expect(Proposal.fromJson('nonsense'), isNull);
    expect(Proposal.fromJson(<String, dynamic>{'id': 'x'}), isNull);
  });
}

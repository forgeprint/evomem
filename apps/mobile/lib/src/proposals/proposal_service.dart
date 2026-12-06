import 'dart:convert';

import 'package:evomem_mobile/src/clusters/cluster_service.dart'
    show ClusterFailure, ClusterProblem;
import 'package:evomem_mobile/src/http/utf8_body.dart';
import 'package:evomem_mobile/src/proposals/proposal.dart';
import 'package:http/http.dart' as http;

/// Reads the review queue and decides what is in it (ADR-0042).
class ProposalService {
  /// Talks to [serverUrl] with [apiToken].
  const new({
    required this.serverUrl,
    required this.apiToken,
    required this.client,
    this.timeout = const Duration(seconds: 20),
  });

  /// Where the server is.
  final String serverUrl;

  /// The bearer token the queue is behind. Its name is what the server
  /// records as having accepted.
  final String apiToken;

  /// The client to send with.
  final http.Client client;

  /// How long a request may take.
  final Duration timeout;

  /// Whether there is anything to ask.
  bool get isConfigured => serverUrl.isNotEmpty && apiToken.isNotEmpty;

  /// What is waiting for a decision.
  Future<List<Proposal>> pending() async {
    final body = await _send('GET', '/proposals');
    final raw = body['proposals'];
    if (raw is! List) {
      throw const ClusterFailure(
        ClusterProblem.unreadable,
        'no proposals array',
      );
    }
    return raw.map(Proposal.fromJson).whereType<Proposal>().toList();
  }

  /// Makes it a note.
  Future<void> accept(String id) =>
      _send('POST', '/proposals/${Uri.encodeComponent(id)}/accept');

  /// Turns it down. The server keeps the record.
  Future<void> reject(String id) =>
      _send('POST', '/proposals/${Uri.encodeComponent(id)}/reject');

  Future<Map<String, dynamic>> _send(String method, String path) async {
    if (!isConfigured) {
      throw const ClusterFailure(ClusterProblem.notConfigured);
    }

    final request = http.Request(method, Uri.parse('$serverUrl$path'))
      ..headers['Authorization'] = 'Bearer $apiToken';

    final http.Response response;
    try {
      final streamed = await client.send(request).timeout(timeout);
      response = await http.Response.fromStream(streamed);
    } on Exception catch (e) {
      throw ClusterFailure(ClusterProblem.unreachable, e.toString());
    }

    final text = utf8Body(response).trim();
    if (response.statusCode < 200 || response.statusCode >= 300) {
      throw ClusterFailure(
        ClusterProblem.unreachable,
        text.isEmpty ? 'the server answered ${response.statusCode}' : text,
      );
    }

    if (text.isEmpty) return const {};
    try {
      final decoded = json.decode(text);
      return decoded is Map<String, dynamic> ? decoded : const {};
    } on FormatException catch (e) {
      throw ClusterFailure(ClusterProblem.unreadable, e.message);
    }
  }
}

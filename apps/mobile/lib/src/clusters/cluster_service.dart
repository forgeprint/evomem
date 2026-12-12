import 'dart:convert';

import 'package:evomem_mobile/src/clusters/cluster.dart';
import 'package:evomem_mobile/src/clusters/cluster_cache.dart';
import 'package:evomem_mobile/src/http/utf8_body.dart';
import 'package:evomem_mobile/src/rules/note.dart';
import 'package:http/http.dart' as http;

/// Why there are no clusters to show.
enum ClusterProblem {
  /// No server address or token has been entered in settings.
  notConfigured,

  /// The server could not be reached, or refused.
  unreachable,

  /// The server answered something this cannot read.
  unreadable,
}

/// A failure with a reason a screen can explain.
class ClusterFailure implements Exception {
  /// Creates a failure.
  const new(this.problem, [this.detail = '']) : noAnswer = false;

  /// The server never answered: no connection, or no reply in time.
  const new noAnswer(this.detail)
    : problem = ClusterProblem.unreachable,
      noAnswer = true;

  /// Whether the server never answered: no connection, or no reply in time.
  ///
  /// Only this is answered from the kept copy (ADR-0049). A server that
  /// answers with a refusal is reachable, and a copy would hide what it said.
  final bool noAnswer;

  /// Why it failed.
  final ClusterProblem problem;

  /// What the server or the client said, when there was anything.
  final String detail;

  /// Says what went wrong, in words.
  ///
  /// Without this a release build logs `Instance of 'minified:fn'`, which
  /// is what the log said the first time somebody needed it. The default
  /// Object.toString is the class name, and release builds have no class
  /// names.
  @override
  String toString() {
    final reason = switch (problem) {
      ClusterProblem.notConfigured => 'no server address or token in settings',
      ClusterProblem.unreachable => 'the server could not be reached',
      ClusterProblem.unreadable => 'the server answered something unreadable',
    };
    return detail.isEmpty ? reason : '$reason: $detail';
  }
}

/// One cluster and the notes in it.
class ClusterDetail {
  /// Creates a detail.
  const new({required this.cluster, required this.notes});

  /// The grouping.
  final Cluster cluster;

  /// The notes it names, newest first.
  final List<Note> notes;
}

/// An answer, and whether it came from the kept copy.
class Fetched<T> {
  /// Creates one. [savedAt] is null for an answer the server just gave.
  const new(this.value, {this.savedAt});

  /// What was answered.
  final T value;

  /// When the kept copy was received, or null when this came from the server.
  final DateTime? savedAt;

  /// Whether this is the kept copy rather than the server's answer now.
  bool get isCopy => savedAt != null;
}

/// Reads the groupings the server made.
///
/// A cluster is derived on the server from a view of everything and is made
/// and changed only there (ADR-0024). The phone keeps a read-only copy of the
/// last answers, so a phone with no signal still shows them, marked with
/// their age, and can change none of them (ADR-0049).
class ClusterService {
  /// Reads from [serverUrl] with [apiToken].
  const new({
    required this.serverUrl,
    required this.apiToken,
    required this.client,
    this.timeout = const Duration(seconds: 15),
    this.cache,
    this.clock = DateTime.now,
  });

  /// Where the last answers are kept, or null to keep none.
  final ClusterCache? cache;

  /// What time it is, for when an answer was kept.
  final DateTime Function() clock;

  /// Where the server is, as entered in settings.
  final String serverUrl;

  /// The bearer token the read side is behind.
  final String apiToken;

  /// The client to send with. Injected so a test needs no network.
  final http.Client client;

  /// How long one request may take.
  final Duration timeout;

  /// Whether there is anything to ask.
  bool get isConfigured => serverUrl.isNotEmpty && apiToken.isNotEmpty;

  /// The groupings in a project, most recently changed first.
  Future<List<Cluster>> list({required String projectId}) async =>
      _listFrom(await _get(_listPath(projectId)));

  /// [list], or the kept copy of it when the server cannot be reached.
  Future<Fetched<List<Cluster>>> listKept({required String projectId}) async {
    final path = _listPath(projectId);
    final (body, savedAt) = await _getKept(path);
    return Fetched(_listFrom(body), savedAt: savedAt);
  }

  /// [get], or the kept copy of it when the server cannot be reached.
  Future<Fetched<ClusterDetail>> getKept(String id) async {
    final (body, savedAt) = await _getKept(_detailPath(id));
    return Fetched(_detailFrom(body), savedAt: savedAt);
  }

  static String _listPath(String projectId) =>
      '/clusters?project=${Uri.encodeQueryComponent(projectId)}';

  static String _detailPath(String id) =>
      '/clusters/${Uri.encodeComponent(id)}';

  /// The key a question is kept under: the server, then the path. A copy
  /// from one server is never shown as another's.
  String _keyFor(String path) => '$serverUrl$path';

  Future<(Map<String, dynamic>, DateTime?)> _getKept(String path) async {
    final cache = this.cache;
    try {
      final body = await _get(path);
      await _keep(path, body);
      return (body, null);
    } on ClusterFailure catch (failure) {
      if (!failure.noAnswer || cache == null) rethrow;
      final kept = await cache.read(_keyFor(path));
      if (kept == null) rethrow;
      final decoded = json.decode(kept.body);
      if (decoded is! Map<String, dynamic>) rethrow;
      return (decoded, kept.savedAt);
    }
  }

  /// Keeps an answer. A copy that cannot be written costs the next offline
  /// view, not this one, so the failure is not the caller's.
  Future<void> _keep(String path, Map<String, dynamic> body) async {
    try {
      await cache?.put(_keyFor(path), json.encode(body), clock().toUtc());
    } on Object {
      return;
    }
  }

  static List<Cluster> _listFrom(Map<String, dynamic> body) {
    final raw = body['clusters'];
    if (raw is! List) {
      throw const ClusterFailure(
        ClusterProblem.unreadable,
        'no clusters array',
      );
    }
    // One unreadable entry drops out rather than losing the whole list.
    return raw.map(Cluster.fromJson).whereType<Cluster>().toList();
  }

  /// One grouping and the notes in it.
  Future<ClusterDetail> get(String id) async =>
      _detailFrom(await _get(_detailPath(id)));

  /// Reads a grouping and its notes out of a reply.
  ///
  /// Shared by reading one and editing one, because the server answers an
  /// edit with what the grouping now is — so the caller never has to guess,
  /// and there is one place that knows the shape.
  static ClusterDetail _detailFrom(Map<String, dynamic> body) {
    final cluster = Cluster.fromJson(body['cluster']);
    if (cluster == null) {
      throw const ClusterFailure(
        ClusterProblem.unreadable,
        'no cluster object',
      );
    }
    final rawNotes = body['notes'];
    final notes = <Note>[];
    if (rawNotes is List) {
      for (final one in rawNotes) {
        // One unreadable entry drops out rather than losing the rest.
        notes.addAll([?_noteFromJson(one)]);
      }
    }
    return ClusterDetail(cluster: cluster, notes: notes);
  }

  /// Renames a grouping, re-summarises it, or changes who is in it.
  ///
  /// Null means "leave it": renaming a group must not wipe its summary, and
  /// an empty string must still be able to clear one. That is why these are
  /// nullable rather than defaulted.
  ///
  /// A cluster still lives on the server and nowhere else (ADR-0024); this
  /// asks the server to change one, which is what the MCP agent already
  /// does. What a note *says* is not touched here and cannot be.
  Future<ClusterDetail> edit(
    String id, {
    String? name,
    String? summary,
    List<String> remove = const [],
  }) async {
    // Null means "leave it alone"; an empty string is a deliberate clear.
    // The server tells them apart because the field is absent rather than
    // empty, which is why these are built conditionally.
    final body = <String, Object?>{
      'name': ?name,
      'summary': ?summary,
      if (remove.isNotEmpty) 'remove': remove,
    };
    if (body.isEmpty) {
      throw const ClusterFailure(
        ClusterProblem.unreadable,
        'nothing to change',
      );
    }
    final answer = await _send('PUT', _detailPath(id), body: body);
    final changed = _detailFrom(answer);
    // The answer is what the grouping now is, so it is also the copy.
    await _keep(_detailPath(id), answer);
    return changed;
  }

  /// Takes a grouping off. The notes stay — that is the whole reason this
  /// is safe to offer (ADR-0023).
  Future<void> delete(String id) async {
    await _send('DELETE', _detailPath(id));
    try {
      await cache?.forget(_keyFor(_detailPath(id)));
    } on Object {
      return;
    }
  }

  Future<Map<String, dynamic>> _send(
    String method,
    String path, {
    Map<String, Object?>? body,
  }) async {
    if (!isConfigured) {
      throw const ClusterFailure(ClusterProblem.notConfigured);
    }

    final request = http.Request(method, Uri.parse('$serverUrl$path'))
      ..headers['Authorization'] = 'Bearer $apiToken';
    if (body != null) {
      request.headers['Content-Type'] = 'application/json';
      request.body = json.encode(body);
    }

    final http.Response response;
    try {
      final streamed = await client.send(request).timeout(timeout);
      response = await http.Response.fromStream(streamed);
    } on Exception catch (e) {
      throw ClusterFailure.noAnswer(e.toString());
    }

    if (response.statusCode < 200 || response.statusCode >= 300) {
      // The server's own sentence: it says things the client cannot know,
      // like which field was empty.
      throw ClusterFailure(
        ClusterProblem.unreachable,
        utf8Body(response).trim().isEmpty
            ? 'the server answered ${response.statusCode}'
            : utf8Body(response).trim(),
      );
    }

    if (utf8Body(response).trim().isEmpty) return const {};
    try {
      final decoded = json.decode(utf8Body(response));
      if (decoded is! Map<String, dynamic>) {
        throw const ClusterFailure(ClusterProblem.unreadable, 'not an object');
      }
      return decoded;
    } on FormatException catch (e) {
      throw ClusterFailure(ClusterProblem.unreadable, e.message);
    }
  }

  Future<Map<String, dynamic>> _get(String path) async {
    if (!isConfigured) {
      throw const ClusterFailure(ClusterProblem.notConfigured);
    }

    final http.Response response;
    try {
      response = await client
          .get(
            Uri.parse('$serverUrl$path'),
            headers: {'Authorization': 'Bearer $apiToken'},
          )
          .timeout(timeout);
    } on Exception catch (e) {
      throw ClusterFailure.noAnswer(e.toString());
    }

    if (response.statusCode != 200) {
      throw ClusterFailure(
        ClusterProblem.unreachable,
        'the server answered ${response.statusCode}',
      );
    }

    try {
      final decoded = json.decode(utf8Body(response));
      if (decoded is! Map<String, dynamic>) {
        throw const ClusterFailure(ClusterProblem.unreadable, 'not an object');
      }
      return decoded;
    } on FormatException catch (e) {
      throw ClusterFailure(ClusterProblem.unreadable, e.message);
    }
  }

  /// Reads a note out of what the read side answered.
  ///
  /// The server's shape, not the phone's: `source_type`, `created_at` and a
  /// `metadata` object that carries the marks a person is shown.
  static Note? _noteFromJson(Object? raw) {
    if (raw is! Map<String, dynamic>) return null;
    final id = raw['id'];
    final content = raw['content'];
    if (id is! String || content is! String) return null;
    final created = DateTime.tryParse(raw['created_at'] as String? ?? '');
    final updated = DateTime.tryParse(raw['updated_at'] as String? ?? '');
    if (created == null || updated == null) return null;
    return Note(
      id: id,
      projectId: raw['project_id'] as String? ?? '',
      content: content,
      sourceType: raw['source_type'] as String? ?? 'manual',
      createdAt: created,
      updatedAt: updated,
      metadata: raw['metadata'] is Map<String, dynamic>
          ? raw['metadata'] as Map<String, dynamic>
          : const {},
    );
  }
}

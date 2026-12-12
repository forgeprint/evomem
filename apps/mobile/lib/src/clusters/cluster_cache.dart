import 'package:evomem_mobile/src/storage/database.dart';
import 'package:sqflite/sqflite.dart';

/// What the server last answered to one question, and when.
class KeptAnswer {
  /// Creates one.
  const new({required this.body, required this.savedAt});

  /// The answer as the server sent it, JSON.
  final String body;

  /// When it was received.
  final DateTime savedAt;
}

/// A read-only copy of the groupings, for when the server cannot be reached
/// (ADR-0049).
///
/// It holds answers, not clusters: what `GET /clusters` and
/// `GET /clusters/{id}` last said, keyed by the server and the question. The
/// server stays the only place a grouping is made or changed (ADR-0024);
/// this only remembers what it said.
abstract interface class ClusterCache {
  /// Keeps [body] as the answer to [key].
  Future<void> put(String key, String body, DateTime savedAt);

  /// The answer kept for [key], or null.
  Future<KeptAnswer?> read(String key);

  /// Drops what is kept for [key].
  Future<void> forget(String key);
}

/// A cache that lives as long as the process. For tests.
class MemoryClusterCache implements ClusterCache {
  final Map<String, KeptAnswer> _kept = {};

  @override
  Future<void> put(String key, String body, DateTime savedAt) async {
    _kept[key] = KeptAnswer(body: body, savedAt: savedAt);
  }

  @override
  Future<KeptAnswer?> read(String key) async => _kept[key];

  @override
  Future<void> forget(String key) async {
    _kept.remove(key);
  }
}

/// The cache in the phone's own store, table `cluster_cache` (schema 7).
class SqliteClusterCache implements ClusterCache {
  Future<Database> get _db => DatabaseHelper.instance.database;

  @override
  Future<void> put(String key, String body, DateTime savedAt) async {
    await (await _db).insert('cluster_cache', {
      'key': key,
      'body': body,
      'saved_at': savedAt.toUtc().toIso8601String(),
    }, conflictAlgorithm: ConflictAlgorithm.replace);
  }

  @override
  Future<KeptAnswer?> read(String key) async {
    final rows = await (await _db).query(
      'cluster_cache',
      where: 'key = ?',
      whereArgs: [key],
    );
    if (rows.isEmpty) return null;
    final savedAt = DateTime.tryParse(rows.single['saved_at']! as String);
    if (savedAt == null) return null;
    return KeptAnswer(body: rows.single['body']! as String, savedAt: savedAt);
  }

  @override
  Future<void> forget(String key) async {
    await (await _db).delete(
      'cluster_cache',
      where: 'key = ?',
      whereArgs: [key],
    );
  }
}

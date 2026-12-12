import 'package:evomem_mobile/src/clusters/cluster.dart';
import 'package:evomem_mobile/src/clusters/cluster_cache.dart';
import 'package:evomem_mobile/src/clusters/cluster_service.dart';
import 'package:evomem_mobile/src/log/log.dart';
import 'package:evomem_mobile/src/state/notes_notifier.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:http/http.dart' as http;

/// Where the server is and what opens it, as entered in settings.
///
/// Read through a provider so a test can supply them without a keychain.
final serverSettingsProvider = FutureProvider<({String url, String token})>((
  ref,
) async {
  const storage = FlutterSecureStorage();
  try {
    final url = await storage.read(key: 'evomem_server_url') ?? '';
    final token = await storage.read(key: 'evomem_api_token') ?? '';
    return (url: url.trim(), token: token.trim());
  } on Object {
    // Anything, not just Exception. A locked keychain and a browser with
    // site data blocked throw, and with no Flutter binding the platform
    // channel throws an Error. Every one of them means the same thing —
    // there are no settings — and the screens already say what to do
    // about that. The same reasoning as ProjectMemory.
    return (url: '', token: '');
  }
});

/// The client the cluster service sends with.
final httpClientProvider = Provider<http.Client>((ref) {
  final client = http.Client();
  ref.onDispose(client.close);
  return client;
});

/// Where the last answers about groupings are kept (ADR-0049).
final clusterCacheProvider = Provider<ClusterCache>(
  (ref) => SqliteClusterCache(),
);

/// Reads the groupings the server made.
final clusterServiceProvider = FutureProvider<ClusterService>((ref) async {
  final settings = await ref.watch(serverSettingsProvider.future);
  return ClusterService(
    serverUrl: settings.url,
    apiToken: settings.token,
    client: ref.watch(httpClientProvider),
    cache: ref.watch(clusterCacheProvider),
  );
});

/// The groupings in the current project.
///
/// Asked of the server each time; when it cannot be reached, the copy of its
/// last answer, which says how old it is (ADR-0024, ADR-0049).
final clustersProvider = FutureProvider<Fetched<List<Cluster>>>((ref) async {
  final service = await ref.watch(clusterServiceProvider.future);
  final project = ref.watch(currentProjectProvider);
  final log = ref.read(logbookProvider.notifier);
  if (!service.isConfigured) {
    log.warn('groups', 'no server configured; nothing was asked');
    throw const ClusterFailure(ClusterProblem.notConfigured);
  }

  try {
    log.info('groups', 'asking ${service.serverUrl}/clusters for $project');
    final clusters = await service.listKept(projectId: project);
    log.info(
      'groups',
      clusters.isCopy
          ? 'no answer; ${clusters.value.length} group(s) kept from '
                '${clusters.savedAt}'
          : '${clusters.value.length} group(s)',
    );
    return clusters;
  } on Object catch (e) {
    log.error('groups', 'could not list the groups', e);
    rethrow;
  }
});

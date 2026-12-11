import 'package:evomem_mobile/src/clusters/cluster_providers.dart';
import 'package:evomem_mobile/src/clusters/cluster_service.dart';
import 'package:evomem_mobile/src/log/log.dart';
import 'package:evomem_mobile/src/proposals/proposal.dart';
import 'package:evomem_mobile/src/proposals/proposal_service.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

/// Reads and decides the review queue.
final proposalServiceProvider = FutureProvider<ProposalService>((ref) async {
  final settings = await ref.watch(serverSettingsProvider.future);
  return ProposalService(
    serverUrl: settings.url,
    apiToken: settings.token,
    client: ref.watch(httpClientProvider),
  );
});

/// What is waiting, asked each time: the queue lives on the server.
final pendingProposalsProvider = FutureProvider<List<Proposal>>((ref) async {
  final service = await ref.watch(proposalServiceProvider.future);
  final log = ref.read(logbookProvider.notifier);

  if (!service.isConfigured) {
    log.warn('proposals', 'no server configured; nothing was asked');
    throw const ClusterFailure(ClusterProblem.notConfigured);
  }

  try {
    log.info('proposals', 'asking ${service.serverUrl}/proposals');
    final proposals = await service.pending();
    log.info('proposals', '${proposals.length} waiting');
    return proposals;
  } on Object catch (e) {
    log.error('proposals', 'could not list the proposals', e);
    rethrow;
  }
});

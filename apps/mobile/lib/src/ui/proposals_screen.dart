import 'package:evomem_mobile/src/clusters/cluster_service.dart';
import 'package:evomem_mobile/src/proposals/proposal.dart';
import 'package:evomem_mobile/src/proposals/proposal_providers.dart';
import 'package:evomem_mobile/src/routing/routes.dart';
import 'package:evomem_mobile/src/ui/back_to.dart';
import 'package:evomem_mobile/src/ui/clusters_screen.dart'
    show explainClusterProblem;
import 'package:evomem_mobile/src/ui/waiting_on_server.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

/// What agents proposed remembering, for a person to decide (ADR-0042).
///
/// A proposal is not memory until it is accepted, and it is accepted as
/// written: there is no editing here, because the note should be what the
/// person read.
class ProposalsScreen extends ConsumerStatefulWidget {
  /// Creates the screen.
  const new({super.key});

  @override
  ConsumerState<ProposalsScreen> createState() => _ProposalsScreenState();
}

class _ProposalsScreenState extends ConsumerState<ProposalsScreen> {
  final Set<String> _deciding = {};

  void _say(String message) {
    ScaffoldMessenger.of(context)
        .showSnackBar(SnackBar(content: Text(message)));
  }

  Future<void> _decide(Proposal proposal, {required bool accept}) async {
    setState(() => _deciding.add(proposal.id));
    try {
      final service = await ref.read(proposalServiceProvider.future);
      if (accept) {
        await service.accept(proposal.id);
      } else {
        await service.reject(proposal.id);
      }
      if (!mounted) return;
      _say(accept ? 'Kept as a note' : 'Turned down');
    } on ClusterFailure catch (failure) {
      if (!mounted) return;
      _say(
        failure.detail.isEmpty
            ? explainClusterProblem(failure.problem)
            : failure.detail,
      );
    } finally {
      if (mounted) {
        setState(() => _deciding.remove(proposal.id));
        // Also after a failure: a 409 means it was decided elsewhere, and
        // the list should stop offering it.
        ref.invalidate(pendingProposalsProvider);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final queue = ref.watch(pendingProposalsProvider);

    return Scaffold(
      appBar: AppBar(
        title: const Text('Proposals'),
        leading: BackTo(const SourcesRoute().location),
        actions: [
          IconButton(
            tooltip: 'Reload',
            icon: const Icon(Icons.refresh),
            onPressed: () => ref.invalidate(pendingProposalsProvider),
          ),
        ],
      ),
      body: queue.when(
        loading: () => const WaitingOnServer(),
        error: (error, _) => _Message(
          error is ClusterFailure
              ? (error.detail.isEmpty
                    ? explainClusterProblem(error.problem)
                    : error.detail)
              : 'Could not load the proposals.',
        ),
        data: (list) => list.isEmpty
            ? const _Message(
                'Nothing is waiting. When an agent proposes a note, it '
                'shows here until you accept or reject it.',
              )
            : ListView.builder(
                padding: const EdgeInsets.all(8),
                itemCount: list.length,
                itemBuilder: (context, i) {
                  final proposal = list[i];
                  final busy = _deciding.contains(proposal.id);
                  return _ProposalCard(
                    proposal: proposal,
                    onAccept: busy
                        ? null
                        : () => _decide(proposal, accept: true),
                    onReject: busy
                        ? null
                        : () => _decide(proposal, accept: false),
                  );
                },
              ),
      ),
    );
  }
}

class _Message extends StatelessWidget {
  const new(this.text);

  final String text;

  @override
  Widget build(BuildContext context) => Center(
    child: Padding(
      padding: const EdgeInsets.all(24),
      child: Text(text, textAlign: TextAlign.center),
    ),
  );
}

class _ProposalCard extends StatelessWidget {
  const new({
    required this.proposal,
    required this.onAccept,
    required this.onReject,
  });

  final Proposal proposal;
  final VoidCallback? onAccept;
  final VoidCallback? onReject;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final muted = theme.textTheme.bodySmall?.copyWith(
      color: theme.colorScheme.onSurfaceVariant,
    );
    final from = [
      if (proposal.proposedBy.isNotEmpty) 'by ${proposal.proposedBy}',
      if (proposal.projectId.isNotEmpty) 'for ${proposal.projectId}',
      if (proposal.proposedAt != null) _day(proposal.proposedAt!.toLocal()),
    ].join(' · ');

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            SelectableText(proposal.content),
            if (proposal.reason.isNotEmpty) ...[
              const SizedBox(height: 8),
              Text('Why: ${proposal.reason}', style: muted),
            ],
            if (from.isNotEmpty) ...[
              const SizedBox(height: 4),
              Text(from, style: muted),
            ],
            if (proposal.tainted) ...[
              const SizedBox(height: 8),
              // The agent's own claim, said where the decision is made.
              // Evomem cannot check it either way.
              Row(
                children: [
                  Icon(
                    Icons.warning_amber_outlined,
                    size: 18,
                    color: theme.colorScheme.error,
                  ),
                  const SizedBox(width: 6),
                  Expanded(
                    child: Text(
                      'The agent says this came from outside the project: '
                      'a web page, a file, another tool.',
                      style: theme.textTheme.bodySmall?.copyWith(
                        color: theme.colorScheme.error,
                      ),
                    ),
                  ),
                ],
              ),
            ],
            const SizedBox(height: 12),
            Wrap(
              alignment: WrapAlignment.end,
              spacing: 8,
              runSpacing: 8,
              children: [
                OutlinedButton(
                  onPressed: onReject,
                  child: const Text('Reject'),
                ),
                FilledButton(onPressed: onAccept, child: const Text('Accept')),
              ],
            ),
          ],
        ),
      ),
    );
  }

  static String _day(DateTime at) =>
      '${at.year}-${at.month.toString().padLeft(2, '0')}-'
      '${at.day.toString().padLeft(2, '0')}';
}

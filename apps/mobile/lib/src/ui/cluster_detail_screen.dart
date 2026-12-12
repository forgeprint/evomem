import 'package:evomem_mobile/src/clusters/cluster_providers.dart';
import 'package:evomem_mobile/src/clusters/cluster_service.dart';
import 'package:evomem_mobile/src/routing/routes.dart';
import 'package:evomem_mobile/src/rules/note.dart';
import 'package:evomem_mobile/src/ui/back_to.dart';
import 'package:evomem_mobile/src/ui/clusters_screen.dart'
    show OfflineCopy, explainClusterProblem;
import 'package:evomem_mobile/src/ui/l10n.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

/// One grouping and the notes in it.
///
/// Fetched by the screen rather than through a provider family: this is the
/// only consumer, and the id arrives from the route.
class ClusterDetailScreen extends ConsumerStatefulWidget {
  /// Creates the screen for the grouping with this [clusterId].
  const new({required this.clusterId, super.key});

  /// The grouping to show.
  final String clusterId;

  @override
  ConsumerState<ClusterDetailScreen> createState() =>
      _ClusterDetailScreenState();
}

class _ClusterDetailScreenState extends ConsumerState<ClusterDetailScreen> {
  late Future<Fetched<ClusterDetail>> _detail;
  bool _busy = false;

  /// Whether what is shown is the kept copy, which cannot be changed.
  bool _isCopy = false;

  /// Whether a change may be asked for now.
  bool get _canChange => !_busy && !_isCopy;

  @override
  void initState() {
    super.initState();
    _detail = _load();
  }

  Future<Fetched<ClusterDetail>> _load() async {
    final service = await ref.read(clusterServiceProvider.future);
    final fetched = await service.getKept(widget.clusterId);
    if (mounted) setState(() => _isCopy = fetched.isCopy);
    return fetched;
  }

  void _say(String message) {
    if (!mounted) return;
    ScaffoldMessenger.of(context)
        .showSnackBar(SnackBar(content: Text(message)));
  }

  /// Runs something that changes the grouping on the server.
  ///
  /// The reply carries what the grouping now is, so the screen is told
  /// rather than asked again — and a failure says the server's own words,
  /// which know things this does not.
  Future<void> _change(
    Future<ClusterDetail> Function(ClusterService) act,
  ) async {
    setState(() => _busy = true);
    try {
      final service = await ref.read(clusterServiceProvider.future);
      final changed = await act(service);
      if (!mounted) return;
      setState(() => _detail = Future.value(Fetched(changed)));
      // The list behind this screen holds names and sizes, both of which
      // may have just moved.
      ref.invalidate(clustersProvider);
    } on ClusterFailure catch (failure) {
      _say(
        failure.detail.isEmpty
            ? explainClusterProblem(context, failure.problem)
            : failure.detail,
      );
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _rename() async {
    final current = (await _detail).value;
    if (!mounted) return;

    final name = TextEditingController(text: current.cluster.name);
    final summary = TextEditingController(text: current.cluster.summary);
    final saved = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: Text(context.l10n.renameGroup),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            TextField(
              controller: name,
              autofocus: true,
              decoration: InputDecoration(
                labelText: context.l10n.name,
                border: const OutlineInputBorder(),
              ),
            ),
            const SizedBox(height: 12),
            TextField(
              controller: summary,
              maxLines: 3,
              decoration: InputDecoration(
                labelText: context.l10n.summary,
                helperText: context.l10n.summaryHelp,
                border: const OutlineInputBorder(),
              ),
            ),
          ],
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(context).pop(false),
            child: Text(context.l10n.cancel),
          ),
          FilledButton(
            onPressed: () => Navigator.of(context).pop(true),
            child: Text(context.l10n.saveNote),
          ),
        ],
      ),
    );
    if (saved != true) return;

    await _change(
      (service) => service.edit(
        widget.clusterId,
        name: name.text.trim(),
        summary: summary.text.trim(),
      ),
    );
  }

  /// Takes a note out of the group. The note itself is untouched — that is
  /// the whole reason this is safe to offer (ADR-0023).
  Future<void> _remove(Note note) async {
    await _change(
      (service) => service.edit(widget.clusterId, remove: [note.id]),
    );
    if (!mounted) return;
    _say(context.l10n.takenOut);
  }

  Future<void> _delete() async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: Text(context.l10n.deleteGroupQ),
        content: Text(context.l10n.deleteGroupBody),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(context).pop(false),
            child: Text(context.l10n.cancel),
          ),
          FilledButton(
            onPressed: () => Navigator.of(context).pop(true),
            child: Text(context.l10n.deleteTheGroup),
          ),
        ],
      ),
    );
    if (confirmed != true) return;

    setState(() => _busy = true);
    try {
      final service = await ref.read(clusterServiceProvider.future);
      await service.delete(widget.clusterId);
      if (!mounted) return;
      ref.invalidate(clustersProvider);
      context.go(const ClustersRoute().location);
    } on ClusterFailure catch (failure) {
      if (!mounted) return;
      _say(
        failure.detail.isEmpty
            ? explainClusterProblem(context, failure.problem)
            : failure.detail,
      );
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: Text(context.l10n.group),
        leading: BackTo(const ClustersRoute().location),
        actions: [
          IconButton(
            tooltip: context.l10n.rename,
            icon: const Icon(Icons.edit_outlined),
            onPressed: _canChange ? _rename : null,
          ),
          IconButton(
            tooltip: context.l10n.deleteThisGroup,
            icon: const Icon(Icons.delete_outline),
            onPressed: _canChange ? _delete : null,
          ),
          IconButton(
            tooltip: context.l10n.reload,
            icon: const Icon(Icons.refresh),
            onPressed: () => setState(() => _detail = _load()),
          ),
        ],
      ),
      body: FutureBuilder<Fetched<ClusterDetail>>(
        future: _detail,
        builder: (context, snapshot) {
          if (snapshot.connectionState != ConnectionState.done) {
            return const Center(child: CircularProgressIndicator());
          }
          final error = snapshot.error;
          if (error != null) {
            return Center(
              child: Padding(
                padding: const EdgeInsets.all(24),
                child: Text(
                  error is ClusterFailure
                      ? explainClusterProblem(context, error.problem)
                      : context.l10n.groupLoadFailed,
                  textAlign: TextAlign.center,
                ),
              ),
            );
          }

          final fetched = snapshot.data!;
          final detail = fetched.value;
          return ListView(
            children: [
              if (fetched.savedAt case final savedAt?) OfflineCopy(savedAt),
              Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      detail.cluster.name,
                      style: Theme.of(context).textTheme.titleLarge,
                    ),
                    if (detail.cluster.summary.isNotEmpty) ...[
                      const SizedBox(height: 8),
                      Text(detail.cluster.summary),
                    ],
                    const SizedBox(height: 8),
                    Text(
                      context.l10n.noteCount(detail.notes.length),
                      style: Theme.of(context).textTheme.bodySmall,
                    ),
                  ],
                ),
              ),
              const Divider(height: 1),
              for (final note in detail.notes)
                _GroupedNote(
                  note: note,
                  onRemove: _canChange ? () => _remove(note) : null,
                ),
            ],
          );
        },
      ),
    );
  }
}

/// One note inside a group, with the marks a person should see.
class _GroupedNote extends StatelessWidget {
  const new({required this.note, this.onRemove});

  final Note note;

  /// Takes it out of the group, or null while something else is running.
  final VoidCallback? onRemove;

  @override
  Widget build(BuildContext context) {
    final marks = <String>[
      if (note.metadata['tainted'] == true) context.l10n.markFromOutside,
      if (note.metadata['transcribed'] == true) context.l10n.markTranscribed,
      if (note.metadata['endorsed_at'] != null) context.l10n.markEndorsed,
    ];

    return ListTile(
      title: Text(note.content),
      subtitle: Text(
        [note.sourceType, if (marks.isNotEmpty) marks.join(' · ')].join(' • '),
      ),
      isThreeLine: marks.isNotEmpty,
      trailing: IconButton(
        tooltip: context.l10n.takeOutOfGroup,
        icon: const Icon(Icons.playlist_remove),
        onPressed: onRemove,
      ),
    );
  }
}

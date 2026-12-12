import 'package:evomem_mobile/src/clusters/cluster_service.dart';
import 'package:evomem_mobile/src/routing/routes.dart';
import 'package:evomem_mobile/src/sources/source_connection.dart';
import 'package:evomem_mobile/src/sources/source_providers.dart';
import 'package:evomem_mobile/src/state/notes_notifier.dart';
import 'package:evomem_mobile/src/ui/back_to.dart';
import 'package:evomem_mobile/src/ui/clusters_screen.dart'
    show explainClusterProblem;
import 'package:evomem_mobile/src/ui/l10n.dart';
import 'package:evomem_mobile/src/ui/waiting_on_server.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

/// The sources the server pulls from, and the button that pulls.
///
/// The panel (ADR-0026). A source somebody else owns is pulled by the server
/// calling their API; this is where a person says which sources, with which
/// credentials, and presses sync.
class SourcesScreen extends ConsumerStatefulWidget {
  /// Creates the screen.
  const new({super.key});

  @override
  ConsumerState<SourcesScreen> createState() => _SourcesScreenState();
}

class _SourcesScreenState extends ConsumerState<SourcesScreen> {
  bool _pulling = false;
  bool _organizing = false;

  Future<void> _pull() async {
    setState(() => _pulling = true);
    try {
      final service = await ref.read(sourceServiceProvider.future);
      final outcome = await service.pull();
      if (!mounted) return;
      _say(
        context.l10n.pullOutcome(outcome.pulled, outcome.considered) +
            (outcome.failed > 0
                ? context.l10n.pullFailedPart(outcome.failed)
                : ''),
      );
      ref.invalidate(sourceConnectionsProvider);
    } on ClusterFailure catch (failure) {
      if (!mounted) return;
      _say(
        failure.detail.isEmpty
            ? explainClusterProblem(context, failure.problem)
            : failure.detail,
      );
    } finally {
      if (mounted) setState(() => _pulling = false);
    }
  }

  Future<void> _organize() async {
    setState(() => _organizing = true);
    try {
      final service = await ref.read(sourceServiceProvider.future);
      // The project on screen, not the server's default: grouping the notes
      // of a project nobody is looking at is a surprise.
      final outcome = await service.organize(
        projectId: ref.read(currentProjectProvider),
      );
      if (!mounted) return;
      final dropped = outcome.invented > 0
          ? context.l10n.idsDropped(outcome.invented)
          : '';
      _say(
        outcome.offered == 0
            ? context.l10n.allGrouped
            : context.l10n.organizeOutcome(outcome.created, outcome.grouped) +
                  dropped,
      );
    } on ClusterFailure catch (failure) {
      if (!mounted) return;
      _say(
        failure.detail.isEmpty
            ? explainClusterProblem(context, failure.problem)
            : failure.detail,
      );
    } finally {
      if (mounted) setState(() => _organizing = false);
    }
  }

  Future<void> _forget(SourceConnection connection) async {
    try {
      final service = await ref.read(sourceServiceProvider.future);
      await service.forget(connection.id);
      if (!mounted) return;
      _say(context.l10n.forgotSource(connection.sourceType));
      ref.invalidate(sourceConnectionsProvider);
    } on ClusterFailure catch (failure) {
      if (!mounted) return;
      _say(
        failure.detail.isEmpty
            ? explainClusterProblem(context, failure.problem)
            : failure.detail,
      );
    }
  }

  /// Whether a model is connected, which is what makes grouping offerable.
  bool _hasModel(AsyncValue<List<SourceConnection>> connections) {
    final list = connections.asData?.value;
    return list != null && list.any((c) => c.isModel);
  }

  void _say(String message) {
    ScaffoldMessenger.of(context)
        .showSnackBar(SnackBar(content: Text(message)));
  }

  @override
  Widget build(BuildContext context) {
    final connections = ref.watch(sourceConnectionsProvider);

    return Scaffold(
      appBar: AppBar(
        title: Text(context.l10n.sources),
        leading: BackTo(const NotesListRoute().location),
        actions: [
          IconButton(
            tooltip: context.l10n.proposals,
            icon: const Icon(Icons.rule_outlined),
            onPressed: () => context.go(const ProposalsRoute().location),
          ),
          IconButton(
            tooltip: context.l10n.devices,
            icon: const Icon(Icons.devices_outlined),
            onPressed: () => context.go(const DevicesRoute().location),
          ),
          IconButton(
            tooltip: context.l10n.reload,
            icon: const Icon(Icons.refresh),
            onPressed: () => ref.invalidate(sourceConnectionsProvider),
          ),
        ],
      ),
      floatingActionButton: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.end,
        children: [
          // Only offered when a model is connected: a button that can only
          // answer "nothing is configured" is a button that teaches nothing.
          if (_hasModel(connections)) ...[
            FloatingActionButton.extended(
              heroTag: 'organize',
              onPressed: _organizing ? null : _organize,
              icon: _organizing
                  ? const _Spinner()
                  : const Icon(Icons.auto_awesome_motion),
              label: Text(
                _organizing ? context.l10n.grouping : context.l10n.groupNotes,
              ),
            ),
            const SizedBox(height: 12),
          ],
          FloatingActionButton.extended(
            heroTag: 'pull',
            onPressed: _pulling ? null : _pull,
            icon: _pulling ? const _Spinner() : const Icon(Icons.sync),
            label: Text(
              _pulling ? context.l10n.pulling : context.l10n.syncNowSources,
            ),
          ),
        ],
      ),
      body: connections.when(
        loading: WaitingOnServer.new,
        error: (error, _) => Center(
          child: Padding(
            padding: const EdgeInsets.all(24),
            child: Text(
              error is ClusterFailure
                  ? (error.detail.isEmpty
                        ? explainClusterProblem(context, error.problem)
                        : error.detail)
                  : context.l10n.sourcesLoadFailed,
              textAlign: TextAlign.center,
            ),
          ),
        ),
        data: (list) => ListView(
          padding: const EdgeInsets.only(bottom: 88),
          children: [
            if (list.isEmpty)
              Padding(
                padding: const EdgeInsets.all(24),
                child: Text(
                  context.l10n.noSources,
                  textAlign: TextAlign.center,
                ),
              ),
            for (final connection in list)
              _ConnectionRow(
                connection: connection,
                onForget: () => _forget(connection),
              ),
            const Divider(height: 32),
            _ConnectForm(
              onConnected: () => ref.invalidate(sourceConnectionsProvider),
              say: _say,
            ),
            const Divider(height: 32),
            _ModelForm(
              onConnected: () => ref.invalidate(sourceConnectionsProvider),
              say: _say,
            ),
          ],
        ),
      ),
    );
  }
}

class _ConnectionRow extends StatelessWidget {
  const new({required this.connection, required this.onForget});

  final SourceConnection connection;
  final VoidCallback onForget;

  @override
  Widget build(BuildContext context) {
    final lines = <String>[
      connection.baseUrl,
      if (connection.account.isNotEmpty)
        context.l10n.asAccount(connection.account),
      // A model row is in the same keyring but is not a source: it is never
      // pulled from, and "asks for" would read as a search (ADR-0027).
      if (connection.isModel)
        context.l10n.groupsWith(connection.modelName)
      else if (connection.query.isNotEmpty)
        context.l10n.asksFor(connection.query),
      if (connection.lastPulledAt != null)
        context.l10n.lastPulled('${connection.lastPulledAt}'),
      // The failure is shown, not buried: a stale source is otherwise a
      // mystery.
      if (connection.lastError.isNotEmpty)
        context.l10n.lastFailure(connection.lastError),
    ];

    return ListTile(
      title: Text(
        connection.isModel
            ? 'model → ${connection.projectId}'
            : '${connection.sourceType} → ${connection.projectId}',
      ),
      subtitle: Text(lines.join('\n')),
      isThreeLine: true,
      trailing: IconButton(
        tooltip: connection.isModel
            ? context.l10n.forgetModelKey
            : context.l10n.forgetSource,
        icon: const Icon(Icons.delete_outline),
        onPressed: onForget,
      ),
    );
  }
}

const _jira = 'jira';
const _github = 'github';
const _githubApi = 'https://api.github.com';

/// Connects a source. The token is typed here, sent once, and never read
/// back: the server does not return it (ADR-0026).
class _ConnectForm extends ConsumerStatefulWidget {
  const new({required this.onConnected, required this.say});

  final VoidCallback onConnected;
  final void Function(String) say;

  @override
  ConsumerState<_ConnectForm> createState() => _ConnectFormState();
}

class _ConnectFormState extends ConsumerState<_ConnectForm> {
  final _url = TextEditingController();
  final _account = TextEditingController();
  final _query = TextEditingController();
  final _secret = TextEditingController();
  final _project = TextEditingController(text: 'default');
  bool _busy = false;

  /// Which source this connects. GitHub needs no account and names its
  /// repository where Jira takes JQL (ADR-0047).
  String _source = _jira;

  bool get _isGitHub => _source == _github;

  @override
  void dispose() {
    for (final controller in [_url, _account, _query, _secret, _project]) {
      controller.dispose();
    }
    super.dispose();
  }

  Future<void> _connect() async {
    setState(() => _busy = true);
    try {
      final service = await ref.read(sourceServiceProvider.future);
      final url = _url.text.trim();
      await service.connect(
        sourceType: _source,
        projectId: _project.text.trim(),
        baseUrl: _isGitHub && url.isEmpty ? _githubApi : url,
        account: _isGitHub ? '' : _account.text.trim(),
        query: _query.text.trim(),
        secret: _secret.text,
      );
      if (!mounted) return;
      // Cleared as soon as it has been sent: a token sitting in a field is a
      // token sitting on a screen.
      _secret.clear();
      widget.say(context.l10n.connected);
      widget.onConnected();
    } on ClusterFailure catch (failure) {
      if (!mounted) return;
      widget.say(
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
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            context.l10n.connectSource,
            style: Theme.of(context).textTheme.titleMedium,
          ),
          const SizedBox(height: 12),
          SegmentedButton<String>(
            segments: const [
              ButtonSegment(value: _jira, label: Text('Jira')),
              ButtonSegment(value: _github, label: Text('GitHub')),
            ],
            selected: {_source},
            onSelectionChanged: (choice) =>
                setState(() => _source = choice.single),
          ),
          const SizedBox(height: 12),
          TextField(
            controller: _url,
            decoration: InputDecoration(
              labelText: context.l10n.siteAddress,
              hintText: _isGitHub ? _githubApi : 'https://you.atlassian.net',
              helperText: _isGitHub ? context.l10n.githubHostHelp : null,
              border: const OutlineInputBorder(),
            ),
          ),
          if (!_isGitHub) ...[
            const SizedBox(height: 12),
            TextField(
              controller: _account,
              decoration: InputDecoration(
                labelText: context.l10n.accountEmail,
                helperText: context.l10n.jiraEmailHelp,
                border: const OutlineInputBorder(),
              ),
            ),
          ],
          const SizedBox(height: 12),
          TextField(
            controller: _secret,
            obscureText: true,
            decoration: InputDecoration(
              labelText: _isGitHub
                  ? context.l10n.accessToken
                  : context.l10n.apiToken,
              helperText: context.l10n.sealedOnce,
              border: const OutlineInputBorder(),
            ),
          ),
          const SizedBox(height: 12),
          TextField(
            controller: _query,
            decoration: InputDecoration(
              labelText: _isGitHub ? context.l10n.repository : 'JQL',
              hintText: _isGitHub
                  ? 'owner/repo'
                  : 'project = EVO ORDER BY updated DESC',
              border: const OutlineInputBorder(),
            ),
          ),
          const SizedBox(height: 12),
          TextField(
            controller: _project,
            decoration: InputDecoration(
              labelText: context.l10n.fileUnderProject,
              border: const OutlineInputBorder(),
            ),
          ),
          const SizedBox(height: 16),
          FilledButton(
            onPressed: _busy ? null : _connect,
            child: Text(_busy ? context.l10n.connecting : context.l10n.connect),
          ),
        ],
      ),
    );
  }
}

/// The spinner a busy button shows in place of its icon.
class _Spinner extends StatelessWidget {
  const new();

  @override
  Widget build(BuildContext context) => const SizedBox(
    width: 18,
    height: 18,
    child: CircularProgressIndicator(strokeWidth: 2),
  );
}

/// Connects the model that groups notes on the server.
///
/// The other half of "panelden girdiğim yapay zeka API'si" (ADR-0027). The
/// key is typed here, sent once and sealed on the server; the panel never
/// reads it back.
class _ModelForm extends ConsumerStatefulWidget {
  const new({required this.onConnected, required this.say});

  final VoidCallback onConnected;
  final void Function(String) say;

  @override
  ConsumerState<_ModelForm> createState() => _ModelFormState();
}

class _ModelFormState extends ConsumerState<_ModelForm> {
  final _url = TextEditingController(text: _anthropic.url);
  final _model = TextEditingController(text: _anthropic.model);
  final _secret = TextEditingController();
  final _project = TextEditingController(text: 'default');

  /// Which API the key is for. The two are different wire formats, so this
  /// is what the row records rather than something guessed from the
  /// address (ADR-0027).
  _Provider _provider = _anthropic;
  bool _busy = false;

  void _useProvider(_Provider provider) {
    setState(() {
      // Only the defaults move; anything typed is left alone, because
      // somebody pointing at a local server has already changed them.
      if (_url.text == _provider.url) _url.text = provider.url;
      if (_model.text == _provider.model) _model.text = provider.model;
      _provider = provider;
    });
  }

  @override
  void dispose() {
    for (final controller in [_url, _model, _secret, _project]) {
      controller.dispose();
    }
    super.dispose();
  }

  Future<void> _connect() async {
    setState(() => _busy = true);
    try {
      final service = await ref.read(sourceServiceProvider.future);
      await service.connect(
        sourceType: _provider.sourceType,
        projectId: _project.text.trim(),
        baseUrl: _url.text.trim(),
        // The server keeps which model in the query column, which for a
        // model means which model.
        query: _model.text.trim(),
        secret: _secret.text,
      );
      if (!mounted) return;
      _secret.clear();
      widget.say(context.l10n.modelConnected);
      widget.onConnected();
    } on ClusterFailure catch (failure) {
      if (!mounted) return;
      widget.say(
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
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            context.l10n.connectModel,
            style: Theme.of(context).textTheme.titleMedium,
          ),
          const SizedBox(height: 8),
          // Said at the point the key is entered, not buried in a record
          // nobody opens: this is the moment a person decides that their
          // notes may leave the machine (ADR-0027).
          Text(
            context.l10n.modelWarning,
            style: Theme.of(context).textTheme.bodySmall,
          ),
          const SizedBox(height: 12),
          SegmentedButton<_Provider>(
            segments: const [
              ButtonSegment(value: _anthropic, label: Text('Claude')),
              ButtonSegment(value: _openAI, label: Text('OpenAI-compatible')),
            ],
            selected: {_provider},
            onSelectionChanged: (s) => _useProvider(s.first),
          ),
          const SizedBox(height: 12),
          TextField(
            controller: _url,
            decoration: InputDecoration(
              labelText: context.l10n.serverAddress,
              helperText: _provider.addressHint,
              border: const OutlineInputBorder(),
            ),
          ),
          const SizedBox(height: 12),
          TextField(
            controller: _model,
            decoration: InputDecoration(
              labelText: context.l10n.model,
              border: const OutlineInputBorder(),
            ),
          ),
          const SizedBox(height: 12),
          TextField(
            controller: _secret,
            obscureText: true,
            decoration: InputDecoration(
              labelText: context.l10n.apiKey,
              helperText: context.l10n.sealedOnce,
              border: const OutlineInputBorder(),
            ),
          ),
          const SizedBox(height: 12),
          TextField(
            controller: _project,
            decoration: InputDecoration(
              labelText: context.l10n.groupInProject,
              border: const OutlineInputBorder(),
            ),
          ),
          const SizedBox(height: 16),
          FilledButton(
            onPressed: _busy ? null : _connect,
            child: Text(
              _busy ? context.l10n.connecting : context.l10n.connectModelButton,
            ),
          ),
        ],
      ),
    );
  }
}

/// One of the two model APIs the server can speak.
///
/// They agree on almost nothing above the transport — one takes a bearer
/// token and a `messages` array with a system role, the other an `x-api-key`
/// and a top-level `system` field — so which one it is has to be recorded
/// rather than inferred from the address (ADR-0027).
class _Provider {
  const new({
    required this.sourceType,
    required this.url,
    required this.model,
    required this.addressHint,
  });

  /// What the server calls this kind of row.
  final String sourceType;

  /// Where it lives, unless somebody says otherwise.
  final String url;

  /// A model that exists, so the field is never empty.
  final String model;

  /// What to say under the address field.
  final String addressHint;
}

const _anthropic = _Provider(
  sourceType: anthropicSourceType,
  url: 'https://api.anthropic.com',
  model: 'claude-sonnet-4-6',
  addressHint: "Claude's own API",
);

const _openAI = _Provider(
  sourceType: modelSourceType,
  url: 'https://api.openai.com',
  model: 'gpt-4o-mini',
  addressHint: 'Any OpenAI-compatible server, including a local one',
);

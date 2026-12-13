import 'dart:async';

import 'package:evomem_mobile/l10n/app_localizations.dart';
import 'package:evomem_mobile/src/routing/routes.dart';
import 'package:evomem_mobile/src/state/notes_notifier.dart';
import 'package:evomem_mobile/src/storage/database.dart';
import 'package:evomem_mobile/src/sync/sync_service.dart';
import 'package:evomem_mobile/src/ui/back_to.dart';
import 'package:evomem_mobile/src/ui/l10n.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

/// Sync status screen showing sync state and manual sync trigger.
class SyncStatusScreen extends ConsumerStatefulWidget {
  /// Creates the screen.
  const new({super.key});

  @override
  ConsumerState<SyncStatusScreen> createState() => _SyncStatusScreenState();
}

class _SyncStatusScreenState extends ConsumerState<SyncStatusScreen> {
  bool _isSyncing = false;
  String? _lastSynced;
  String? _lastError;
  int _pendingNotes = 0;
  int _pendingDeletions = 0;

  @override
  void initState() {
    super.initState();
    // initState cannot await; the screen renders and fills in when the
    // read returns.
    unawaited(_loadSyncStatus());
  }

  Future<void> _loadSyncStatus() async {
    final dbHelper = ref.read(databaseHelperProvider);
    ref.read(syncServiceProvider);

    // Get last synced time from cursor
    final cursor = await _getCursor(dbHelper, 'sync_cursor_notes');

    if (cursor != null) {
      final parts = cursor.split('|');
      if (parts.length == 2) {
        _lastSynced = parts[0].replaceAll('T', ' ');
      }
    }

    // TODO(evomem): count what is actually pending from the cursor.
    // Until then this reads zero rather than a real figure.
    _pendingNotes = 0;
    _pendingDeletions = 0;

    if (mounted) setState(() {});
  }

  Future<String?> _getCursor(DatabaseHelper dbHelper, String key) async {
    final db = await dbHelper.database;
    final result = await db.query(
      'sync_state',
      where: 'key = ?',
      whereArgs: [key],
      limit: 1,
    );
    if (result.isEmpty) return null;
    return result.first['value'] as String?;
  }

  Future<void> _syncNow() async {
    final syncService = ref.read(syncServiceProvider.notifier);

    if (!syncService.isInitialized) {
      setState(() {
        _lastError = context.l10n.syncNotConfigured;
      });
      return;
    }

    setState(() {
      _isSyncing = true;
      _lastError = null;
    });

    try {
      // Both directions. Pressing sync means "make the two agree", and
      // until the pull existed this could only ever send (ADR-0034).
      final result = await syncService.sync();

      if (mounted) {
        setState(() {
          _isSyncing = false;
          if (result.success) {
            _lastSynced = DateTime.now()
                .toString()
                .substring(0, 16)
                .replaceAll('T', ' ');
            _pendingNotes = 0;
            _pendingDeletions = 0;
            _lastError = null;
            // What came back, not only what went. A note that vanished
            // because somebody deleted it elsewhere should not look like
            // the app losing it.
            final came = result.notesPulled + result.deletionsApplied;
            ScaffoldMessenger.of(context).showSnackBar(
              SnackBar(
                content: Text(
                  came == 0
                      ? AppLocalizations.of(context).noteSaved
                      : context.l10n.syncedCame(
                          result.notesPulled,
                          result.deletionsApplied,
                        ),
                ),
              ),
            );
          } else {
            _lastError = result.error;
            ScaffoldMessenger.of(context).showSnackBar(
              SnackBar(
                content: Text(
                  AppLocalizations.of(context)
                      .syncFailed(result.error ?? context.l10n.unknownError),
                ),
              ),
            );
          }
        });
      }
    } on Exception catch (e) {
      if (mounted) {
        setState(() {
          _isSyncing = false;
          _lastError = e.toString();
        });
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text(
              AppLocalizations.of(context).syncFailed(e.toString()),
            ),
          ),
        );
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context);

    return Scaffold(
      appBar: AppBar(
        title: Text(l10n.syncStatus),
        // BackTo, not a bare IconButton: it carries the label a screen
        // reader reads out, which this one had not.
        leading: BackTo(const NotesListRoute().location),
      ),
      body: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Card(
              key: const Key('sync_status_card'),
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      l10n.syncStatus,
                      key: const Key('sync_status_title'),
                      style: Theme.of(context).textTheme.titleLarge,
                    ),
                    const SizedBox(height: 16),
                    _StatusRow(
                      label: l10n.lastSyncedLabel,
                      value: _lastSynced != null
                          ? l10n.lastSynced(_lastSynced!)
                          : l10n.never,
                    ),
                    const SizedBox(height: 8),
                    _StatusRow(
                      label: l10n.pendingChanges,
                      value: l10n.pendingCounts(
                        _pendingNotes,
                        _pendingDeletions,
                      ),
                    ),
                    const SizedBox(height: 8),
                    _StatusRow(
                      label: l10n.status,
                      value: _isSyncing
                          ? l10n.syncing
                          : (_lastError != null ? l10n.error : l10n.idle),
                      valueStyle: _isSyncing
                          ? TextStyle(
                              color: Theme.of(context).colorScheme.primary,
                            )
                          : _lastError != null
                          ? TextStyle(
                              color: Theme.of(context).colorScheme.error,
                            )
                          : null,
                    ),
                    if (_lastError != null) ...[
                      const SizedBox(height: 8),
                      Text(
                        _lastError!,
                        style: TextStyle(
                          color: Theme.of(context).colorScheme.error,
                          fontSize: 12,
                        ),
                      ),
                    ],
                  ],
                ),
              ),
            ),
            const SizedBox(height: 24),
            SizedBox(
              width: double.infinity,
              child: ElevatedButton.icon(
                onPressed: _isSyncing ? null : _syncNow,
                icon: _isSyncing
                    ? const SizedBox(
                        width: 20,
                        height: 20,
                        child: CircularProgressIndicator(strokeWidth: 2),
                      )
                    : const Icon(Icons.sync),
                label: Text(_isSyncing ? l10n.syncing : l10n.syncNow),
                style: ElevatedButton.styleFrom(
                  padding: const EdgeInsets.symmetric(vertical: 16),
                ),
              ),
            ),
            const SizedBox(height: 24),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      l10n.syncConfiguration,
                      style: Theme.of(context).textTheme.titleLarge,
                    ),
                    const SizedBox(height: 16),
                    Text(
                      l10n.syncConfigureHint,
                      style: TextStyle(
                        color: Theme.of(context).colorScheme.onSurfaceVariant,
                      ),
                    ),
                    const SizedBox(height: 16),
                    Text(
                      l10n.syncExplained,
                      style: Theme.of(context).textTheme.bodySmall,
                    ),
                  ],
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _StatusRow extends StatelessWidget {
  const new({required this.label, required this.value, this.valueStyle});

  final String label;
  final String value;
  final TextStyle? valueStyle;

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisAlignment: MainAxisAlignment.spaceBetween,
      children: [
        Text(label, style: Theme.of(context).textTheme.bodyMedium),
        Text(
          value,
          style:
              valueStyle ??
              Theme.of(context).textTheme.bodyMedium
                  ?.copyWith(fontWeight: FontWeight.w500),
        ),
      ],
    );
  }
}

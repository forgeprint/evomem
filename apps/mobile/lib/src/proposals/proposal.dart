/// Something an agent suggested remembering, waiting for a person
/// (ADR-0013, ADR-0042).
///
/// It is not memory. Accepting it is what makes a note.
class Proposal {
  /// Creates a proposal.
  const new({
    required this.id,
    required this.projectId,
    required this.content,
    this.reason = '',
    this.proposedBy = '',
    this.proposedAt,
    this.tainted = false,
  });

  /// Reads one out of what `GET /proposals` answered, or null when the
  /// shape is not one this version can act on.
  static Proposal? fromJson(Object? raw) {
    if (raw is! Map<String, dynamic>) return null;
    final id = raw['id'];
    final content = raw['content'];
    if (id is! String || id.isEmpty || content is! String) return null;
    return Proposal(
      id: id,
      projectId: raw['project_id'] as String? ?? '',
      content: content,
      reason: raw['reason'] as String? ?? '',
      proposedBy: raw['proposed_by'] as String? ?? '',
      proposedAt: DateTime.tryParse(raw['proposed_at'] as String? ?? ''),
      tainted: raw['tainted'] == true,
    );
  }

  /// Identifies the proposal on the server.
  final String id;

  /// The project it would be filed under.
  final String projectId;

  /// The note it would become, word for word: there is no accepting with
  /// edits.
  final String content;

  /// Why the agent thought it worth keeping. For the person deciding; it is
  /// not carried into the note.
  final String reason;

  /// The client that asked, as it named itself. A label, not a credential.
  final String proposedBy;

  /// When it was proposed.
  final DateTime? proposedAt;

  /// The agent's own claim that this came from outside the project.
  final bool tainted;
}

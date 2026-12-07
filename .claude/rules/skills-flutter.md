---
paths:
  - "apps/**"
---

# Where the Dart, Flutter and accessibility skills do not apply here

`dart-senior-architect`, `flutter-mobile-engineer` and
`accessibility-specialist` are generic. Each row below is a place where one of
them contradicts a decision this repository has recorded, or assumes something
it does not have. The repository wins. Checked against the skills as installed
on 2026-10-08/09, on 2026-12-05.

The app already follows most of what they ask: Riverpod only, go_router with
parsed parameters, `flutter_secure_storage`, a pinned `very_good_analysis`,
infos fatal in CI, generated localisations.

## Scope

| The skill says | Here | Settled by |
| - | - | - |
| Flutter for web is out of scope; rows assume Android and iOS | The browser is the first target. `apps/web` is empty: the web app is `apps/mobile` built for web | ADR-0022, ADR-0026 |
| Auth gating is one `redirect` | There is no login, and none is to be invented. A token per device | ADR-0030 |
| No cleartext exception in ATS or the network security config; certificate pinning | The server has no TLS and its address is the user's. `NSAllowsArbitraryLoads` is set and recorded | ADR-0010, ADR-0031 |
| Work over a frame runs in `Isolate.run` | On the web sqlite runs on the UI isolate, an accepted cost | ADR-0022 |
| Release builds use `--obfuscate --split-debug-info`; store releases | There is no mobile release pipeline. Releases are the Go binaries | ADR-0017 |

## Structure

| The skill says | Here | Settled by |
| - | - | - |
| ADRs in `docs/decisions/`; state management recorded in one | `docs/adr/`. Riverpod is in use and has no ADR | — |
| A layer is a package; a pub workspace; `import_lint`, `dependency_validator` | One package. Layers are folders under `lib/src/`, held by ports and by `test/rules/rules_are_flutter_free_test.dart` | ADR-0022, ADR-0029 |
| Caret ranges on dependencies | Exact pins, moved by dependabot | ADR-0031 |
| A `build_verify` test for generated code | The only generator is gen-l10n; CI regenerates and diffs `lib/l10n` | `ci.yml` |
| No prebuilt binary in the repository | `web/sqlite3.wasm` and `web/sqflite_sw.js` are committed; the web store needs them | ADR-0022 |
| `riverpod_lint` as an analyzer plugin | Not installed; adding it is a decision | — |

## Tests and accessibility

These are not gates here. They are also not decisions against the skill: each
is work nobody has done, and doing it is a task to propose, not a rule to
enforce in passing.

| The skill says | Here |
| - | - |
| Golden tests on a pinned platform | None |
| `integration_test/` journeys on a device | None; CI runs no device |
| The four `meetsGuideline` checks on every screen | On one screen of ten |
| No string literal in a `Text` widget | About fifty, in English |

`accessibility-specialist` is written for authored HTML: axe-core, Lighthouse,
greps for `tabindex` and `outline: none`. There is no authored HTML here beyond
a 28-line `web/index.html`; the interface is Flutter widgets. The automated
accessibility check this repository has is `meetsGuideline` in widget tests.
The manual passes — keyboard, screen reader, zoom, contrast, target size —
still apply to the running app.

Tests use `test/sqflite_test_setup.dart` (`databaseFactoryFfiNoIsolate`); the
isolate factory and `testWidgets` do not mix.

# ADR-0050: the phone app is installed, not published

**Status:** accepted · **Date:** 2026-12-12

## Context

Phase 11 asked whether the phone app goes to TestFlight or Google Play. The
user chose, on 2026-12-12, neither: it is one person's app, installed on
their own phones from this repository. What is left is that a release build
has to be signable with the user's own key, and that the app is usable in
the language its user speaks.

## Decision

- **Android release signing reads `android/key.properties`** in the shape
  Flutter documents (docs.flutter.dev/deployment/android, read 2026-12-12).
  When the file is absent the release is signed with the debug key, so CI and
  a clone without a key still build. The file and any `.jks` or `.keystore`
  are in `android/.gitignore`. Checked by building both ways on 2026-12-12:
  with no key the APK's signer is `CN=Android Debug`, and with a throwaway
  key it is that key.
- **iOS is signed in Xcode with the user's own team.** Nothing for it is
  kept here.
- **Turkish beside English.** Every string a screen shows is in `app_en.arb`
  and `app_tr.arb`. A test refuses an English key with no Turkish one. The
  phone's own language decides which is used.
- **The four accessibility checks a widget test can make run on every
  screen.** They found two real faults: a back button a screen reader could
  not name, and red text below WCAG's 4.5:1 contrast.

## Costs

- **The first install decides the key.** A debug-signed build and a build
  signed with the user's key cannot replace each other: Android refuses an
  update from a different signer. Switching means uninstalling, which takes
  the phone's local notes with it unless they were synced first.
- **A lost key is a lost upgrade path**, for the same reason. The key lives
  with the user, not here, and this repository cannot back it up.
- **iOS signing expires.** On a free Apple account the app stops opening
  after a few days (commonly reported as seven; not checked against Apple's
  documentation) until it is installed again.
- **The Turkish was written here and read by nobody else yet.** It is plain,
  but no native speaker has checked it on a screen.
- **The accessibility checks are the automatic ones.** A screen reader
  walking the app, larger text and keyboard use are not tested, and passing
  these four is not conformance.
- **Background recording and the share menu are not built.** Both need a
  device to be checked on, and none was available.

# Putting the app on your own phone

There is no store listing (ADR-0050). The app is installed from this
repository onto a phone you own, with the tools Flutter already uses.

## Android

A release build is signed with your own key when `apps/mobile/android/key.properties`
names one, and with the debug key when it does not.

Make a key once, and keep it somewhere that is backed up. An update signed
with a different key will not install over the app, so losing the key means
uninstalling, and the notes on the phone go with it unless they were synced:

```sh
keytool -genkey -v -keystore ~/upload-keystore.jks -keyalg RSA \
        -storetype JKS -keysize 2048 -validity 10000 -alias upload
```

Then `apps/mobile/android/key.properties`, which git ignores:

```properties
storePassword=<the password you chose>
keyPassword=<the password you chose>
keyAlias=upload
storeFile=/Users/<you>/upload-keystore.jks
```

The command and the file are Flutter's own
(docs.flutter.dev/deployment/android, read 2026-12-12). Build and install
with the phone plugged in and USB debugging on:

```sh
cd apps/mobile
flutter build apk --release
flutter install --release
```

To check which key signed a build:
`$ANDROID_HOME/build-tools/<version>/apksigner verify --print-certs build/app/outputs/flutter-apk/app-release.apk`.

The first install decides the key. A build made before `key.properties`
existed is signed with the debug key, and the one after it will not install
over it: uninstall first. The notes on the phone go with the app, so sync
before you do.

## iPhone

Open `apps/mobile/ios/Runner.xcworkspace` in Xcode, pick your own team under
Signing & Capabilities, connect the phone, and run. How long the signature
lasts depends on the Apple account; a free account's is commonly reported as
seven days, which was not checked against Apple's documentation. Nothing
for it is kept in this repository.

Not tried yet for either platform on a real device.

# Releasing the apps

No store account or signing key exists yet. These are the steps once they do.

Every release build needs the address of the server; without it the app looks for one on the same machine:

```sh
flutter build <target> --release --dart-define=API_URL=https://api.example.com
```

The version comes from `version:` in `app/pubspec.yaml` (`name+build`). Stores need a higher build number each upload.

## Android (Google Play)

1. Create a Play Console account.
2. Create the upload key and keep it, with its passwords, somewhere safe outside the repository:

   ```sh
   keytool -genkey -v -keystore ~/distributor-upload.jks -keyalg RSA -keysize 2048 -validity 10000 -alias upload
   ```

3. Write `app/android/key.properties` (git-ignored):

   ```properties
   storePassword=...
   keyPassword=...
   keyAlias=upload
   storeFile=/absolute/path/to/distributor-upload.jks
   ```

4. `flutter build appbundle --release --dart-define=API_URL=...` and upload `build/app/outputs/bundle/release/app-release.aab`.

Without `key.properties` a release build still works, signed with the debug key. Play refuses it.

## iOS and macOS (App Store)

1. Join the Apple Developer Program.
2. Open `app/ios/Runner.xcworkspace` (and `app/macos/Runner.xcworkspace`) in Xcode, pick your team under
   *Signing & Capabilities*, and leave signing automatic. The bundle id is `com.sabadia.distributor`.
3. `flutter build ipa --release --dart-define=API_URL=...`, then upload with Xcode or Transporter.

## Windows, Linux and web

`flutter build windows|linux|web --release --dart-define=API_URL=...`. The web build is static files;
the server must list its address in `APP_CORS_ORIGINS`.

## Still to prepare before publishing

Store listing text and screenshots, a privacy policy address, the data safety and app privacy forms,
a Windows code-signing certificate, and app icons of the client's choosing.

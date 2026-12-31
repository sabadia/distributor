# Distributor app

Flutter app for Android, iOS, web and desktop. `flutter pub get`, then `flutter run --dart-define=API_URL=http://localhost:8080` (the default).
An Android emulator reaches the host at `http://10.0.2.2:8080`.

The API client in `lib/api/generated` is built from `../api/openapi.json` by `tool/generate_api.sh`.

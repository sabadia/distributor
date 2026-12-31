// Runs the generated client against a real server. Skipped unless its address is given:
//   flutter test test/live_api_test.dart --dart-define=LIVE_API=http://127.0.0.1:8080 \
//     --dart-define=LIVE_PHONE=... --dart-define=LIVE_PASSWORD=...
import 'package:dio/dio.dart';
import 'package:distributor/auth/session_client.dart';
import 'package:flutter_test/flutter_test.dart';

import 'support/fake_server.dart';

const _url = String.fromEnvironment('LIVE_API');
const _phone = String.fromEnvironment('LIVE_PHONE');
const _password = String.fromEnvironment('LIVE_PASSWORD');

void main() {
  test('sign in, restore on a new start, sign out', () async {
    final tokens = MemoryTokenStore();
    SessionClient start() => SessionClient(Dio(BaseOptions(baseUrl: _url)), tokens);

    await start().signIn(phone: _phone, password: _password, device: 'live test');
    final first = tokens.token;
    // A new client has no access token, so this goes through a real refresh.
    final user = await start().restore();
    expect(user?.memberships.single.roles, ['owner']);
    expect(tokens.token, isNot(first));

    await start().signOut();
    expect(tokens.token, isNull);
  }, skip: _url.isEmpty ? 'LIVE_API is not set' : false);
}

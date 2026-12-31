import 'package:dio/dio.dart';
import 'package:distributor/auth/session_client.dart';
import 'package:flutter_test/flutter_test.dart';

import 'support/fake_server.dart';

void main() {
  late FakeServer server;
  late MemoryTokenStore tokens;
  late int ended;
  late SessionClient client;

  setUp(() async {
    server = FakeServer();
    tokens = MemoryTokenStore();
    ended = 0;
    client = SessionClient(server.dio(), tokens, onSessionEnded: () => ended++);
    await client.signIn(phone: '01700000001', password: FakeServer.password, device: 'test');
  });

  test('expired access is renewed once for concurrent requests', () async {
    server.expireAccess();
    final users = await Future.wait([client.me(), client.me(), client.me()]);
    expect(users.map((u) => u.name), everyElement('Test Owner'));
    expect(server.refreshes, 1);
    expect(tokens.token, 'refresh-2');
  });

  test('a refused refresh ends the session', () async {
    server.revoke();
    await expectLater(client.me(), throwsA(isA<DioException>().having((e) => e.error, 'error', isA<SessionEnded>())));
    expect(tokens.token, isNull);
    expect(ended, 1);
  });

  test('a dropped connection does not end the session', () async {
    server.offline = true;
    await expectLater(client.me(), throwsA(isA<DioException>()));
    expect(tokens.token, 'refresh-1');
    expect(ended, 0);
  });

  test('signing out offline still forgets the token', () async {
    server.offline = true;
    await client.signOut();
    expect(tokens.token, isNull);
  });
}

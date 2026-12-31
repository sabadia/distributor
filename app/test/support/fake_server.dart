import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:distributor/auth/token_store.dart';

class MemoryTokenStore implements TokenStore {
  MemoryTokenStore([this.token]);

  String? token;

  @override
  Future<String?> read() async => token;

  @override
  Future<void> write(String value) async => token = value;

  @override
  Future<void> clear() async => token = null;
}

/// Follows the API contract: refresh tokens work once and access tokens can expire.
class FakeServer implements HttpClientAdapter {
  static const password = 'correct horse';

  bool offline = false;
  int refreshes = 0;
  int _issued = 0;
  String _refresh = 'refresh-0';
  String? _access;

  /// Makes the current access token stop working.
  void expireAccess() => _access = null;

  /// Ends the session, as a revoked or reused refresh token does.
  void revoke() {
    _access = null;
    _refresh = 'revoked';
  }

  Dio dio() => Dio(BaseOptions(baseUrl: 'http://api.test'))..httpClientAdapter = this;

  @override
  Future<ResponseBody> fetch(RequestOptions options, Stream<Uint8List>? requestStream, Future<void>? cancel) async {
    if (offline) throw DioException.connectionError(requestOptions: options, reason: 'offline');
    final bytes = requestStream == null ? <int>[] : await requestStream.expand((chunk) => chunk).toList();
    final body = bytes.isEmpty ? <String, Object?>{} : jsonDecode(utf8.decode(bytes)) as Map<String, Object?>;

    switch (options.path) {
      case '/auth/login':
        return body['password'] == password ? _tokens() : _reply(401);
      case '/auth/refresh':
        refreshes++;
        return body['refresh_token'] == _refresh ? _tokens() : _reply(401);
      case '/auth/logout':
        revoke();
        return _reply(204);
      case '/me':
        if (_access == null || options.headers['Authorization'] != 'Bearer $_access') return _reply(401);
        return _reply(200, {
          'id': '00000000-0000-0000-0000-000000000001',
          'name': 'Test Owner',
          'phone': '+8801700000001',
          'memberships': [
            {
              'tenant_id': '00000000-0000-0000-0000-000000000002',
              'tenant_name': 'Alpha',
              'roles': ['owner'],
            },
          ],
        });
      default:
        return _reply(404);
    }
  }

  ResponseBody _tokens() {
    _issued++;
    _access = 'access-$_issued';
    _refresh = 'refresh-$_issued';
    return _reply(200, {'access_token': _access, 'refresh_token': _refresh, 'expires_in': 900});
  }

  ResponseBody _reply(int status, [Object? body]) => ResponseBody.fromString(
    body == null ? '' : jsonEncode(body),
    status,
    headers: {
      if (body != null) Headers.contentTypeHeader: [Headers.jsonContentType],
    },
  );

  @override
  void close({bool force = false}) {}
}

import 'package:dio/dio.dart';

import '../api/generated/exports.dart';
import 'token_store.dart';

/// The server said the session is over.
class SessionEnded implements Exception {
  const SessionEnded();
}

/// The signed-in connection to the API. It adds the access token to requests and
/// renews it when it expires. Only the server can end a session: a dropped
/// connection never signs anyone out.
class SessionClient {
  SessionClient(this.dio, this._tokens, {this._onSessionEnded}) {
    dio.interceptors.add(InterceptorsWrapper(onRequest: _authorize, onError: _renewAndRetry));
  }

  static const _retried = 'retried';

  final Dio dio;
  final TokenStore _tokens;
  final void Function()? _onSessionEnded;
  late final _auth = AuthClient(dio);

  String? _access;
  Future<void>? _renewing;

  Future<void> signIn({required String phone, required String password, required String device}) async {
    final tokens = await _auth.login(
      body: LoginInputBody$Request(phone: phone, password: password, device: device),
    );
    _access = tokens.accessToken;
    await _tokens.write(tokens.refreshToken);
  }

  /// The signed-in user, or null when nobody is signed in on this device.
  Future<MeOutputBody$Response?> restore() async {
    if (await _tokens.read() == null) return null;
    try {
      return await me();
    } on DioException catch (e) {
      if (e.error is SessionEnded || e.response?.statusCode == 401) return null;
      rethrow;
    }
  }

  Future<MeOutputBody$Response> me() => _auth.getMe();

  /// Signs out on this device even when the server cannot be told.
  Future<void> signOut() async {
    final refresh = await _tokens.read();
    _access = null;
    await _tokens.clear();
    if (refresh == null) return;
    try {
      await _auth.logout(body: RefreshInputBody$Request(refreshToken: refresh));
    } on DioException {
      // The token is gone from this device and expires on the server.
    }
  }

  bool _isAuthPath(RequestOptions options) => options.path.startsWith('/auth/');

  void _authorize(RequestOptions options, RequestInterceptorHandler handler) {
    if (!_isAuthPath(options) && _access != null) options.headers['Authorization'] = 'Bearer $_access';
    handler.next(options);
  }

  Future<void> _renewAndRetry(DioException error, ErrorInterceptorHandler handler) async {
    final request = error.requestOptions;
    if (error.response?.statusCode != 401 || _isAuthPath(request) || request.extra[_retried] == true) {
      return handler.next(error);
    }
    try {
      // Another request may have renewed the token while this one was in flight.
      if (request.headers['Authorization'] == 'Bearer $_access' || _access == null) await _renew();
      request.extra[_retried] = true;
      handler.resolve(await dio.fetch(request));
    } on SessionEnded catch (e) {
      handler.next(DioException(requestOptions: request, response: error.response, error: e));
    } on DioException catch (e) {
      handler.next(e);
    }
  }

  /// Refresh tokens work once, so concurrent callers share one renewal.
  Future<void> _renew() => _renewing ??= _renewOnce().whenComplete(() => _renewing = null);

  Future<void> _renewOnce() async {
    final refresh = await _tokens.read();
    if (refresh == null) throw const SessionEnded();
    try {
      final tokens = await _auth.refreshToken(body: RefreshInputBody$Request(refreshToken: refresh));
      _access = tokens.accessToken;
      await _tokens.write(tokens.refreshToken);
    } on DioException catch (e) {
      if (e.response?.statusCode != 401) rethrow;
      _access = null;
      await _tokens.clear();
      _onSessionEnded?.call();
      throw const SessionEnded();
    }
  }
}

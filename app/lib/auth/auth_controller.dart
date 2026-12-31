import 'package:dio/dio.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../api/generated/exports.dart';
import 'session_client.dart';
import 'token_store.dart';

const _apiUrl = String.fromEnvironment('API_URL', defaultValue: 'http://localhost:8080');

final dioProvider = Provider<Dio>(
  (ref) => Dio(
    BaseOptions(
      baseUrl: _apiUrl,
      connectTimeout: const Duration(seconds: 15),
      receiveTimeout: const Duration(seconds: 30),
    ),
  ),
);

final tokenStoreProvider = Provider<TokenStore>((ref) => const SecureTokenStore());

final sessionClientProvider = Provider<SessionClient>(
  (ref) => SessionClient(
    ref.watch(dioProvider),
    ref.watch(tokenStoreProvider),
    onSessionEnded: () => ref.read(authProvider.notifier).sessionEnded(),
  ),
);

/// The signed-in user; null when signed out.
final authProvider = AsyncNotifierProvider<AuthController, MeOutputBody$Response?>(
  AuthController.new,
  // The person retries, from a button.
  retry: (_, _) => null,
);

enum SignInFailure { wrongCredentials, tooManyAttempts, offline, unexpected }

class AuthController extends AsyncNotifier<MeOutputBody$Response?> {
  SessionClient get _client => ref.read(sessionClientProvider);

  @override
  Future<MeOutputBody$Response?> build() => _client.restore();

  Future<SignInFailure?> signIn(String phone, String password) async {
    try {
      await _client.signIn(phone: phone, password: password, device: kIsWeb ? 'web' : defaultTargetPlatform.name);
      state = AsyncData(await _client.me());
      return null;
    } on DioException catch (e) {
      return switch (e.response?.statusCode) {
        401 => SignInFailure.wrongCredentials,
        429 => SignInFailure.tooManyAttempts,
        null => SignInFailure.offline,
        _ => SignInFailure.unexpected,
      };
    }
  }

  Future<void> signOut() async {
    await _client.signOut();
    state = const AsyncData(null);
  }

  void sessionEnded() => state = const AsyncData(null);
}

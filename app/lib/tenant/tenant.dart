import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../api/generated/api.dart';
import '../auth/auth_controller.dart';
import '../settings/settings.dart';

/// The typed API over the signed-in connection.
final apiProvider = Provider<Api>((ref) => Api(ref.watch(sessionClientProvider).dio));

const _key = 'tenant';

/// The distributor being worked in: the one last chosen, else the first.
final tenantIdProvider = NotifierProvider<SelectedTenant, String?>(SelectedTenant.new);

class SelectedTenant extends Notifier<String?> {
  @override
  String? build() {
    final memberships = ref.watch(authProvider).value?.memberships ?? const [];
    final saved = ref.watch(preferencesProvider).getString(_key);
    if (memberships.any((m) => m.tenantId == saved)) return saved;
    return memberships.isEmpty ? null : memberships.first.tenantId;
  }

  Future<void> choose(String id) async {
    await ref.read(preferencesProvider).setString(_key, id);
    state = id;
  }
}

/// The selected distributor and what the user may do there.
final tenantProvider = FutureProvider<TenantOutputBody$Response?>((ref) async {
  final id = ref.watch(tenantIdProvider);
  if (id == null) return null;
  return ref.watch(apiProvider).tenant.getTenant(xTenantId: id);
}, retry: (_, _) => null);

/// False until the server has said otherwise.
final canProvider = Provider.family<bool, String>(
  (ref, permission) => ref.watch(tenantProvider).value?.permissions.contains(permission) ?? false,
);

/// The server's own explanation of a refused request, if it gave one.
String? refusalDetail(Object error) {
  if (error is! DioException) return null;
  final data = error.response?.data;
  return data is Map && data['detail'] is String ? data['detail'] as String : null;
}

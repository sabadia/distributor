import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../tenant/tenant.dart';
import 'resources.dart';

/// One kind of record in the selected distributor.
final recordsProvider = FutureProvider.autoDispose.family<List<Record>, String>((ref, id) async {
  final tenant = ref.watch(tenantIdProvider);
  if (tenant == null) return const [];
  return resourceById(id).list(ref.watch(apiProvider), tenant);
}, retry: (_, _) => null);

import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../api/generated/api.dart';
import '../tenant/tenant.dart';

final stockProvider = FutureProvider.autoDispose<List<HoldingBody>>((ref) async {
  final tenant = ref.watch(tenantIdProvider);
  if (tenant == null) return const [];
  return (await ref.watch(apiProvider).tenant.listStock(xTenantId: tenant)).items;
}, retry: (_, _) => null);

final documentsProvider = FutureProvider.autoDispose<List<DocumentBody>>((ref) async {
  final tenant = ref.watch(tenantIdProvider);
  if (tenant == null) return const [];
  return (await ref.watch(apiProvider).tenant.listDocuments(xTenantId: tenant)).items;
}, retry: (_, _) => null);

final statementProvider = FutureProvider.autoDispose.family<List<StatementBody>, String>((ref, company) async {
  final tenant = ref.watch(tenantIdProvider);
  if (tenant == null) return const [];
  return (await ref.watch(apiProvider).tenant.companyStatement(xTenantId: tenant, id: company)).items;
}, retry: (_, _) => null);

/// Everything a posted document can change.
final offersProvider = FutureProvider.autoDispose<List<SchemeBody>>((ref) async {
  final tenant = ref.watch(tenantIdProvider);
  if (tenant == null) return const [];
  return (await ref.watch(apiProvider).tenant.listSchemes(xTenantId: tenant)).items;
}, retry: (_, _) => null);

void refreshBooks(WidgetRef ref) {
  ref.invalidate(offersProvider);
  ref.invalidate(stockProvider);
  ref.invalidate(documentsProvider);
  ref.invalidate(statementProvider);
}

import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../api/generated/api.dart';
import '../books/books_data.dart';
import '../books/document_form.dart';
import '../l10n/app_localizations.dart';
import '../masters/records.dart';
import '../masters/resources.dart';
import '../tenant/tenant.dart';
import '../widgets.dart';

String _day(DateTime d) => d.toIso8601String().substring(0, 10);

DocumentForm offerForm(AppLocalizations l) => DocumentForm(
  title: l.newOffer,
  dateKey: 'from',
  parts: [
    Part('product_id', l.product, Input.product),
    Part('name', l.name, Input.text),
    Part('min_quantity', l.fromPieces, Input.count),
    Part('unit_price', l.offerPrice, Input.money, required: false),
    Part('cash_off', l.cashOff, Input.money, required: false),
    Part('funded_by', l.paidBy, Input.funder),
    Part('to', l.lastDay, Input.day),
  ],
  send: (api, tenant, body) async =>
      api.tenant.createScheme(xTenantId: tenant, body: SchemeFields$Request.fromJson(body)),
);

/// Quantity prices and cash offers.
class OffersScreen extends ConsumerWidget {
  const OffersScreen({super.key});

  Future<void> _stop(BuildContext context, WidgetRef ref, String id) async {
    final l10n = AppLocalizations.of(context);
    try {
      await ref
          .read(apiProvider)
          .tenant
          .endScheme(
            xTenantId: ref.read(tenantIdProvider)!,
            id: id,
            // Yesterday as the last day stops it at once.
            body: EndSchemeInputBody$Request(lastDay: _day(DateTime.now().subtract(const Duration(days: 1)))),
          );
      ref.invalidate(offersProvider);
    } on DioException catch (e) {
      if (context.mounted) showMessage(context, refusalDetail(e) ?? l10n.offline);
    }
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context);
    final canWrite = ref.watch(canProvider('prices.write'));
    final products = {
      for (final p in ref.watch(recordsProvider('products')).value ?? const <Record>[]) p['id']: p['name'],
    };
    final today = _day(DateTime.now());

    return Scaffold(
      appBar: AppBar(title: Text(l10n.offers)),
      floatingActionButton: canWrite
          ? FloatingActionButton.extended(
              onPressed: () => Navigator.of(context).push(MaterialPageRoute<void>(builder: (_) => offerForm(l10n))),
              icon: const Icon(Icons.add),
              label: Text(l10n.newOffer),
            )
          : null,
      body: Narrow(
        child: Loaded(
          ref.watch(offersProvider),
          onRetry: () => ref.invalidate(offersProvider),
          builder: (offers) => offers.isEmpty
              ? Center(child: Text(l10n.homeEmpty))
              : ListView.builder(
                  padding: const EdgeInsets.only(bottom: 88),
                  itemCount: offers.length,
                  itemBuilder: (context, index) {
                    final offer = offers[index];
                    final running = offer.to.compareTo(today) >= 0;
                    return ListTile(
                      title: Text('${products[offer.productId] ?? ''} · ${offer.name}'),
                      subtitle: Text(
                        [
                          if (offer.unitPrice case final price?)
                            l10n.priceFrom(price, offer.minQuantity)
                          else
                            l10n.cashOffEvery(offer.cashOff ?? '', offer.minQuantity),
                          '${offer.from} – ${offer.to}',
                        ].join('\n'),
                      ),
                      trailing: canWrite && running
                          ? TextButton(onPressed: () => _stop(context, ref, offer.id), child: Text(l10n.stopOffer))
                          : null,
                    );
                  },
                ),
        ),
      ),
    );
  }
}

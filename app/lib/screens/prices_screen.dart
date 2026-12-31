import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../api/generated/api.dart';
import '../l10n/app_localizations.dart';
import '../masters/records.dart';
import '../masters/resources.dart';
import '../tenant/tenant.dart';
import '../widgets.dart';
import 'offers_screen.dart';

final pricesProvider = FutureProvider.autoDispose<List<PriceBody>>((ref) async {
  final tenant = ref.watch(tenantIdProvider);
  if (tenant == null) return const [];
  return (await ref.watch(apiProvider).tenant.listPrices(xTenantId: tenant)).prices;
}, retry: (_, _) => null);

/// Money is shown to the paisa; the server keeps more places.
String _taka(String amount) => double.parse(amount).toStringAsFixed(2);

/// Today's prices. Cost and margin appear only when the server sends them.
class PricesScreen extends ConsumerWidget {
  const PricesScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context);
    final canWrite = ref.watch(canProvider('prices.write'));

    void setRate() => Navigator.of(context).push(MaterialPageRoute<void>(builder: (_) => const RateForm()));

    return Scaffold(
      appBar: AppBar(
        title: Text(l10n.prices),
        actions: [
          IconButton(
            icon: const Icon(Icons.local_offer_outlined),
            tooltip: l10n.offers,
            onPressed: () => Navigator.of(context).push(MaterialPageRoute<void>(builder: (_) => const OffersScreen())),
          ),
        ],
      ),
      floatingActionButton: canWrite
          ? FloatingActionButton.extended(onPressed: setRate, icon: const Icon(Icons.add), label: Text(l10n.newRate))
          : null,
      body: Narrow(
        child: Loaded(
          ref.watch(pricesProvider),
          onRetry: () => ref.invalidate(pricesProvider),
          builder: (prices) => prices.isEmpty
              ? Center(child: Text(l10n.homeEmpty))
              : ListView.builder(
                  padding: const EdgeInsets.only(bottom: 88),
                  itemCount: prices.length,
                  itemBuilder: (context, index) {
                    final price = prices[index];
                    final costs = price.costs;
                    return ListTile(
                      title: Text(price.name),
                      subtitle: Text(
                        [
                          l10n.piecesPerPack(price.packSize, price.packName),
                          if (price.freeQty > 0) l10n.buyGetFree(price.buyQty, price.freeQty),
                          if (costs != null) l10n.costAndMargin(_taka(costs.cost), _taka(costs.margin)),
                        ].join('\n'),
                      ),
                      trailing: Text('৳${price.shopPrice}', style: Theme.of(context).textTheme.titleMedium),
                    );
                  },
                ),
        ),
      ),
    );
  }
}

class RateForm extends ConsumerStatefulWidget {
  const RateForm({super.key});

  @override
  ConsumerState<RateForm> createState() => _RateFormState();
}

class _RateFormState extends ConsumerState<RateForm> {
  final _form = GlobalKey<FormState>();
  final _values = <String, String>{};
  String? _product;
  String _per = 'piece';
  bool _busy = false;

  Future<void> _save() async {
    if (_busy || !_form.currentState!.validate()) return;
    final l10n = AppLocalizations.of(context);
    final body = NewRate$Request.fromJson({
      'per': _per,
      for (final MapEntry(:key, :value) in _values.entries)
        if (value.isNotEmpty) key: key.endsWith('_qty') ? int.parse(value) : value,
    });
    setState(() => _busy = true);
    try {
      await ref
          .read(apiProvider)
          .tenant
          .setProductRate(xTenantId: ref.read(tenantIdProvider)!, id: _product!, body: body);
      ref.invalidate(pricesProvider);
      if (mounted) Navigator.of(context).pop();
    } on DioException catch (e) {
      if (!mounted) return;
      setState(() => _busy = false);
      showMessage(context, refusalDetail(e) ?? l10n.offline);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context);
    final products = ref.watch(recordsProvider('products')).value ?? const <Record>[];

    Widget number(String key, String label, {bool required = false, bool whole = false}) => TextFormField(
      decoration: InputDecoration(labelText: label),
      keyboardType: TextInputType.numberWithOptions(decimal: !whole),
      onChanged: (text) => _values[key] = text.trim(),
      validator: (text) {
        final entered = (text ?? '').trim();
        if (entered.isEmpty) return required ? l10n.fieldRequired : null;
        final ok = whole ? int.tryParse(entered) != null : double.tryParse(entered) != null;
        return ok ? null : l10n.notANumber;
      },
    );

    return Scaffold(
      appBar: AppBar(title: Text(l10n.newRate)),
      body: Narrow(
        width: 560,
        child: Form(
          key: _form,
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              spacing: 16,
              children: [
                DropdownButtonFormField<String>(
                  initialValue: _product,
                  isExpanded: true,
                  decoration: InputDecoration(labelText: l10n.product),
                  items: [
                    for (final p in products)
                      DropdownMenuItem(value: p['id']! as String, child: Text(p['name']! as String)),
                  ],
                  onChanged: (id) => _product = id,
                  validator: (id) => id == null ? l10n.fieldRequired : null,
                ),
                number('amount', l10n.rate, required: true),
                SegmentedButton<String>(
                  segments: [
                    ButtonSegment(value: 'piece', label: Text(l10n.perPiece)),
                    ButtonSegment(value: 'pack', label: Text(l10n.perPack)),
                  ],
                  selected: {_per},
                  onSelectionChanged: (chosen) => setState(() => _per = chosen.first),
                ),
                number('cash_off', l10n.cashOff),
                number('buy_qty', l10n.buyQuantity, whole: true),
                number('free_qty', l10n.freeQuantity, whole: true),
                number('shop_price', l10n.fixedShopPrice),
                FilledButton(onPressed: _busy ? null : _save, child: Text(l10n.save)),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

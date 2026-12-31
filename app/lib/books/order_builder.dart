import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../api/generated/api.dart';
import '../l10n/app_localizations.dart';
import '../masters/records.dart';
import '../masters/resources.dart';
import '../screens/prices_screen.dart';
import '../widgets.dart';
import 'books_data.dart';

/// Works out what to order from a company for an amount of money. Nothing is saved.
class OrderBuilder extends ConsumerStatefulWidget {
  const OrderBuilder({super.key});

  @override
  ConsumerState<OrderBuilder> createState() => _OrderBuilderState();
}

class _OrderBuilderState extends ConsumerState<OrderBuilder> {
  String? _company;
  double _money = 0;

  /// Packs ordered by product.
  final _packs = <String, int>{};

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context);
    final companies = ref.watch(recordsProvider('companies')).value ?? const <Record>[];
    final company = _company ?? companies.firstOrNull?['id'] as String?;
    final prices = {for (final p in ref.watch(pricesProvider).value ?? const <PriceBody>[]) p.productId: p};
    final stock = <String, int>{};
    for (final h in ref.watch(stockProvider).value ?? const <HoldingBody>[]) {
      if (h.bucket == 'saleable') stock[h.productId] = (stock[h.productId] ?? 0) + h.quantity;
    }
    // Only products with a known cost can be planned.
    final products = [
      for (final r in ref.watch(recordsProvider('products')).value ?? const <Record>[])
        if (r['company_id'] == company && prices[r['id']]?.costs != null) r,
    ];

    double packCost(Record product) =>
        double.parse(prices[product['id']]!.costs!.cost) * (product['pack_size']! as int);

    var total = 0.0;
    var grams = 0.0;
    for (final product in products) {
      final packs = _packs[product['id']] ?? 0;
      total += packs * packCost(product);
      grams += packs * (product['pack_size']! as int) * (double.tryParse('${product['weight_grams']}') ?? 0);
    }
    final left = _money - total;

    return Scaffold(
      appBar: AppBar(title: Text(l10n.planOrder)),
      body: Narrow(
        child: Column(
          children: [
            Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                spacing: 12,
                children: [
                  DropdownButtonFormField<String>(
                    key: ValueKey('$company:${companies.length}'),
                    initialValue: company,
                    isExpanded: true,
                    decoration: InputDecoration(labelText: l10n.company),
                    items: [
                      for (final c in companies)
                        DropdownMenuItem(value: c['id']! as String, child: Text(c['name']! as String)),
                    ],
                    onChanged: (id) => setState(() {
                      _company = id;
                      _packs.clear();
                    }),
                  ),
                  TextFormField(
                    decoration: InputDecoration(labelText: l10n.moneyToSend),
                    keyboardType: const TextInputType.numberWithOptions(decimal: true),
                    onChanged: (text) => setState(() => _money = double.tryParse(text.trim()) ?? 0),
                  ),
                  Text(
                    [
                      l10n.orderTotal(total.toStringAsFixed(2)),
                      left < 0 ? l10n.overBy((-left).toStringAsFixed(2)) : l10n.leftOver(left.toStringAsFixed(2)),
                      if (grams > 0) l10n.kilograms((grams / 1000).toStringAsFixed(1)),
                    ].join(' · '),
                    style: Theme.of(context).textTheme.titleMedium,
                  ),
                ],
              ),
            ),
            const Divider(height: 1),
            Expanded(
              child: products.isEmpty
                  ? Center(child: Text(l10n.homeEmpty))
                  // Built whole, so a row keeps what was typed while scrolled away.
                  : SingleChildScrollView(
                      child: Column(
                        children: [
                          for (final product in products)
                            ListTile(
                              key: ValueKey(product['id']),
                              title: Text(product['name']! as String),
                              subtitle: Text(
                                l10n.packCostAndStock(
                                  packCost(product).toStringAsFixed(2),
                                  '${product['pack_name']}',
                                  (stock[product['id']] ?? 0) ~/ (product['pack_size']! as int),
                                ),
                              ),
                              trailing: SizedBox(
                                width: 88,
                                child: TextFormField(
                                  decoration: InputDecoration(labelText: '${product['pack_name']}'),
                                  keyboardType: TextInputType.number,
                                  onChanged: (text) =>
                                      setState(() => _packs[product['id']! as String] = int.tryParse(text.trim()) ?? 0),
                                ),
                              ),
                            ),
                        ],
                      ),
                    ),
            ),
          ],
        ),
      ),
    );
  }
}

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../l10n/app_localizations.dart';
import '../masters/records.dart';
import '../masters/resources.dart';
import '../tenant/tenant.dart';
import '../widgets.dart';
import 'books_data.dart';
import 'documents.dart';
import 'order_builder.dart';

/// Money is shown to the paisa; the server keeps more places.
String _taka(String amount) {
  final value = double.parse(amount);
  return '${value < 0 ? '−' : ''}৳${value.abs().toStringAsFixed(2)}';
}

String kindName(AppLocalizations l, String kind) => switch (kind) {
  'purchase' => l.kindPurchase,
  'payment' => l.kindPayment,
  'purchase_return' => l.kindReturn,
  'adjustment' => l.adjustStock,
  'stock_move' => l.moveStock,
  'reversal' => l.kindReversal,
  _ => kind,
};

Map<Object?, Record> _byId(WidgetRef ref, String resource) => {
  for (final r in ref.watch(recordsProvider(resource)).value ?? const <Record>[]) r['id']: r,
};

void _open(BuildContext context, Widget form) =>
    Navigator.of(context).push(MaterialPageRoute<void>(builder: (_) => form));

/// Stock on hand, each company's account, and the documents behind both.
class BooksScreen extends ConsumerWidget {
  const BooksScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context);
    final ledger = ref.watch(canProvider('ledger.read'));
    final tabs = [
      if (ref.watch(canProvider('stock.read'))) (l10n.stock, const _Stock()),
      if (ledger) (l10n.companyAccount, const _Account()),
      if (ledger) (l10n.documents, const _Documents()),
    ];
    final actions = [
      if (ref.watch(canProvider('costs.read')) && ref.watch(canProvider('stock.read')))
        (l10n.planOrder, const OrderBuilder() as Widget),
      if (ref.watch(canProvider('purchases.write'))) (l10n.newPurchase, purchaseForm(l10n)),
      if (ref.watch(canProvider('payments.write'))) (l10n.newPayment, paymentForm(l10n)),
      if (ref.watch(canProvider('purchases.write'))) (l10n.newReturn, returnForm(l10n)),
      if (ref.watch(canProvider('stock.move'))) (l10n.moveStock, moveForm(l10n)),
      if (ref.watch(canProvider('stock.adjust'))) (l10n.adjustStock, adjustForm(l10n)),
    ];
    if (tabs.isEmpty) return const Scaffold();

    return DefaultTabController(
      length: tabs.length,
      child: Scaffold(
        appBar: AppBar(
          title: Text(l10n.books),
          bottom: TabBar(tabs: [for (final (title, _) in tabs) Tab(text: title)]),
        ),
        floatingActionButton: actions.isEmpty
            ? null
            : MenuAnchor(
                menuChildren: [
                  for (final (title, form) in actions)
                    MenuItemButton(onPressed: () => _open(context, form), child: Text(title)),
                ],
                builder: (context, menu, _) => FloatingActionButton.extended(
                  onPressed: () => menu.isOpen ? menu.close() : menu.open(),
                  icon: const Icon(Icons.add),
                  label: Text(l10n.newEntry),
                ),
              ),
        body: TabBarView(children: [for (final (_, view) in tabs) Narrow(child: view)]),
      ),
    );
  }
}

Widget _rows(AppLocalizations l, int count, Widget Function(int) row) => count == 0
    ? Center(child: Text(l.homeEmpty))
    : ListView.builder(
        padding: const EdgeInsets.only(bottom: 88),
        itemCount: count,
        itemBuilder: (_, index) => row(index),
      );

class _Stock extends ConsumerWidget {
  const _Stock();

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context);
    final products = _byId(ref, 'products');
    final godowns = _byId(ref, 'godowns');
    return Loaded(
      ref.watch(stockProvider),
      onRetry: () => ref.invalidate(stockProvider),
      builder: (items) => _rows(l10n, items.length, (index) {
        final held = items[index];
        final product = products[held.productId];
        final size = product?['pack_size'] as int? ?? 1;
        final value = held.value;
        return ListTile(
          title: Text(product?['name'] as String? ?? ''),
          subtitle: Text(
            [
              godowns[held.godownId]?['name'] as String? ?? '',
              if (held.bucket == 'damaged') l10n.damaged,
              if (value != null) _taka(value),
            ].join(' · '),
          ),
          trailing: Text(
            size > 1
                ? l10n.packsAndPieces(held.quantity ~/ size, '${product!['pack_name']}', held.quantity % size)
                : '${held.quantity}',
            style: Theme.of(context).textTheme.titleMedium,
          ),
        );
      }),
    );
  }
}

class _Account extends ConsumerStatefulWidget {
  const _Account();

  @override
  ConsumerState<_Account> createState() => _AccountState();
}

class _AccountState extends ConsumerState<_Account> {
  String? _company;

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context);
    final companies = _byId(ref, 'companies');
    final chosen = companies.containsKey(_company) ? _company : companies.keys.firstOrNull as String?;
    if (chosen == null) return Center(child: Text(l10n.homeEmpty));

    return Column(
      children: [
        Padding(
          padding: const EdgeInsets.all(16),
          child: DropdownButtonFormField<String>(
            key: ValueKey(chosen),
            initialValue: chosen,
            isExpanded: true,
            decoration: InputDecoration(labelText: l10n.company),
            items: [
              for (final c in companies.values)
                DropdownMenuItem(value: c['id']! as String, child: Text(c['name']! as String)),
            ],
            onChanged: (id) => setState(() => _company = id),
          ),
        ),
        Expanded(
          child: Loaded(
            ref.watch(statementProvider(chosen)),
            onRetry: () => ref.invalidate(statementProvider(chosen)),
            builder: (lines) {
              final owed = lines.isEmpty ? 0 : double.parse(lines.last.balance);
              return Column(
                children: [
                  ListTile(
                    title: Text(owed < 0 ? l10n.paidAhead : l10n.owed),
                    trailing: Text(_taka('${owed.abs()}'), style: Theme.of(context).textTheme.titleLarge),
                  ),
                  const Divider(height: 1),
                  Expanded(
                    // The newest entry first.
                    child: _rows(l10n, lines.length, (index) {
                      final line = lines[lines.length - 1 - index];
                      return ListTile(
                        title: Text([kindName(l10n, line.kind), line.reference].join(' ').trim()),
                        subtitle: Text('${line.date} · ${_taka(line.change)}'),
                        trailing: Text(_taka(line.balance), style: Theme.of(context).textTheme.bodyLarge),
                      );
                    }),
                  ),
                ],
              );
            },
          ),
        ),
      ],
    );
  }
}

class _Documents extends ConsumerWidget {
  const _Documents();

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context);
    final canReverse = ref.watch(canProvider('ledger.reverse'));
    final companies = _byId(ref, 'companies');
    return Loaded(
      ref.watch(documentsProvider),
      onRetry: () => ref.invalidate(documentsProvider),
      builder: (items) => _rows(l10n, items.length, (index) {
        final doc = items[index];
        return ListTile(
          title: Text([kindName(l10n, doc.kind), doc.reference].join(' ').trim()),
          subtitle: Text(
            [
              doc.date,
              ?companies[doc.companyId]?['name'] as String?,
              if (doc.memo.isNotEmpty) doc.memo,
              if (doc.reversed) l10n.reversed,
            ].join(' · '),
          ),
          trailing: canReverse && !doc.reversed && doc.kind != 'reversal'
              ? IconButton(
                  icon: const Icon(Icons.undo),
                  tooltip: l10n.reverse,
                  onPressed: () => _open(context, reverseForm(l10n, doc.id)),
                )
              : null,
        );
      }),
    );
  }
}

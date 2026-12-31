import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../l10n/app_localizations.dart';
import '../tenant/tenant.dart';

/// Navigation around the signed-in screens: a bar on phones, a rail on wider screens.
class AppShell extends ConsumerWidget {
  const AppShell({required this.location, required this.child, super.key});

  final String location;
  final Widget child;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context);
    final destinations = [
      (path: '/', icon: Icons.home_outlined, label: l10n.home),
      if (ref.watch(canProvider('masters.read'))) (path: '/masters', icon: Icons.list_alt, label: l10n.records),
      if (ref.watch(canProvider('prices.read'))) (path: '/prices', icon: Icons.sell_outlined, label: l10n.prices),
      if (ref.watch(canProvider('stock.read')) || ref.watch(canProvider('ledger.read')))
        (path: '/books', icon: Icons.inventory_2_outlined, label: l10n.stock),
      if (ref.watch(canProvider('settings.read'))) (path: '/business', icon: Icons.tune, label: l10n.rules),
    ];
    // A bar needs at least two places to go.
    if (destinations.length < 2) return child;

    final at = destinations.lastIndexWhere((d) => d.path == '/' || location.startsWith(d.path));
    void go(int index) => context.go(destinations[index].path);

    if (MediaQuery.sizeOf(context).width < 640) {
      return Scaffold(
        body: child,
        bottomNavigationBar: NavigationBar(
          selectedIndex: at,
          onDestinationSelected: go,
          destinations: [for (final d in destinations) NavigationDestination(icon: Icon(d.icon), label: d.label)],
        ),
      );
    }
    return Scaffold(
      body: Row(
        children: [
          SafeArea(
            child: NavigationRail(
              selectedIndex: at,
              onDestinationSelected: go,
              labelType: NavigationRailLabelType.all,
              destinations: [
                for (final d in destinations) NavigationRailDestination(icon: Icon(d.icon), label: Text(d.label)),
              ],
            ),
          ),
          const VerticalDivider(width: 1),
          Expanded(child: child),
        ],
      ),
    );
  }
}

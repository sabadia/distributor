import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../auth/auth_controller.dart';
import '../l10n/app_localizations.dart';
import '../tenant/tenant.dart';

class HomeScreen extends ConsumerWidget {
  const HomeScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context);
    final user = ref.watch(authProvider).value;
    final selected = ref.watch(tenantIdProvider);
    return Scaffold(
      appBar: AppBar(
        title: Text(l10n.appTitle),
        actions: [
          IconButton(
            icon: const Icon(Icons.settings_outlined),
            tooltip: l10n.settings,
            onPressed: () => context.push('/settings'),
          ),
          IconButton(
            icon: const Icon(Icons.logout),
            tooltip: l10n.signOut,
            onPressed: () => ref.read(authProvider.notifier).signOut(),
          ),
        ],
      ),
      body: user == null
          ? null
          : ListView(
              padding: const EdgeInsets.all(16),
              children: [
                Text(user.name, style: Theme.of(context).textTheme.titleLarge),
                const SizedBox(height: 8),
                for (final membership in user.memberships)
                  ListTile(
                    title: Text(membership.tenantName),
                    subtitle: Text(membership.roles.join(', ')),
                    // The tick, not colour, marks the distributor in use.
                    trailing: user.memberships.length > 1 && membership.tenantId == selected
                        ? const Icon(Icons.check)
                        : null,
                    onTap: user.memberships.length > 1
                        ? () => ref.read(tenantIdProvider.notifier).choose(membership.tenantId)
                        : null,
                  ),
              ],
            ),
    );
  }
}

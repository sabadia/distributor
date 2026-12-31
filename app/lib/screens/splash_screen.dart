import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../auth/auth_controller.dart';
import '../l10n/app_localizations.dart';

/// Shown while the saved session is checked, and when the server cannot be reached to check it.
class SplashScreen extends ConsumerWidget {
  const SplashScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context);
    final auth = ref.watch(authProvider);
    return Scaffold(
      body: Center(
        child: auth.hasError && !auth.isLoading
            ? Column(
                mainAxisSize: MainAxisSize.min,
                spacing: 16,
                children: [
                  Text(l10n.offline, textAlign: TextAlign.center),
                  OutlinedButton(onPressed: () => ref.invalidate(authProvider), child: Text(l10n.retry)),
                ],
              )
            : const CircularProgressIndicator(),
      ),
    );
  }
}

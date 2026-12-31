import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import 'l10n/app_localizations.dart';
import 'tenant/tenant.dart';

/// Loading, failed with a retry, or the content.
class Loaded<T> extends StatelessWidget {
  const Loaded(this.value, {required this.onRetry, required this.builder, super.key});

  final AsyncValue<T> value;
  final VoidCallback onRetry;
  final Widget Function(T data) builder;

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context);
    return switch (value) {
      AsyncValue(:final value?) => builder(value),
      AsyncValue(:final error?, isLoading: false) => Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          spacing: 16,
          children: [
            Text(refusalDetail(error) ?? l10n.offline, textAlign: TextAlign.center),
            OutlinedButton(onPressed: onRetry, child: Text(l10n.retry)),
          ],
        ),
      ),
      _ => const Center(child: CircularProgressIndicator()),
    };
  }
}

/// Keeps content readable on wide screens.
class Narrow extends StatelessWidget {
  const Narrow({required this.child, this.width = 720, super.key});

  final Widget child;
  final double width;

  @override
  Widget build(BuildContext context) => Align(
    alignment: Alignment.topCenter,
    child: ConstrainedBox(
      constraints: BoxConstraints(maxWidth: width),
      child: child,
    ),
  );
}

void showMessage(BuildContext context, String message) =>
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(message)));

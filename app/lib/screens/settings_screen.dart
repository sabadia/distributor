import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../l10n/app_localizations.dart';
import '../settings/settings.dart';
import '../settings/system_accent.dart';
import '../theme/theme.dart';

class SettingsScreen extends ConsumerWidget {
  const SettingsScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context);
    final settings = ref.watch(settingsProvider);
    final notifier = ref.read(settingsProvider.notifier);
    final hasSystemAccent = ref.watch(systemAccentProvider).value != null;

    String accentName(AccentChoice accent) => switch (accent) {
      AccentChoice.mono => l10n.accentMono,
      AccentChoice.system => l10n.accentSystem,
      AccentChoice.blue => l10n.accentBlue,
      AccentChoice.green => l10n.accentGreen,
      AccentChoice.red => l10n.accentRed,
      AccentChoice.violet => l10n.accentViolet,
    };

    return Scaffold(
      appBar: AppBar(title: Text(l10n.settings)),
      body: Align(
        alignment: Alignment.topCenter,
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 560),
          child: ListView(
            padding: const EdgeInsets.all(16),
            children: [
              _Section(l10n.theme, [
                for (final (mode, label) in [
                  (ThemeMode.system, l10n.themeSystem),
                  (ThemeMode.light, l10n.themeLight),
                  (ThemeMode.dark, l10n.themeDark),
                ])
                  _Choice(label, settings.themeMode == mode, () => notifier.setThemeMode(mode)),
              ]),
              _Section(l10n.accent, [
                for (final accent in AccentChoice.values)
                  _Choice(
                    accentName(accent),
                    settings.accent == accent,
                    accent != AccentChoice.system || hasSystemAccent ? () => notifier.setAccent(accent) : null,
                    note: accent == AccentChoice.system && !hasSystemAccent ? l10n.accentSystemUnavailable : null,
                  ),
              ]),
              _Section(l10n.language, [
                _Choice(l10n.languageSystem, settings.locale == null, () => notifier.setLocale(null)),
                // Each language is named in itself, so it can be found from any other.
                for (final (code, label) in [('bn', 'বাংলা'), ('en', 'English')])
                  _Choice(label, settings.locale?.languageCode == code, () => notifier.setLocale(Locale(code))),
              ]),
            ],
          ),
        ),
      ),
    );
  }
}

class _Section extends StatelessWidget {
  const _Section(this.title, this.choices);

  final String title;
  final List<Widget> choices;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      Padding(
        padding: const EdgeInsets.fromLTRB(16, 16, 16, 8),
        child: Text(title, style: Theme.of(context).textTheme.titleMedium),
      ),
      Card(child: Column(children: choices)),
    ],
  );
}

/// A selectable row. The tick, not colour, marks the selection.
class _Choice extends StatelessWidget {
  const _Choice(this.label, this.selected, this.onTap, {this.note});

  final String label;
  final bool selected;
  final VoidCallback? onTap;
  final String? note;

  @override
  Widget build(BuildContext context) => ListTile(
    title: Text(label),
    subtitle: note == null ? null : Text(note!),
    trailing: selected ? const Icon(Icons.check) : null,
    selected: selected,
    enabled: onTap != null,
    onTap: onTap,
  );
}

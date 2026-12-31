import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../theme/theme.dart';

/// Loaded before the first frame, so the saved theme never flashes.
final preferencesProvider = Provider<SharedPreferences>((ref) => throw UnimplementedError('override in main'));

/// How this device shows the app. A null [locale] follows the device.
@immutable
class AppSettings {
  const AppSettings({this.themeMode = ThemeMode.system, this.accent = AccentChoice.mono, this.locale});

  final ThemeMode themeMode;
  final AccentChoice accent;
  final Locale? locale;
}

final settingsProvider = NotifierProvider<SettingsNotifier, AppSettings>(SettingsNotifier.new);

class SettingsNotifier extends Notifier<AppSettings> {
  static const _themeMode = 'themeMode';
  static const _accent = 'accent';
  static const _language = 'language';

  SharedPreferences get _preferences => ref.read(preferencesProvider);

  @override
  AppSettings build() {
    final language = _preferences.getString(_language);
    return AppSettings(
      themeMode: _read(ThemeMode.values, _themeMode) ?? ThemeMode.system,
      accent: _read(AccentChoice.values, _accent) ?? AccentChoice.mono,
      locale: language == null ? null : Locale(language),
    );
  }

  /// An unknown saved value, from another version of the app, counts as unset.
  T? _read<T extends Enum>(List<T> values, String key) => values.asNameMap()[_preferences.getString(key)];

  Future<void> setThemeMode(ThemeMode mode) async {
    state = AppSettings(themeMode: mode, accent: state.accent, locale: state.locale);
    await _preferences.setString(_themeMode, mode.name);
  }

  Future<void> setAccent(AccentChoice accent) async {
    state = AppSettings(themeMode: state.themeMode, accent: accent, locale: state.locale);
    await _preferences.setString(_accent, accent.name);
  }

  Future<void> setLocale(Locale? locale) async {
    state = AppSettings(themeMode: state.themeMode, accent: state.accent, locale: locale);
    if (locale == null) {
      await _preferences.remove(_language);
    } else {
      await _preferences.setString(_language, locale.languageCode);
    }
  }
}

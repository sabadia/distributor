import 'package:distributor/app.dart';
import 'package:distributor/settings/settings.dart';
import 'package:distributor/theme/theme.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

Future<SharedPreferences> pumpApp(WidgetTester tester, {Map<String, Object> saved = const {}, Size? size}) async {
  if (size != null) {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
  }
  SharedPreferences.setMockInitialValues(saved);
  final preferences = await SharedPreferences.getInstance();
  await tester.pumpWidget(
    ProviderScope(
      // A fresh key: a second pump is a restart, not an update.
      key: UniqueKey(),
      overrides: [preferencesProvider.overrideWithValue(preferences)],
      child: const DistributorApp(),
    ),
  );
  await tester.pumpAndSettle();
  return preferences;
}

Future<void> openSettings(WidgetTester tester) async {
  await tester.tap(find.byIcon(Icons.settings_outlined));
  await tester.pumpAndSettle();
}

ThemeData themeOf(WidgetTester tester) => Theme.of(tester.element(find.byType(Scaffold).last));

void main() {
  testWidgets('follows the device theme until told otherwise', (tester) async {
    tester.platformDispatcher.platformBrightnessTestValue = Brightness.dark;
    addTearDown(tester.platformDispatcher.clearPlatformBrightnessTestValue);
    await pumpApp(tester);
    expect(themeOf(tester).brightness, Brightness.dark);
  });

  testWidgets('a chosen theme and language survive a restart', (tester) async {
    final preferences = await pumpApp(tester);
    await openSettings(tester);
    await tester.tap(find.text('Dark'));
    await tester.pumpAndSettle();
    await tester.scrollUntilVisible(find.text('বাংলা'), 200);
    await tester.ensureVisible(find.text('বাংলা'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('বাংলা'));
    await tester.pumpAndSettle();

    await pumpApp(tester, saved: {for (final key in preferences.getKeys()) key: preferences.get(key)!});
    expect(themeOf(tester).brightness, Brightness.dark);
    expect(find.text('এখানে এখনো কিছু নেই।'), findsOneWidget);
  });

  testWidgets('a chosen accent is applied', (tester) async {
    await pumpApp(tester);
    await openSettings(tester);
    await tester.tap(find.text('Blue'));
    await tester.pumpAndSettle();
    expect(themeOf(tester).colorScheme.primary, AccentChoice.blue.color);
  });

  testWidgets('unknown saved values fall back to defaults', (tester) async {
    await pumpApp(tester, saved: {'themeMode': 'sepia', 'accent': 'gold'});
    expect(find.text('Nothing here yet.'), findsOneWidget);
  });

  for (final (name, size) in [
    ('phone', const Size(360, 640)),
    ('tablet', const Size(820, 1180)),
    ('desktop', const Size(1440, 900)),
  ]) {
    for (final language in ['en', 'bn']) {
      testWidgets('$name in $language lays out without overflow', (tester) async {
        await pumpApp(tester, saved: {'language': language}, size: size);
        await openSettings(tester);
        expect(tester.takeException(), isNull);
      });
    }
  }
}

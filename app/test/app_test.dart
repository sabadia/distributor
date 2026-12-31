import 'package:distributor/app.dart';
import 'package:distributor/auth/auth_controller.dart';
import 'package:distributor/settings/settings.dart';
import 'package:distributor/theme/theme.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/fake_server.dart';

Future<SharedPreferences> pumpApp(
  WidgetTester tester, {
  Map<String, Object> saved = const {},
  Size? size,
  FakeServer? server,
  MemoryTokenStore? tokens,
}) async {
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
      // Signed in unless a test says otherwise.
      overrides: [
        preferencesProvider.overrideWithValue(preferences),
        dioProvider.overrideWithValue((server ?? FakeServer()).dio()),
        tokenStoreProvider.overrideWithValue(tokens ?? MemoryTokenStore('refresh-0')),
      ],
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
    expect(find.text('হোম'), findsOneWidget);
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
    expect(find.text('Home'), findsOneWidget);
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

  Future<void> signIn(WidgetTester tester, String password) async {
    await tester.enterText(find.byType(TextFormField).first, '01700000001');
    await tester.enterText(find.byType(TextFormField).last, password);
    await tester.tap(find.text('Sign in'));
    await tester.pumpAndSettle();
  }

  testWidgets('signing in shows the tenants, signing out forgets the token', (tester) async {
    final tokens = MemoryTokenStore();
    await pumpApp(tester, tokens: tokens);
    await signIn(tester, 'wrong password');
    expect(find.text('Wrong phone number or password.'), findsOneWidget);

    await signIn(tester, FakeServer.password);
    expect(find.text('Alpha'), findsOneWidget);
    expect(tokens.token, isNotNull);

    await tester.tap(find.byIcon(Icons.logout));
    await tester.pumpAndSettle();
    expect(find.text('Sign in'), findsOneWidget);
    expect(tokens.token, isNull);
  });

  testWidgets('an unreachable server keeps the session and offers a retry', (tester) async {
    final server = FakeServer()..offline = true;
    final tokens = MemoryTokenStore('refresh-0');
    await pumpApp(tester, server: server, tokens: tokens);
    expect(find.text('Try again'), findsOneWidget);
    expect(tokens.token, 'refresh-0');

    server.offline = false;
    await tester.tap(find.text('Try again'));
    await tester.pumpAndSettle();
    expect(find.text('Alpha'), findsOneWidget);
  });

  Future<void> goTo(WidgetTester tester, String destination) async {
    await tester.tap(find.text(destination).last);
    await tester.pumpAndSettle();
  }

  testWidgets('a company is added with exactly the fields the contract takes', (tester) async {
    final server = FakeServer();
    await pumpApp(tester, server: server);
    await goTo(tester, 'Records');
    await goTo(tester, 'Companies');
    await tester.tap(find.text('Add'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();
    expect(find.text('Required'), findsOneWidget);

    await tester.enterText(find.byType(TextFormField), 'Acme');
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();
    expect(server.records['/companies'], [
      {'id': 'id-1', 'name': 'Acme', 'active': true},
    ]);
    expect(find.text('Acme'), findsOneWidget);
  });

  testWidgets('a rep sees shop prices, no costs, and no rules', (tester) async {
    final server = FakeServer()..permissions = ['masters.read', 'shops.write', 'prices.read'];
    await pumpApp(tester, server: server);
    expect(find.text('Rules'), findsNothing);

    await goTo(tester, 'Prices');
    expect(find.text('৳105.00'), findsOneWidget);
    expect(find.textContaining('Cost'), findsNothing);
    expect(find.text('New rate'), findsNothing);

    await goTo(tester, 'Records');
    await goTo(tester, 'Companies');
    expect(find.text('Add'), findsNothing);
  });

  testWidgets('a business rule can be changed and put back', (tester) async {
    final server = FakeServer();
    await pumpApp(tester, server: server);
    await goTo(tester, 'Rules');

    await tester.tap(find.byType(Switch));
    await tester.pumpAndSettle();
    expect(server.settings.first['value'], 'false');

    await tester.tap(find.text('Pricing method'));
    await tester.pumpAndSettle();
    await tester.tap(find.byType(DropdownButtonFormField<String>));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Markup').last);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();
    expect(server.settings.last['value'], 'markup');

    await tester.tap(find.text('Pricing method'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Use standard'));
    await tester.pumpAndSettle();
    expect(server.settings.last['value'], 'trade_price');
  });

  for (final (name, size) in [
    ('phone', const Size(360, 640)),
    ('tablet', const Size(820, 1180)),
    ('desktop', const Size(1440, 900)),
  ]) {
    for (final language in ['en', 'bn']) {
      testWidgets('$name in $language: every destination and form lays out', (tester) async {
        await pumpApp(tester, saved: {'language': language}, size: size);
        for (final icon in [Icons.sell_outlined, Icons.tune, Icons.list_alt]) {
          await tester.tap(find.byIcon(icon));
          await tester.pumpAndSettle();
          expect(tester.takeException(), isNull);
        }
        // The products form has the most fields.
        await tester.tap(find.byType(ListTile).at(3));
        await tester.pumpAndSettle();
        await tester.tap(find.byType(FloatingActionButton));
        await tester.pumpAndSettle();
        expect(tester.takeException(), isNull);
      });
    }
  }
}

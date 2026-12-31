import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import 'auth/auth_controller.dart';
import 'books/books_screen.dart';
import 'l10n/app_localizations.dart';
import 'masters/masters_screen.dart';
import 'masters/resources.dart';
import 'screens/business_screen.dart';
import 'screens/home_screen.dart';
import 'screens/login_screen.dart';
import 'screens/prices_screen.dart';
import 'screens/settings_screen.dart';
import 'screens/splash_screen.dart';
import 'settings/settings.dart';
import 'settings/system_accent.dart';
import 'shell/app_shell.dart';
import 'theme/theme.dart';

final routerProvider = Provider<GoRouter>((ref) {
  final changed = ValueNotifier(0);
  ref.listen(authProvider, (_, _) => changed.value++);
  final router = GoRouter(
    refreshListenable: changed,
    redirect: (context, state) {
      final auth = ref.read(authProvider);
      final at = state.matchedLocation;
      // Settings stay reachable signed out, to pick a language before signing in.
      if (at == '/settings') return null;
      if (auth.hasError || (auth.isLoading && !auth.hasValue)) return at == '/splash' ? null : '/splash';
      if (auth.value == null) return at == '/login' ? null : '/login';
      return at == '/login' || at == '/splash' ? '/' : null;
    },
    routes: [
      GoRoute(path: '/login', builder: (context, state) => const LoginScreen()),
      GoRoute(path: '/splash', builder: (context, state) => const SplashScreen()),
      GoRoute(path: '/settings', builder: (context, state) => const SettingsScreen()),
      ShellRoute(
        builder: (context, state, child) => AppShell(location: state.matchedLocation, child: child),
        routes: [
          GoRoute(path: '/', builder: (context, state) => const HomeScreen()),
          GoRoute(
            path: '/masters',
            builder: (context, state) => const MastersScreen(),
            routes: [
              GoRoute(
                path: ':resource',
                builder: (context, state) => RecordsScreen(resourceById(state.pathParameters['resource']!)),
              ),
            ],
          ),
          GoRoute(path: '/prices', builder: (context, state) => const PricesScreen()),
          GoRoute(path: '/books', builder: (context, state) => const BooksScreen()),
          GoRoute(path: '/business', builder: (context, state) => const BusinessScreen()),
        ],
      ),
    ],
  );
  ref.onDispose(router.dispose);
  ref.onDispose(changed.dispose);
  return router;
});

class DistributorApp extends ConsumerWidget {
  const DistributorApp({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final settings = ref.watch(settingsProvider);
    final accent = settings.accent == AccentChoice.system
        ? ref.watch(systemAccentProvider).value
        : settings.accent.color;

    return MaterialApp.router(
      onGenerateTitle: (context) => AppLocalizations.of(context).appTitle,
      theme: buildTheme(Brightness.light, accent: accent),
      darkTheme: buildTheme(Brightness.dark, accent: accent),
      themeMode: settings.themeMode,
      locale: settings.locale,
      supportedLocales: AppLocalizations.supportedLocales,
      localizationsDelegates: const [AppLocalizations.delegate, ...GlobalMaterialLocalizations.delegates],
      routerConfig: ref.watch(routerProvider),
    );
  }
}

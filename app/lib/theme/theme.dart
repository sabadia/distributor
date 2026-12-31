import 'package:material_ui/material_ui.dart';

/// Accent presets offered in settings. [mono] and [system] carry no colour of their own.
enum AccentChoice {
  mono(null),
  system(null),
  blue(Color(0xFF1D4ED8)),
  green(Color(0xFF15803D)),
  red(Color(0xFFB91C1C)),
  violet(Color(0xFF6D28D9));

  const AccentChoice(this.color);

  final Color? color;
}

const _fontFamily = 'NotoSansBengali';

/// The classic black and white theme. A null [accent] means black on light, white on dark.
ThemeData buildTheme(Brightness brightness, {Color? accent}) {
  final dark = brightness == Brightness.dark;
  final ink = dark ? const Color(0xFFF5F5F5) : const Color(0xFF111111);
  final paper = dark ? const Color(0xFF0E0E0E) : const Color(0xFFFFFFFF);
  final muted = dark ? const Color(0xFFB0B0B0) : const Color(0xFF555555);
  final line = dark ? const Color(0xFF3A3A3A) : const Color(0xFFD4D4D4);
  final fill = dark ? const Color(0xFF1C1C1C) : const Color(0xFFF2F2F2);

  final primary = accent == null ? ink : _readable(accent, paper, ink);
  final onPrimary = _onColor(primary);

  final scheme = ColorScheme(
    brightness: brightness,
    primary: primary,
    onPrimary: onPrimary,
    secondary: primary,
    onSecondary: onPrimary,
    secondaryContainer: fill,
    onSecondaryContainer: ink,
    error: dark ? const Color(0xFFFFB4AB) : const Color(0xFFB3261E),
    onError: dark ? const Color(0xFF690005) : const Color(0xFFFFFFFF),
    surface: paper,
    onSurface: ink,
    onSurfaceVariant: muted,
    surfaceContainerLow: paper,
    surfaceContainer: fill,
    surfaceContainerHigh: fill,
    surfaceContainerHighest: fill,
    outline: muted,
    outlineVariant: line,
    surfaceTint: Colors.transparent,
  );

  const shape = RoundedRectangleBorder(borderRadius: BorderRadius.all(Radius.circular(4)));
  return ThemeData(
    useMaterial3: true,
    colorScheme: scheme,
    fontFamilyFallback: const [_fontFamily],
    scaffoldBackgroundColor: paper,
    dividerTheme: DividerThemeData(color: line, space: 1),
    appBarTheme: AppBarTheme(
      elevation: 0,
      scrolledUnderElevation: 0,
      backgroundColor: paper,
      foregroundColor: ink,
      shape: Border(bottom: BorderSide(color: line)),
    ),
    cardTheme: CardThemeData(
      elevation: 0,
      color: paper,
      shape: shape.copyWith(side: BorderSide(color: line)),
    ),
    inputDecorationTheme: const InputDecorationThemeData(border: OutlineInputBorder()),
    filledButtonTheme: FilledButtonThemeData(
      style: FilledButton.styleFrom(shape: shape, minimumSize: const Size(64, 48)),
    ),
    outlinedButtonTheme: OutlinedButtonThemeData(
      style: OutlinedButton.styleFrom(shape: shape, minimumSize: const Size(64, 48)),
    ),
  );
}

/// WCAG contrast ratio between two opaque colours.
double contrast(Color a, Color b) {
  final la = a.computeLuminance();
  final lb = b.computeLuminance();
  final (hi, lo) = la > lb ? (la, lb) : (lb, la);
  return (hi + 0.05) / (lo + 0.05);
}

Color _onColor(Color color) {
  const white = Color(0xFFFFFFFF);
  const black = Color(0xFF000000);
  return contrast(color, white) >= contrast(color, black) ? white : black;
}

/// Shifts an accent towards the ink until it can be read on the paper.
Color _readable(Color accent, Color paper, Color ink) {
  var color = accent;
  for (var step = 1; contrast(color, paper) < 4.5 && step <= 10; step++) {
    color = Color.lerp(accent, ink, step / 10)!;
  }
  return color;
}

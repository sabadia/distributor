import 'package:distributor/theme/theme.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

void main() {
  test('black and white by default', () {
    expect(buildTheme(Brightness.light).colorScheme.primary.computeLuminance(), lessThan(0.05));
    expect(buildTheme(Brightness.dark).colorScheme.primary.computeLuminance(), greaterThan(0.85));
  });

  test('every accent stays readable in both themes', () {
    // Includes accents a device might report that would vanish into the paper.
    final accents = [
      null,
      ...AccentChoice.values.map((a) => a.color).nonNulls,
      const Color(0xFFFFFF00),
      const Color(0xFFFFFFFF),
      const Color(0xFF000000),
    ];
    for (final brightness in Brightness.values) {
      for (final accent in accents) {
        final scheme = buildTheme(brightness, accent: accent).colorScheme;
        final reason = '$brightness $accent';
        expect(contrast(scheme.primary, scheme.surface), greaterThanOrEqualTo(4.5), reason: reason);
        expect(contrast(scheme.onPrimary, scheme.primary), greaterThanOrEqualTo(4.5), reason: reason);
      }
    }
  });
}

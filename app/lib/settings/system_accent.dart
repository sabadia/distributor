import 'package:dynamic_color/dynamic_color.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

/// The operating system's accent colour, or null where there is none to read.
final systemAccentProvider = FutureProvider<Color?>((ref) async {
  if (kIsWeb) return null;
  try {
    final palette = await DynamicColorPlugin.getCorePalette();
    if (palette != null) return Color(palette.primary.get(40));
    return await DynamicColorPlugin.getAccentColor();
  } on PlatformException {
    return null;
  } on MissingPluginException {
    return null;
  }
});

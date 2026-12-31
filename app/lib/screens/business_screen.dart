import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../api/generated/api.dart';
import '../l10n/app_localizations.dart';
import '../tenant/tenant.dart';
import '../widgets.dart';
import 'rule_screen.dart';
import 'setting_labels.dart';

final businessSettingsProvider = FutureProvider.autoDispose<List<SettingBody>>((ref) async {
  final tenant = ref.watch(tenantIdProvider);
  if (tenant == null) return const [];
  return (await ref.watch(apiProvider).tenant.listSettings(xTenantId: tenant)).settings;
}, retry: (_, _) => null);

/// The distributor's business rules.
class BusinessScreen extends ConsumerWidget {
  const BusinessScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context);
    final canWrite = ref.watch(canProvider('settings.write'));

    Future<void> save(SettingBody setting, String value) async {
      try {
        await ref
            .read(apiProvider)
            .tenant
            .setSetting(
              xTenantId: ref.read(tenantIdProvider)!,
              key: setting.key,
              body: SetSettingInputBody$Request(value: value),
            );
        ref.invalidate(businessSettingsProvider);
      } on DioException catch (e) {
        if (context.mounted) showMessage(context, refusalDetail(e) ?? l10n.offline);
      }
    }

    Future<void> edit(SettingBody setting) async {
      final value = await showDialog<String>(context: context, builder: (_) => EditSetting(setting));
      if (value != null) await save(setting, value);
    }

    return Scaffold(
      appBar: AppBar(title: Text(l10n.businessRules)),
      body: Narrow(
        child: Loaded(
          ref.watch(businessSettingsProvider),
          onRetry: () => ref.invalidate(businessSettingsProvider),
          builder: (settings) => ListView.builder(
            itemCount: settings.length,
            itemBuilder: (context, index) {
              final setting = settings[index];
              final title = Text(settingLabel(l10n, setting.key));
              final history = IconButton(
                icon: const Icon(Icons.history),
                tooltip: l10n.exceptionsAndHistory,
                onPressed: () =>
                    Navigator.of(context).push(MaterialPageRoute<void>(builder: (_) => RuleScreen(setting))),
              );
              if (setting.kind == SettingBodyKind.bool2) {
                return SwitchListTile(
                  secondary: history,
                  title: title,
                  subtitle: setting.changed ? null : Text(l10n.standardValue),
                  value: setting.value == 'true',
                  onChanged: canWrite ? (on) => save(setting, '$on') : null,
                );
              }
              return ListTile(
                leading: history,
                title: title,
                subtitle: Text([valueLabel(l10n, setting.value), if (!setting.changed) l10n.standardValue].join(' · ')),
                trailing: canWrite ? const Icon(Icons.edit_outlined) : null,
                onTap: canWrite ? () => edit(setting) : null,
              );
            },
          ),
        ),
      ),
    );
  }
}

/// Returns the new value; an empty string restores the standard one.
class EditSetting extends StatefulWidget {
  const EditSetting(this.setting, {super.key});

  final SettingBody setting;

  @override
  State<EditSetting> createState() => _EditState();
}

class _EditState extends State<EditSetting> {
  late String _value = widget.setting.value;

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context);
    final setting = widget.setting;
    return AlertDialog(
      title: Text(settingLabel(l10n, setting.key)),
      content: setting.kind == SettingBodyKind.choice
          ? DropdownButtonFormField<String>(
              initialValue: _value,
              isExpanded: true,
              items: [
                for (final option in setting.options)
                  DropdownMenuItem(value: option, child: Text(valueLabel(l10n, option))),
              ],
              onChanged: (chosen) => _value = chosen!,
            )
          : TextFormField(
              initialValue: _value,
              autofocus: true,
              keyboardType: setting.kind == SettingBodyKind.timeZone
                  ? TextInputType.text
                  : const TextInputType.numberWithOptions(decimal: true),
              onChanged: (text) => _value = text.trim(),
            ),
      actions: [
        if (setting.changed) TextButton(onPressed: () => Navigator.pop(context, ''), child: Text(l10n.useStandard)),
        TextButton(onPressed: () => Navigator.pop(context), child: Text(l10n.cancel)),
        FilledButton(onPressed: () => Navigator.pop(context, _value.isEmpty ? null : _value), child: Text(l10n.save)),
      ],
    );
  }
}

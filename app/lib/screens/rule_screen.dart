import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../api/generated/api.dart';
import '../l10n/app_localizations.dart';
import '../masters/records.dart';
import '../masters/resources.dart';
import '../tenant/tenant.dart';
import '../widgets.dart';
import 'business_screen.dart';
import 'setting_labels.dart';

/// The records each level picks from.
const _resources = {'company': 'companies', 'product': 'products', 'route': 'routes', 'staff': 'staff'};

typedef _Place = ({String key, String level, String? id});

final ruleChangesProvider = FutureProvider.autoDispose.family<List<ChangeBody>, _Place>((ref, at) async {
  final tenant = ref.watch(tenantIdProvider);
  if (tenant == null) return const [];
  return (await ref
          .watch(apiProvider)
          .tenant
          .listSettingChanges(
            xTenantId: tenant,
            key: at.key,
            companyId: at.level == 'company' ? at.id : null,
            productId: at.level == 'product' ? at.id : null,
            routeId: at.level == 'route' ? at.id : null,
            staffId: at.level == 'staff' ? at.id : null,
          ))
      .changes;
}, retry: (_, _) => null);

/// One rule for the whole business or for one company, product, route or
/// staff member, with its past and scheduled changes.
class RuleScreen extends ConsumerStatefulWidget {
  const RuleScreen(this.setting, {super.key});

  final SettingBody setting;

  @override
  ConsumerState<RuleScreen> createState() => _RuleScreenState();
}

class _RuleScreenState extends ConsumerState<RuleScreen> {
  String _level = 'tenant';
  String? _id;
  String? _from;

  String _levelName(AppLocalizations l, String level) => switch (level) {
    'company' => l.company,
    'product' => l.product,
    'route' => l.route,
    'staff' => l.staffMember,
    _ => l.wholeBusiness,
  };

  Future<void> _change() async {
    final value = await showDialog<String>(context: context, builder: (_) => EditSetting(widget.setting));
    if (value == null || !mounted) return;
    final l10n = AppLocalizations.of(context);
    try {
      await ref
          .read(apiProvider)
          .tenant
          .setSetting(
            xTenantId: ref.read(tenantIdProvider)!,
            key: widget.setting.key,
            body: SetSettingInputBody$Request.fromJson({
              'value': value,
              'effective_from': ?_from,
              if (_level != 'tenant') '${_level}_id': _id,
            }),
          );
      ref.invalidate(ruleChangesProvider);
      ref.invalidate(businessSettingsProvider);
    } on DioException catch (e) {
      if (mounted) showMessage(context, refusalDetail(e) ?? l10n.offline);
    }
  }

  Future<void> _pickStart() async {
    final now = DateTime.now();
    final picked = await showDatePicker(
      context: context,
      initialDate: now,
      firstDate: now,
      lastDate: DateTime(now.year + 2),
    );
    if (picked != null) setState(() => _from = picked.toIso8601String().substring(0, 10));
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context);
    final canWrite = ref.watch(canProvider('settings.write'));
    final records = _level == 'tenant'
        ? const <Record>[]
        : ref.watch(recordsProvider(_resources[_level]!)).value ?? const <Record>[];
    final ready = _level == 'tenant' || _id != null;
    final at = (key: widget.setting.key, level: _level, id: _id);

    return Scaffold(
      appBar: AppBar(title: Text(settingLabel(l10n, widget.setting.key))),
      body: Narrow(
        width: 560,
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            DropdownButtonFormField<String>(
              initialValue: _level,
              isExpanded: true,
              decoration: InputDecoration(labelText: l10n.appliesTo),
              items: [
                for (final level in widget.setting.levels)
                  DropdownMenuItem(value: level, child: Text(_levelName(l10n, level))),
              ],
              onChanged: (level) => setState(() {
                _level = level!;
                _id = null;
              }),
            ),
            if (_level != 'tenant') ...[
              const SizedBox(height: 16),
              DropdownButtonFormField<String>(
                key: ValueKey('$_level:${records.length}'),
                initialValue: _id,
                isExpanded: true,
                decoration: InputDecoration(labelText: _levelName(l10n, _level)),
                items: [
                  for (final r in records)
                    DropdownMenuItem(value: r['id']! as String, child: Text(r['name']! as String)),
                ],
                onChanged: (id) => setState(() => _id = id),
              ),
            ],
            if (ready && canWrite) ...[
              ListTile(
                contentPadding: EdgeInsets.zero,
                title: Text(l10n.startingOn),
                subtitle: Text(_from ?? l10n.today),
                trailing: const Icon(Icons.calendar_today_outlined),
                onTap: _pickStart,
              ),
              FilledButton(onPressed: _change, child: Text(l10n.changeRule)),
            ],
            if (ready)
              ...ref
                  .watch(ruleChangesProvider(at))
                  .when(
                    loading: () => [const LinearProgressIndicator()],
                    error: (error, _) => [Text(refusalDetail(error) ?? l10n.offline)],
                    data: (changes) => [
                      const SizedBox(height: 16),
                      if (changes.isEmpty) Text(l10n.neverChanged),
                      for (final change in changes)
                        ListTile(
                          contentPadding: EdgeInsets.zero,
                          title: Text(change.value.isEmpty ? l10n.standardValue : valueLabel(l10n, change.value)),
                          subtitle: Text(change.effectiveFrom),
                        ),
                    ],
                  ),
          ],
        ),
      ),
    );
  }
}

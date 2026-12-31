import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../l10n/app_localizations.dart';
import '../tenant/tenant.dart';
import '../widgets.dart';
import 'records.dart';
import 'resources.dart';

const weekdays = ['saturday', 'sunday', 'monday', 'tuesday', 'wednesday', 'thursday', 'friday'];

String weekdayName(AppLocalizations l10n, String day) => switch (day) {
  'saturday' => l10n.saturday,
  'sunday' => l10n.sunday,
  'monday' => l10n.monday,
  'tuesday' => l10n.tuesday,
  'wednesday' => l10n.wednesday,
  'thursday' => l10n.thursday,
  'friday' => l10n.friday,
  _ => day,
};

/// Creates a record, or edits [existing].
class RecordForm extends ConsumerStatefulWidget {
  const RecordForm(this.resource, {this.existing, super.key});

  final Resource resource;
  final Record? existing;

  @override
  ConsumerState<RecordForm> createState() => _RecordFormState();
}

class _RecordFormState extends ConsumerState<RecordForm> {
  final _form = GlobalKey<FormState>();
  late final Record _values = {
    for (final field in widget.resource.fields)
      field.key:
          widget.existing?[field.key] ??
          switch (field.kind) {
            FieldKind.toggle => true,
            FieldKind.weekdays => <Object?>[],
            _ => null,
          },
  };
  bool _busy = false;

  Future<void> _save() async {
    if (_busy || !_form.currentState!.validate()) return;
    final l10n = AppLocalizations.of(context);
    final tenant = ref.read(tenantIdProvider)!;
    final api = ref.read(apiProvider);
    // Optional fields left empty are not sent.
    final record = <String, Object?>{
      for (final MapEntry(:key, :value) in _values.entries)
        if (value != null && value != '') key: value,
    };
    setState(() => _busy = true);
    try {
      final id = widget.existing?['id'] as String?;
      id == null
          ? await widget.resource.create(api, tenant, record)
          : await widget.resource.update(api, tenant, id, record);
      ref.invalidate(recordsProvider(widget.resource.id));
      if (mounted) Navigator.of(context).pop();
    } on DioException catch (e) {
      if (!mounted) return;
      setState(() => _busy = false);
      showMessage(context, refusalDetail(e) ?? l10n.offline);
    }
  }

  Widget _field(Field field) {
    final l10n = AppLocalizations.of(context);
    final label = field.label(l10n);
    final locked = field.createOnly && widget.existing != null;
    final value = _values[field.key];

    switch (field.kind) {
      case FieldKind.toggle:
        return SwitchListTile(
          contentPadding: EdgeInsets.zero,
          title: Text(label),
          value: value == true,
          onChanged: (on) => setState(() => _values[field.key] = on),
        );
      case FieldKind.weekdays:
        final chosen = (value! as List).cast<String>();
        return InputDecorator(
          decoration: InputDecoration(labelText: label),
          child: Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              for (final day in weekdays)
                FilterChip(
                  label: Text(weekdayName(l10n, day)),
                  selected: chosen.contains(day),
                  onSelected: (on) => setState(
                    () => _values[field.key] = on ? [...chosen, day] : chosen.where((d) => d != day).toList(),
                  ),
                ),
            ],
          ),
        );
      case FieldKind.ref:
        final options = [
          for (final option in ref.watch(recordsProvider(field.ref!)).value ?? const <Record>[])
            if (field.sameAs == null || option[field.sameAs] == _values[field.sameAs])
              // A record cannot be placed inside itself.
              if (option['id'] != widget.existing?['id']) option,
        ];
        final known = options.any((o) => o['id'] == value);
        return DropdownButtonFormField<String>(
          // Rebuilt when the options change, so a stale choice is never shown.
          key: ValueKey('${field.key}:${_values[field.sameAs]}:${options.length}'),
          initialValue: known ? value! as String : null,
          isExpanded: true,
          decoration: InputDecoration(labelText: label),
          items: [
            if (!field.required) DropdownMenuItem(child: Text(l10n.none)),
            for (final option in options)
              DropdownMenuItem(value: option['id']! as String, child: Text(option['name']! as String)),
          ],
          onChanged: locked ? null : (chosen) => setState(() => _values[field.key] = chosen),
          validator: (chosen) => field.required && !locked && chosen == null ? l10n.fieldRequired : null,
        );
      case FieldKind.text || FieldKind.integer || FieldKind.decimal:
        return TextFormField(
          initialValue: value?.toString(),
          enabled: !locked,
          decoration: InputDecoration(labelText: label),
          keyboardType: field.kind == FieldKind.text
              ? TextInputType.text
              : TextInputType.numberWithOptions(decimal: field.kind == FieldKind.decimal),
          onChanged: (text) =>
              _values[field.key] = field.kind == FieldKind.integer ? int.tryParse(text.trim()) : text.trim(),
          validator: (text) {
            final entered = (text ?? '').trim();
            if (entered.isEmpty) return field.required ? l10n.fieldRequired : null;
            final ok = switch (field.kind) {
              FieldKind.integer => int.tryParse(entered) != null,
              FieldKind.decimal => double.tryParse(entered) != null,
              _ => true,
            };
            return ok ? null : l10n.notANumber;
          },
        );
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context);
    return Scaffold(
      appBar: AppBar(title: Text(widget.resource.title(l10n))),
      body: Narrow(
        width: 560,
        child: Form(
          key: _form,
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              spacing: 16,
              children: [
                for (final field in widget.resource.fields) _field(field),
                FilledButton(onPressed: _busy ? null : _save, child: Text(l10n.save)),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

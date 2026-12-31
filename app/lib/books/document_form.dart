import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../api/generated/api.dart';
import '../l10n/app_localizations.dart';
import '../masters/records.dart';
import '../masters/resources.dart';
import '../tenant/tenant.dart';
import '../widgets.dart';
import 'books_data.dart';

/// How one input of a document is entered and sent.
enum Input {
  company,
  godown,
  product,
  money,
  count,

  /// A count that may be negative.
  change,
  text,
  bucket,
  source,
  funder,

  /// A date that may be in the future.
  day,
}

class Part {
  const Part(this.key, this.label, this.input, {this.required = true});

  final String key;
  final String label;
  final Input input;
  final bool required;
}

/// A document to be posted: its header, its repeating lines if any, and how to send it.
class DocumentForm extends ConsumerStatefulWidget {
  const DocumentForm({
    required this.title,
    required this.parts,
    required this.send,
    this.lines = const [],
    this.dateKey = 'date',
    super.key,
  });

  final String title;
  final List<Part> parts;
  final List<Part> lines;

  /// The field the date at the top is sent as.
  final String dateKey;
  final Future<void> Function(Api api, String tenant, Map<String, Object?> body) send;

  @override
  ConsumerState<DocumentForm> createState() => _DocumentFormState();
}

class _DocumentFormState extends ConsumerState<DocumentForm> {
  final _form = GlobalKey<FormState>();
  final _head = <String, Object?>{};
  late final _rows = <Map<String, Object?>>[if (widget.lines.isNotEmpty) {}];
  String? _date;
  bool _busy = false;

  Future<void> _save() async {
    if (_busy || !_form.currentState!.validate()) return;
    final l10n = AppLocalizations.of(context);
    setState(() => _busy = true);
    try {
      await widget.send(ref.read(apiProvider), ref.read(tenantIdProvider)!, {
        ..._head,
        widget.dateKey: ?_date,
        if (widget.lines.isNotEmpty) 'lines': _rows,
      });
      refreshBooks(ref);
      if (mounted) Navigator.of(context).pop();
    } on DioException catch (e) {
      if (!mounted) return;
      setState(() => _busy = false);
      showMessage(context, refusalDetail(e) ?? l10n.offline);
    }
  }

  Widget _input(Part part, Map<String, Object?> into, Key key) {
    final l10n = AppLocalizations.of(context);

    Widget choice(Map<String, String> options) => DropdownButtonFormField<String>(
      // Rebuilt when the options change, so a stale choice is never shown.
      key: ValueKey('$key:${options.keys.join()}'),
      initialValue: options.containsKey(into[part.key]) ? into[part.key]! as String : null,
      isExpanded: true,
      decoration: InputDecoration(labelText: part.label),
      items: [for (final MapEntry(:key, :value) in options.entries) DropdownMenuItem(value: key, child: Text(value))],
      onChanged: (chosen) => setState(() => into[part.key] = chosen),
      validator: (chosen) => part.required && chosen == null ? l10n.fieldRequired : null,
    );

    Map<String, String> records(String resource, {bool Function(Record)? where}) => {
      for (final r in ref.watch(recordsProvider(resource)).value ?? const <Record>[])
        if (where == null || where(r)) r['id']! as String: r['name']! as String,
    };

    switch (part.input) {
      case Input.company:
        return choice(records('companies'));
      case Input.godown:
        return choice(records('godowns'));
      case Input.product:
        final company = _head['company_id'];
        return choice(records('products', where: (r) => company == null || r['company_id'] == company));
      case Input.bucket:
        return choice({'saleable': l10n.saleable, 'damaged': l10n.damaged});
      case Input.source:
        return choice({'cash': l10n.cash, 'bank': l10n.bank});
      case Input.funder:
        return choice({'company': l10n.company, 'distributor': l10n.us});
      case Input.day:
        return FormField<String>(
          key: key,
          validator: (_) => part.required && into[part.key] == null ? l10n.fieldRequired : null,
          builder: (field) => ListTile(
            contentPadding: EdgeInsets.zero,
            title: Text(part.label),
            subtitle: Text(into[part.key] as String? ?? field.errorText ?? ''),
            trailing: const Icon(Icons.event_outlined),
            onTap: () async {
              final now = DateTime.now();
              final picked = await showDatePicker(
                context: context,
                initialDate: now,
                firstDate: now,
                lastDate: DateTime(now.year + 2),
              );
              if (picked != null) setState(() => into[part.key] = picked.toIso8601String().substring(0, 10));
            },
          ),
        );
      case Input.money || Input.count || Input.change || Input.text:
        final whole = part.input == Input.count || part.input == Input.change;
        return TextFormField(
          key: key,
          decoration: InputDecoration(labelText: part.label),
          keyboardType: part.input == Input.text
              ? TextInputType.text
              : TextInputType.numberWithOptions(decimal: !whole, signed: part.input == Input.change),
          onChanged: (text) {
            final entered = text.trim();
            final value = whole ? int.tryParse(entered) : entered;
            value == null || value == '' ? into.remove(part.key) : into[part.key] = value;
          },
          validator: (text) {
            final entered = (text ?? '').trim();
            if (entered.isEmpty) return part.required ? l10n.fieldRequired : null;
            final ok = switch (part.input) {
              Input.money => double.tryParse(entered) != null,
              Input.count || Input.change => int.tryParse(entered) != null,
              _ => true,
            };
            return ok ? null : l10n.notANumber;
          },
        );
    }
  }

  Future<void> _pickDate() async {
    final now = DateTime.now();
    final picked = await showDatePicker(
      context: context,
      initialDate: now,
      firstDate: DateTime(now.year - 2),
      lastDate: now,
    );
    if (picked != null) setState(() => _date = picked.toIso8601String().substring(0, 10));
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context);
    return Scaffold(
      appBar: AppBar(title: Text(widget.title)),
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
                ListTile(
                  contentPadding: EdgeInsets.zero,
                  title: Text(l10n.date),
                  subtitle: Text(_date ?? l10n.today),
                  trailing: const Icon(Icons.calendar_today_outlined),
                  onTap: _pickDate,
                ),
                for (final part in widget.parts) _input(part, _head, ValueKey(part.key)),
                for (final (index, row) in _rows.indexed) ...[
                  const Divider(),
                  for (final part in widget.lines) _input(part, row, ValueKey((identityHashCode(row), part.key))),
                  if (_rows.length > 1)
                    TextButton(onPressed: () => setState(() => _rows.removeAt(index)), child: Text(l10n.removeLine)),
                ],
                if (widget.lines.isNotEmpty)
                  OutlinedButton(onPressed: () => setState(() => _rows.add({})), child: Text(l10n.addLine)),
                FilledButton(onPressed: _busy ? null : _save, child: Text(l10n.save)),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

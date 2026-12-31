import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../l10n/app_localizations.dart';
import '../tenant/tenant.dart';
import '../widgets.dart';
import 'record_form.dart';
import 'records.dart';
import 'resources.dart';

class MastersScreen extends StatelessWidget {
  const MastersScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context);
    return Scaffold(
      appBar: AppBar(title: Text(l10n.records)),
      body: Narrow(
        child: ListView(
          children: [
            for (final resource in resources)
              ListTile(
                title: Text(resource.title(l10n)),
                trailing: const Icon(Icons.chevron_right),
                onTap: () => context.go('/masters/${resource.id}'),
              ),
          ],
        ),
      ),
    );
  }
}

/// The records of one kind, searchable.
class RecordsScreen extends ConsumerStatefulWidget {
  const RecordsScreen(this.resource, {super.key});

  final Resource resource;

  @override
  ConsumerState<RecordsScreen> createState() => _RecordsScreenState();
}

class _RecordsScreenState extends ConsumerState<RecordsScreen> {
  String _search = '';

  bool _matches(Record record) =>
      _search.isEmpty ||
      [
        'name',
        'name_bn',
        'code',
        'phone',
        'owner_name',
      ].any((key) => (record[key] as String?)?.toLowerCase().contains(_search) ?? false);

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context);
    final resource = widget.resource;
    final canWrite = ref.watch(canProvider(resource.write));

    void open([Record? record]) =>
        Navigator.of(context).push(MaterialPageRoute<void>(builder: (_) => RecordForm(resource, existing: record)));

    return Scaffold(
      appBar: AppBar(title: Text(resource.title(l10n))),
      floatingActionButton: canWrite
          ? FloatingActionButton.extended(onPressed: open, icon: const Icon(Icons.add), label: Text(l10n.add))
          : null,
      body: Narrow(
        child: Column(
          children: [
            Padding(
              padding: const EdgeInsets.all(16),
              child: TextField(
                decoration: InputDecoration(labelText: l10n.search, prefixIcon: const Icon(Icons.search)),
                onChanged: (text) => setState(() => _search = text.trim().toLowerCase()),
              ),
            ),
            Expanded(
              child: Loaded(
                ref.watch(recordsProvider(resource.id)),
                onRetry: () => ref.invalidate(recordsProvider(resource.id)),
                builder: (records) {
                  final shown = records.where(_matches).toList();
                  if (shown.isEmpty) return Center(child: Text(l10n.homeEmpty));
                  return ListView.builder(
                    padding: const EdgeInsets.only(bottom: 88),
                    itemCount: shown.length,
                    itemBuilder: (context, index) {
                      final record = shown[index];
                      return ListTile(
                        title: Text(record['name']! as String),
                        subtitle: record['active'] == false ? Text(l10n.inactive) : null,
                        onTap: canWrite ? () => open(record) : null,
                      );
                    },
                  );
                },
              ),
            ),
          ],
        ),
      ),
    );
  }
}

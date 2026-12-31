import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../auth/auth_controller.dart';
import '../l10n/app_localizations.dart';

class LoginScreen extends ConsumerStatefulWidget {
  const LoginScreen({super.key});

  @override
  ConsumerState<LoginScreen> createState() => _LoginScreenState();
}

class _LoginScreenState extends ConsumerState<LoginScreen> {
  final _form = GlobalKey<FormState>();
  final _phone = TextEditingController();
  final _password = TextEditingController();
  bool _busy = false;
  SignInFailure? _failure;

  @override
  void dispose() {
    _phone.dispose();
    _password.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (_busy || !_form.currentState!.validate()) return;
    setState(() {
      _busy = true;
      _failure = null;
    });
    final failure = await ref.read(authProvider.notifier).signIn(_phone.text.trim(), _password.text);
    if (!mounted) return;
    setState(() {
      _busy = false;
      _failure = failure;
    });
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context);
    String? required(String? value) => (value ?? '').trim().isEmpty ? l10n.fieldRequired : null;

    return Scaffold(
      appBar: AppBar(
        title: Text(l10n.appTitle),
        actions: [
          IconButton(
            icon: const Icon(Icons.settings_outlined),
            tooltip: l10n.settings,
            onPressed: () => context.push('/settings'),
          ),
        ],
      ),
      body: Center(
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(24),
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 360),
            child: Form(
              key: _form,
              child: AutofillGroup(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  spacing: 16,
                  children: [
                    TextFormField(
                      controller: _phone,
                      decoration: InputDecoration(labelText: l10n.phone),
                      keyboardType: TextInputType.phone,
                      autofillHints: const [AutofillHints.telephoneNumber],
                      textInputAction: TextInputAction.next,
                      validator: required,
                    ),
                    TextFormField(
                      controller: _password,
                      decoration: InputDecoration(labelText: l10n.password),
                      obscureText: true,
                      autofillHints: const [AutofillHints.password],
                      onFieldSubmitted: (_) => _submit(),
                      validator: required,
                    ),
                    if (_failure case final failure?)
                      Semantics(
                        liveRegion: true,
                        child: Row(
                          spacing: 8,
                          children: [
                            Icon(Icons.error_outline, color: Theme.of(context).colorScheme.error),
                            Expanded(
                              child: Text(switch (failure) {
                                SignInFailure.wrongCredentials => l10n.wrongCredentials,
                                SignInFailure.tooManyAttempts => l10n.tooManyAttempts,
                                SignInFailure.offline => l10n.offline,
                                SignInFailure.unexpected => l10n.unexpectedError,
                              }),
                            ),
                          ],
                        ),
                      ),
                    FilledButton(onPressed: _busy ? null : _submit, child: Text(l10n.signIn)),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

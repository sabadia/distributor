import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:distributor/auth/token_store.dart';

class MemoryTokenStore implements TokenStore {
  MemoryTokenStore([this.token]);

  String? token;

  @override
  Future<String?> read() async => token;

  @override
  Future<void> write(String value) async => token = value;

  @override
  Future<void> clear() async => token = null;
}

/// Follows the API contract: refresh tokens work once and access tokens can expire.
class FakeServer implements HttpClientAdapter {
  static const password = 'correct horse';

  bool offline = false;

  /// What the signed-in user may do in the selected distributor.
  List<String> permissions = const [
    'stock.read',
    'stock.move',
    'stock.adjust',
    'ledger.read',
    'ledger.reverse',
    'purchases.write',
    'payments.write',
    'masters.read',
    'masters.write',
    'shops.write',
    'prices.read',
    'prices.write',
    'costs.read',
    'settings.read',
    'settings.write',
  ];

  final settingWrites = <Map<String, Object?>>[];

  /// Documents posted, as sent.
  final posted = <(String, Map<String, Object?>)>[];

  /// Records by collection path, as the server would list them.
  final records = <String, List<Map<String, Object?>>>{};
  final settings = <Map<String, Object?>>[
    _setting('delivery.same_day', 'bool', 'true'),
    _setting('pricing.method', 'choice', 'trade_price', options: ['trade_price', 'markup', 'commission_off']),
  ];

  static Map<String, Object?> _setting(String key, String kind, String value, {List<String> options = const []}) => {
    'key': key,
    'kind': kind,
    'value': value,
    'default': value,
    'options': options,
    'levels': ['tenant', 'company'],
    'changed': false,
  };
  int refreshes = 0;
  int _issued = 0;
  String _refresh = 'refresh-0';
  String? _access;

  /// Makes the current access token stop working.
  void expireAccess() => _access = null;

  /// Ends the session, as a revoked or reused refresh token does.
  void revoke() {
    _access = null;
    _refresh = 'revoked';
  }

  Dio dio() => Dio(BaseOptions(baseUrl: 'http://api.test'))..httpClientAdapter = this;

  @override
  Future<ResponseBody> fetch(RequestOptions options, Stream<Uint8List>? requestStream, Future<void>? cancel) async {
    if (offline) throw DioException.connectionError(requestOptions: options, reason: 'offline');
    final bytes = requestStream == null ? <int>[] : await requestStream.expand((chunk) => chunk).toList();
    final body = bytes.isEmpty ? <String, Object?>{} : jsonDecode(utf8.decode(bytes)) as Map<String, Object?>;

    switch (options.path) {
      case '/auth/login':
        return body['password'] == password ? _tokens() : _reply(401);
      case '/auth/refresh':
        refreshes++;
        return body['refresh_token'] == _refresh ? _tokens() : _reply(401);
      case '/auth/logout':
        revoke();
        return _reply(204);
      case '/me':
        if (_access == null || options.headers['Authorization'] != 'Bearer $_access') return _reply(401);
        return _reply(200, {
          'id': '00000000-0000-0000-0000-000000000001',
          'name': 'Test Owner',
          'phone': '+8801700000001',
          'memberships': [
            {
              'tenant_id': '00000000-0000-0000-0000-000000000002',
              'tenant_name': 'Alpha',
              'roles': ['owner'],
            },
          ],
        });
      case '/tenant':
        return _reply(200, {
          'id': options.headers['X-Tenant-ID'],
          'name': 'Alpha',
          'roles': ['owner'],
          'permissions': permissions,
        });
      case '/settings':
        return _reply(200, {'settings': settings});
      case '/prices':
        return _reply(200, {
          'prices': [
            {
              'product_id': 'p1',
              'name': 'Soap',
              'pack_name': 'carton',
              'pack_size': 12,
              'shop_price': '105.00',
              'buy_qty': 12,
              'free_qty': 1,
              'effective_from': '2027-01-01',
              if (permissions.contains('costs.read'))
                'costs': {'cost': '90.0000', 'cost_vat': '0.0000', 'margin': '15.0000'},
            },
          ],
        });
      case '/settings/delivery.same_day/changes':
        return _reply(200, {
          'changes': [
            {'value': 'false', 'effective_from': '2027-01-01'},
          ],
        });
      case '/schemes':
        if (options.method == 'GET') return _reply(200, {'items': <Object>[]});
        posted.add((options.path, body));
        return _reply(201, {'id': 's1'});
      case '/stock':
        return _reply(200, {
          'items': [
            {
              'product_id': 'p1',
              'godown_id': 'g1',
              'bucket': 'saleable',
              'quantity': 30,
              if (permissions.contains('costs.read')) 'value': '2500.0000',
            },
          ],
        });
      case '/documents':
        return _reply(200, {
          'items': [
            {
              'id': 'd1',
              'date': '2027-01-02',
              'kind': 'purchase',
              'company_id': 'c1',
              'reference': 'INV-1',
              'memo': '',
              'reversed': false,
            },
          ],
        });
      case '/companies/c1/statement':
        return _reply(200, {
          'items': [
            {
              'document_id': 'd1',
              'date': '2027-01-02',
              'kind': 'purchase',
              'reference': 'INV-1',
              'change': '1200.5000',
              'balance': '1200.5000',
            },
            {
              'document_id': 'd2',
              'date': '2027-01-03',
              'kind': 'payment',
              'reference': '',
              'change': '-1500.0000',
              'balance': '-299.5000',
            },
          ],
        });
      case '/purchases' || '/payments' || '/documents/d1/reverse':
        posted.add((options.path, body));
        return _reply(201, {'id': 'd2'});
      default:
        if (options.path.startsWith('/settings/') && options.method == 'PUT') {
          final setting = settings.firstWhere((s) => options.path == '/settings/${s['key']}');
          final value = body['value']! as String;
          settingWrites.add(body);
          setting['value'] = value.isEmpty ? setting['default'] : value;
          setting['changed'] = value.isNotEmpty;
          return _reply(204);
        }
        const collections = {
          '/companies',
          '/brands',
          '/product-groups',
          '/products',
          '/routes',
          '/areas',
          '/shops',
          '/godowns',
        };
        if (!collections.contains(options.path)) return _reply(404);
        final items = records.putIfAbsent(options.path, () => []);
        if (options.method == 'GET') return _reply(200, {'items': items});
        final id = 'id-${items.length + 1}';
        items.add({'id': id, ...body});
        return _reply(201, {'id': id});
    }
  }

  ResponseBody _tokens() {
    _issued++;
    _access = 'access-$_issued';
    _refresh = 'refresh-$_issued';
    return _reply(200, {'access_token': _access, 'refresh_token': _refresh, 'expires_in': 900});
  }

  ResponseBody _reply(int status, [Object? body]) => ResponseBody.fromString(
    body == null ? '' : jsonEncode(body),
    status,
    headers: {
      if (body != null) Headers.contentTypeHeader: [Headers.jsonContentType],
    },
  );

  @override
  void close({bool force = false}) {}
}

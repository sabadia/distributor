import 'dart:convert';

import '../api/generated/api.dart';
import '../l10n/app_localizations.dart';

/// A record as the contract names its fields.
typedef Record = Map<String, Object?>;

enum FieldKind { text, integer, decimal, toggle, ref, weekdays }

class Field {
  const Field(
    this.key,
    this.label, {
    this.kind = FieldKind.text,
    this.required = false,
    this.ref,
    this.createOnly = false,
    this.sameAs,
  });

  final String key;
  final String Function(AppLocalizations) label;
  final FieldKind kind;
  final bool required;

  /// The id of the resource a [FieldKind.ref] points to.
  final String? ref;

  /// Fixed once the record is saved.
  final bool createOnly;

  /// Offer only referenced records sharing this field's value, such as brands of the chosen company.
  final String? sameAs;
}

class Resource {
  const Resource(
    this.id,
    this.title,
    this.fields, {
    required this.list,
    required this.create,
    required this.update,
    this.write = 'masters.write',
  });

  final String id;
  final String Function(AppLocalizations) title;
  final List<Field> fields;
  final String write;
  final Future<List<Record>> Function(Api api, String tenant) list;
  final Future<void> Function(Api api, String tenant, Record record) create;
  final Future<void> Function(Api api, String tenant, String id, Record record) update;
}

/// Turns generated models into plain records.
List<Record> _records(List<Object> items) => (jsonDecode(jsonEncode(items)) as List).cast<Record>();

Field _name() => Field('name', (l) => l.name, required: true);
Field _active() => Field('active', (l) => l.active, kind: FieldKind.toggle);
Field _company() =>
    Field('company_id', (l) => l.company, kind: FieldKind.ref, ref: 'companies', required: true, createOnly: true);

final resources = <Resource>[
  Resource(
    'companies',
    (l) => l.companies,
    [_name(), _active()],
    list: (api, t) async => _records((await api.tenant.listCompanies(xTenantId: t)).items),
    create: (api, t, r) async => api.tenant.createCompany(xTenantId: t, body: CompanyFields$Request.fromJson(r)),
    update: (api, t, id, r) async =>
        api.tenant.updateCompany(xTenantId: t, id: id, body: CompanyFields$Request.fromJson(r)),
  ),
  Resource(
    'brands',
    (l) => l.brands,
    [_company(), _name(), _active()],
    list: (api, t) async => _records((await api.tenant.listBrands(xTenantId: t)).items),
    create: (api, t, r) async => api.tenant.createBrand(xTenantId: t, body: LabelFields$Request.fromJson(r)),
    update: (api, t, id, r) async =>
        api.tenant.updateBrand(xTenantId: t, id: id, body: LabelFields$Request.fromJson(r)),
  ),
  Resource(
    'product-groups',
    (l) => l.productGroups,
    [_company(), _name(), _active()],
    list: (api, t) async => _records((await api.tenant.listProductGroups(xTenantId: t)).items),
    create: (api, t, r) async => api.tenant.createProductGroup(xTenantId: t, body: LabelFields$Request.fromJson(r)),
    update: (api, t, id, r) async =>
        api.tenant.updateProductGroup(xTenantId: t, id: id, body: LabelFields$Request.fromJson(r)),
  ),
  Resource(
    'products',
    (l) => l.products,
    [
      _company(),
      _name(),
      Field('name_bn', (l) => l.nameBn),
      Field('code', (l) => l.code),
      Field('brand_id', (l) => l.brand, kind: FieldKind.ref, ref: 'brands', sameAs: 'company_id'),
      Field('group_id', (l) => l.productGroup, kind: FieldKind.ref, ref: 'product-groups', sameAs: 'company_id'),
      Field('pack_name', (l) => l.packName, required: true),
      Field('pack_size', (l) => l.packSize, kind: FieldKind.integer, required: true),
      Field('weight_grams', (l) => l.weightGrams, kind: FieldKind.decimal),
      _active(),
    ],
    list: (api, t) async => _records((await api.tenant.listProducts(xTenantId: t)).items),
    create: (api, t, r) async => api.tenant.createProduct(xTenantId: t, body: ProductFields$Request.fromJson(r)),
    update: (api, t, id, r) async =>
        api.tenant.updateProduct(xTenantId: t, id: id, body: ProductFields$Request.fromJson(r)),
  ),
  Resource(
    'areas',
    (l) => l.areas,
    [_name(), Field('parent_id', (l) => l.parentArea, kind: FieldKind.ref, ref: 'areas', createOnly: true), _active()],
    list: (api, t) async => _records((await api.tenant.listAreas(xTenantId: t)).items),
    create: (api, t, r) async => api.tenant.createArea(xTenantId: t, body: AreaFields$Request.fromJson(r)),
    update: (api, t, id, r) async => api.tenant.updateArea(xTenantId: t, id: id, body: AreaFields$Request.fromJson(r)),
  ),
  Resource(
    'routes',
    (l) => l.routes,
    [
      Field('area_id', (l) => l.area, kind: FieldKind.ref, ref: 'areas', required: true),
      _name(),
      Field('weekdays', (l) => l.visitDays, kind: FieldKind.weekdays),
      _active(),
    ],
    list: (api, t) async => _records((await api.tenant.listRoutes(xTenantId: t)).items),
    create: (api, t, r) async => api.tenant.createRoute(xTenantId: t, body: RouteFields$Request.fromJson(r)),
    update: (api, t, id, r) async =>
        api.tenant.updateRoute(xTenantId: t, id: id, body: RouteFields$Request.fromJson(r)),
  ),
  Resource(
    'shops',
    (l) => l.shops,
    [
      Field('route_id', (l) => l.route, kind: FieldKind.ref, ref: 'routes', required: true),
      _name(),
      Field('name_bn', (l) => l.nameBn),
      Field('owner_name', (l) => l.ownerName),
      Field('phone', (l) => l.phone),
      Field('address', (l) => l.address),
      _active(),
    ],
    write: 'shops.write',
    list: (api, t) async => _records((await api.tenant.listShops(xTenantId: t)).items),
    create: (api, t, r) async => api.tenant.createShop(xTenantId: t, body: ShopFields$Request.fromJson(r)),
    update: (api, t, id, r) async => api.tenant.updateShop(xTenantId: t, id: id, body: ShopFields$Request.fromJson(r)),
  ),
  Resource(
    'staff',
    (l) => l.staff,
    [_name(), Field('designation', (l) => l.designation, required: true), Field('phone', (l) => l.phone), _active()],
    list: (api, t) async => _records((await api.tenant.listStaff(xTenantId: t)).items),
    create: (api, t, r) async => api.tenant.createStaffMember(xTenantId: t, body: StaffFields$Request.fromJson(r)),
    update: (api, t, id, r) async =>
        api.tenant.updateStaffMember(xTenantId: t, id: id, body: StaffFields$Request.fromJson(r)),
  ),
  Resource(
    'vehicles',
    (l) => l.vehicles,
    [_name(), _active()],
    list: (api, t) async => _records((await api.tenant.listVehicles(xTenantId: t)).items),
    create: (api, t, r) async => api.tenant.createVehicle(xTenantId: t, body: AssetFields$Request.fromJson(r)),
    update: (api, t, id, r) async =>
        api.tenant.updateVehicle(xTenantId: t, id: id, body: AssetFields$Request.fromJson(r)),
  ),
  Resource(
    'godowns',
    (l) => l.godowns,
    [_name(), _active()],
    list: (api, t) async => _records((await api.tenant.listGodowns(xTenantId: t)).items),
    create: (api, t, r) async => api.tenant.createGodown(xTenantId: t, body: AssetFields$Request.fromJson(r)),
    update: (api, t, id, r) async =>
        api.tenant.updateGodown(xTenantId: t, id: id, body: AssetFields$Request.fromJson(r)),
  ),
];

Resource resourceById(String id) => resources.firstWhere((r) => r.id == id);

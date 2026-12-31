// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'tenant_output_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

TenantOutputBody$Request _$TenantOutputBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['id', 'name', 'permissions', 'roles'],
    requiredKeys: const ['id', 'name', 'permissions', 'roles'],
    disallowNullValues: const ['id', 'name', 'permissions', 'roles'],
  );
  return TenantOutputBody$Request(
    id: json['id'] as String,
    name: json['name'] as String,
    permissions: (json['permissions'] as List<dynamic>).map((e) => e as String).toList(),
    roles: (json['roles'] as List<dynamic>).map((e) => e as String).toList(),
  );
}

Map<String, dynamic> _$TenantOutputBody$RequestToJson(TenantOutputBody$Request instance) => <String, dynamic>{
  'id': instance.id,
  'name': instance.name,
  'permissions': instance.permissions,
  'roles': instance.roles,
};

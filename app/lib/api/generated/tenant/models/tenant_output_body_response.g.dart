// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'tenant_output_body_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

TenantOutputBody$Response _$TenantOutputBody$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'id', 'name', 'permissions', 'roles'],
    requiredKeys: const ['id', 'name', 'permissions', 'roles'],
    disallowNullValues: const [r'$schema', 'id', 'name', 'permissions', 'roles'],
  );
  return TenantOutputBody$Response(
    schema: json[r'$schema'] as String?,
    id: json['id'] as String,
    name: json['name'] as String,
    permissions: (json['permissions'] as List<dynamic>).map((e) => e as String).toList(),
    roles: (json['roles'] as List<dynamic>).map((e) => e as String).toList(),
  );
}

Map<String, dynamic> _$TenantOutputBody$ResponseToJson(TenantOutputBody$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'id': instance.id,
  'name': instance.name,
  'permissions': instance.permissions,
  'roles': instance.roles,
};

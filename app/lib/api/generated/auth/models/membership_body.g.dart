// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'membership_body.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

MembershipBody _$MembershipBodyFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['roles', 'tenant_id', 'tenant_name'],
    requiredKeys: const ['roles', 'tenant_id', 'tenant_name'],
    disallowNullValues: const ['roles', 'tenant_id', 'tenant_name'],
  );
  return MembershipBody(
    roles: (json['roles'] as List<dynamic>).map((e) => e as String).toList(),
    tenantId: json['tenant_id'] as String,
    tenantName: json['tenant_name'] as String,
  );
}

Map<String, dynamic> _$MembershipBodyToJson(MembershipBody instance) => <String, dynamic>{
  'roles': instance.roles,
  'tenant_id': instance.tenantId,
  'tenant_name': instance.tenantName,
};

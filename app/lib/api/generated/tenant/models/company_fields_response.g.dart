// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'company_fields_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

CompanyFields$Response _$CompanyFields$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'active', 'name'],
    requiredKeys: const ['active', 'name'],
    disallowNullValues: const [r'$schema', 'active', 'name'],
  );
  return CompanyFields$Response(
    schema: json[r'$schema'] as String?,
    active: json['active'] as bool,
    name: json['name'] as String,
  );
}

Map<String, dynamic> _$CompanyFields$ResponseToJson(CompanyFields$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'active': instance.active,
  'name': instance.name,
};

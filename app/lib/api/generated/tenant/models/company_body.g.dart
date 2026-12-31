// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'company_body.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

CompanyBody _$CompanyBodyFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['active', 'id', 'name'],
    requiredKeys: const ['active', 'id', 'name'],
    disallowNullValues: const ['active', 'id', 'name'],
  );
  return CompanyBody(active: json['active'] as bool, id: json['id'] as String, name: json['name'] as String);
}

Map<String, dynamic> _$CompanyBodyToJson(CompanyBody instance) => <String, dynamic>{
  'active': instance.active,
  'id': instance.id,
  'name': instance.name,
};

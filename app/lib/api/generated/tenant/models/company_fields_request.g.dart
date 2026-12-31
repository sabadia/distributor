// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'company_fields_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

CompanyFields$Request _$CompanyFields$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['active', 'name'],
    requiredKeys: const ['active', 'name'],
    disallowNullValues: const ['active', 'name'],
  );
  return CompanyFields$Request(active: json['active'] as bool, name: json['name'] as String);
}

Map<String, dynamic> _$CompanyFields$RequestToJson(CompanyFields$Request instance) => <String, dynamic>{
  'active': instance.active,
  'name': instance.name,
};

// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'company_body.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

CompanyBody _$CompanyBodyFromJson(Map<String, dynamic> json) {
  $checkKeys(json, allowedKeys: const ['id'], requiredKeys: const ['id'], disallowNullValues: const ['id']);
  return CompanyBody(id: json['id'] as String);
}

Map<String, dynamic> _$CompanyBodyToJson(CompanyBody instance) => <String, dynamic>{'id': instance.id};

// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'label_body.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

LabelBody _$LabelBodyFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['active', 'company_id', 'id', 'name'],
    requiredKeys: const ['active', 'company_id', 'id', 'name'],
    disallowNullValues: const ['active', 'company_id', 'id', 'name'],
  );
  return LabelBody(
    active: json['active'] as bool,
    companyId: json['company_id'] as String,
    id: json['id'] as String,
    name: json['name'] as String,
  );
}

Map<String, dynamic> _$LabelBodyToJson(LabelBody instance) => <String, dynamic>{
  'active': instance.active,
  'company_id': instance.companyId,
  'id': instance.id,
  'name': instance.name,
};

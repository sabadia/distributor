// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'label_fields_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

LabelFields$Request _$LabelFields$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['active', 'company_id', 'name'],
    requiredKeys: const ['active', 'company_id', 'name'],
    disallowNullValues: const ['active', 'company_id', 'name'],
  );
  return LabelFields$Request(
    active: json['active'] as bool,
    companyId: json['company_id'] as String,
    name: json['name'] as String,
  );
}

Map<String, dynamic> _$LabelFields$RequestToJson(LabelFields$Request instance) => <String, dynamic>{
  'active': instance.active,
  'company_id': instance.companyId,
  'name': instance.name,
};

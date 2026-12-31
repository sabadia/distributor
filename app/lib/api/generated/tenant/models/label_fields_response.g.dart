// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'label_fields_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

LabelFields$Response _$LabelFields$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'active', 'company_id', 'name'],
    requiredKeys: const ['active', 'company_id', 'name'],
    disallowNullValues: const [r'$schema', 'active', 'company_id', 'name'],
  );
  return LabelFields$Response(
    schema: json[r'$schema'] as String?,
    active: json['active'] as bool,
    companyId: json['company_id'] as String,
    name: json['name'] as String,
  );
}

Map<String, dynamic> _$LabelFields$ResponseToJson(LabelFields$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'active': instance.active,
  'company_id': instance.companyId,
  'name': instance.name,
};

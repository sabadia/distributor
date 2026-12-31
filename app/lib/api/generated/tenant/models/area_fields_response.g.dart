// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'area_fields_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

AreaFields$Response _$AreaFields$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'active', 'name', 'parent_id'],
    requiredKeys: const ['active', 'name'],
    disallowNullValues: const [r'$schema', 'active', 'name', 'parent_id'],
  );
  return AreaFields$Response(
    schema: json[r'$schema'] as String?,
    active: json['active'] as bool,
    name: json['name'] as String,
    parentId: json['parent_id'] as String?,
  );
}

Map<String, dynamic> _$AreaFields$ResponseToJson(AreaFields$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'active': instance.active,
  'name': instance.name,
  'parent_id': ?instance.parentId,
};

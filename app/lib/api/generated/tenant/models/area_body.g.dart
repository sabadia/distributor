// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'area_body.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

AreaBody _$AreaBodyFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['active', 'id', 'name', 'parent_id'],
    requiredKeys: const ['active', 'id', 'name'],
    disallowNullValues: const ['active', 'id', 'name', 'parent_id'],
  );
  return AreaBody(
    active: json['active'] as bool,
    id: json['id'] as String,
    name: json['name'] as String,
    parentId: json['parent_id'] as String?,
  );
}

Map<String, dynamic> _$AreaBodyToJson(AreaBody instance) => <String, dynamic>{
  'active': instance.active,
  'id': instance.id,
  'name': instance.name,
  'parent_id': ?instance.parentId,
};

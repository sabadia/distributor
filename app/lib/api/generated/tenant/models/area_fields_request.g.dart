// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'area_fields_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

AreaFields$Request _$AreaFields$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['active', 'name', 'parent_id'],
    requiredKeys: const ['active', 'name'],
    disallowNullValues: const ['active', 'name', 'parent_id'],
  );
  return AreaFields$Request(
    active: json['active'] as bool,
    name: json['name'] as String,
    parentId: json['parent_id'] as String?,
  );
}

Map<String, dynamic> _$AreaFields$RequestToJson(AreaFields$Request instance) => <String, dynamic>{
  'active': instance.active,
  'name': instance.name,
  'parent_id': ?instance.parentId,
};

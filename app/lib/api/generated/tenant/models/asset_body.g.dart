// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'asset_body.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

AssetBody _$AssetBodyFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['active', 'id', 'name'],
    requiredKeys: const ['active', 'id', 'name'],
    disallowNullValues: const ['active', 'id', 'name'],
  );
  return AssetBody(active: json['active'] as bool, id: json['id'] as String, name: json['name'] as String);
}

Map<String, dynamic> _$AssetBodyToJson(AssetBody instance) => <String, dynamic>{
  'active': instance.active,
  'id': instance.id,
  'name': instance.name,
};

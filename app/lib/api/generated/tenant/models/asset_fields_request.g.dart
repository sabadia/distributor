// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'asset_fields_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

AssetFields$Request _$AssetFields$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['active', 'name'],
    requiredKeys: const ['active', 'name'],
    disallowNullValues: const ['active', 'name'],
  );
  return AssetFields$Request(active: json['active'] as bool, name: json['name'] as String);
}

Map<String, dynamic> _$AssetFields$RequestToJson(AssetFields$Request instance) => <String, dynamic>{
  'active': instance.active,
  'name': instance.name,
};

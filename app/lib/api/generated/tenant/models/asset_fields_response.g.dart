// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'asset_fields_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

AssetFields$Response _$AssetFields$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'active', 'name'],
    requiredKeys: const ['active', 'name'],
    disallowNullValues: const [r'$schema', 'active', 'name'],
  );
  return AssetFields$Response(
    schema: json[r'$schema'] as String?,
    active: json['active'] as bool,
    name: json['name'] as String,
  );
}

Map<String, dynamic> _$AssetFields$ResponseToJson(AssetFields$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'active': instance.active,
  'name': instance.name,
};

// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'list_output_asset_body_body_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ListOutputAssetBodyBody$Response _$ListOutputAssetBodyBody$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'items'],
    requiredKeys: const ['items'],
    disallowNullValues: const [r'$schema', 'items'],
  );
  return ListOutputAssetBodyBody$Response(
    schema: json[r'$schema'] as String?,
    items: (json['items'] as List<dynamic>).map((e) => AssetBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$ListOutputAssetBodyBody$ResponseToJson(ListOutputAssetBodyBody$Response instance) =>
    <String, dynamic>{r'$schema': ?instance.schema, 'items': instance.items.map((e) => e.toJson()).toList()};

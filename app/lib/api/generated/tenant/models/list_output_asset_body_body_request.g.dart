// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'list_output_asset_body_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ListOutputAssetBodyBody$Request _$ListOutputAssetBodyBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(json, allowedKeys: const ['items'], requiredKeys: const ['items'], disallowNullValues: const ['items']);
  return ListOutputAssetBodyBody$Request(
    items: (json['items'] as List<dynamic>).map((e) => AssetBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$ListOutputAssetBodyBody$RequestToJson(ListOutputAssetBodyBody$Request instance) =>
    <String, dynamic>{'items': instance.items.map((e) => e.toJson()).toList()};

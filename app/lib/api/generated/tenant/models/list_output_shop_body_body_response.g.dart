// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'list_output_shop_body_body_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ListOutputShopBodyBody$Response _$ListOutputShopBodyBody$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'items'],
    requiredKeys: const ['items'],
    disallowNullValues: const [r'$schema', 'items'],
  );
  return ListOutputShopBodyBody$Response(
    schema: json[r'$schema'] as String?,
    items: (json['items'] as List<dynamic>).map((e) => ShopBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$ListOutputShopBodyBody$ResponseToJson(ListOutputShopBodyBody$Response instance) =>
    <String, dynamic>{r'$schema': ?instance.schema, 'items': instance.items.map((e) => e.toJson()).toList()};

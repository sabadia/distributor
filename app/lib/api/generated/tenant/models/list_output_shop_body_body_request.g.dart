// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'list_output_shop_body_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ListOutputShopBodyBody$Request _$ListOutputShopBodyBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(json, allowedKeys: const ['items'], requiredKeys: const ['items'], disallowNullValues: const ['items']);
  return ListOutputShopBodyBody$Request(
    items: (json['items'] as List<dynamic>).map((e) => ShopBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$ListOutputShopBodyBody$RequestToJson(ListOutputShopBodyBody$Request instance) =>
    <String, dynamic>{'items': instance.items.map((e) => e.toJson()).toList()};

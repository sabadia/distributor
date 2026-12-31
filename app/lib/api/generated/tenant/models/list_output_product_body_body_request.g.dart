// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'list_output_product_body_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ListOutputProductBodyBody$Request _$ListOutputProductBodyBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(json, allowedKeys: const ['items'], requiredKeys: const ['items'], disallowNullValues: const ['items']);
  return ListOutputProductBodyBody$Request(
    items: (json['items'] as List<dynamic>).map((e) => ProductBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$ListOutputProductBodyBody$RequestToJson(ListOutputProductBodyBody$Request instance) =>
    <String, dynamic>{'items': instance.items.map((e) => e.toJson()).toList()};

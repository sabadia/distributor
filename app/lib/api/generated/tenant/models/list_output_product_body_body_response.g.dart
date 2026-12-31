// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'list_output_product_body_body_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ListOutputProductBodyBody$Response _$ListOutputProductBodyBody$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'items'],
    requiredKeys: const ['items'],
    disallowNullValues: const [r'$schema', 'items'],
  );
  return ListOutputProductBodyBody$Response(
    schema: json[r'$schema'] as String?,
    items: (json['items'] as List<dynamic>).map((e) => ProductBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$ListOutputProductBodyBody$ResponseToJson(ListOutputProductBodyBody$Response instance) =>
    <String, dynamic>{r'$schema': ?instance.schema, 'items': instance.items.map((e) => e.toJson()).toList()};

// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'list_output_area_body_body_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ListOutputAreaBodyBody$Response _$ListOutputAreaBodyBody$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'items'],
    requiredKeys: const ['items'],
    disallowNullValues: const [r'$schema', 'items'],
  );
  return ListOutputAreaBodyBody$Response(
    schema: json[r'$schema'] as String?,
    items: (json['items'] as List<dynamic>).map((e) => AreaBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$ListOutputAreaBodyBody$ResponseToJson(ListOutputAreaBodyBody$Response instance) =>
    <String, dynamic>{r'$schema': ?instance.schema, 'items': instance.items.map((e) => e.toJson()).toList()};

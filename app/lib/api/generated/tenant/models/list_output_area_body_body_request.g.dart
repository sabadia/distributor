// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'list_output_area_body_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ListOutputAreaBodyBody$Request _$ListOutputAreaBodyBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(json, allowedKeys: const ['items'], requiredKeys: const ['items'], disallowNullValues: const ['items']);
  return ListOutputAreaBodyBody$Request(
    items: (json['items'] as List<dynamic>).map((e) => AreaBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$ListOutputAreaBodyBody$RequestToJson(ListOutputAreaBodyBody$Request instance) =>
    <String, dynamic>{'items': instance.items.map((e) => e.toJson()).toList()};

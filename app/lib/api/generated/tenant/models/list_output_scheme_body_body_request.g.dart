// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'list_output_scheme_body_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ListOutputSchemeBodyBody$Request _$ListOutputSchemeBodyBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(json, allowedKeys: const ['items'], requiredKeys: const ['items'], disallowNullValues: const ['items']);
  return ListOutputSchemeBodyBody$Request(
    items: (json['items'] as List<dynamic>).map((e) => SchemeBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$ListOutputSchemeBodyBody$RequestToJson(ListOutputSchemeBodyBody$Request instance) =>
    <String, dynamic>{'items': instance.items.map((e) => e.toJson()).toList()};

// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'list_output_holding_body_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ListOutputHoldingBodyBody$Request _$ListOutputHoldingBodyBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(json, allowedKeys: const ['items'], requiredKeys: const ['items'], disallowNullValues: const ['items']);
  return ListOutputHoldingBodyBody$Request(
    items: (json['items'] as List<dynamic>).map((e) => HoldingBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$ListOutputHoldingBodyBody$RequestToJson(ListOutputHoldingBodyBody$Request instance) =>
    <String, dynamic>{'items': instance.items.map((e) => e.toJson()).toList()};

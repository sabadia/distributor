// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'list_output_route_body_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ListOutputRouteBodyBody$Request _$ListOutputRouteBodyBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(json, allowedKeys: const ['items'], requiredKeys: const ['items'], disallowNullValues: const ['items']);
  return ListOutputRouteBodyBody$Request(
    items: (json['items'] as List<dynamic>).map((e) => RouteBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$ListOutputRouteBodyBody$RequestToJson(ListOutputRouteBodyBody$Request instance) =>
    <String, dynamic>{'items': instance.items.map((e) => e.toJson()).toList()};

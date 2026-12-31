// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'route_body.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

RouteBody _$RouteBodyFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['active', 'area_id', 'id', 'name', 'weekdays'],
    requiredKeys: const ['active', 'area_id', 'id', 'name', 'weekdays'],
    disallowNullValues: const ['active', 'area_id', 'id', 'name', 'weekdays'],
  );
  return RouteBody(
    active: json['active'] as bool,
    areaId: json['area_id'] as String,
    id: json['id'] as String,
    name: json['name'] as String,
    weekdays: RouteBody._read_weekdays(json['weekdays']),
  );
}

Map<String, dynamic> _$RouteBodyToJson(RouteBody instance) => <String, dynamic>{
  'active': instance.active,
  'area_id': instance.areaId,
  'id': instance.id,
  'name': instance.name,
  'weekdays': ?RouteBody._write_weekdays(instance.weekdays),
};

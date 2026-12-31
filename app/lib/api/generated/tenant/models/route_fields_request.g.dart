// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'route_fields_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

RouteFields$Request _$RouteFields$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['active', 'area_id', 'name', 'weekdays'],
    requiredKeys: const ['active', 'area_id', 'name', 'weekdays'],
    disallowNullValues: const ['active', 'area_id', 'name', 'weekdays'],
  );
  return RouteFields$Request(
    active: json['active'] as bool,
    areaId: json['area_id'] as String,
    name: json['name'] as String,
    weekdays: RouteFields$Request._read_weekdays(json['weekdays']),
  );
}

Map<String, dynamic> _$RouteFields$RequestToJson(RouteFields$Request instance) => <String, dynamic>{
  'active': instance.active,
  'area_id': instance.areaId,
  'name': instance.name,
  'weekdays': ?RouteFields$Request._write_weekdays(instance.weekdays),
};

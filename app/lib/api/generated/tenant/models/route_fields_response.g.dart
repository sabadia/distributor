// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'route_fields_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

RouteFields$Response _$RouteFields$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'active', 'area_id', 'name', 'weekdays'],
    requiredKeys: const ['active', 'area_id', 'name', 'weekdays'],
    disallowNullValues: const [r'$schema', 'active', 'area_id', 'name', 'weekdays'],
  );
  return RouteFields$Response(
    schema: json[r'$schema'] as String?,
    active: json['active'] as bool,
    areaId: json['area_id'] as String,
    name: json['name'] as String,
    weekdays: RouteFields$Response._read_weekdays(json['weekdays']),
  );
}

Map<String, dynamic> _$RouteFields$ResponseToJson(RouteFields$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'active': instance.active,
  'area_id': instance.areaId,
  'name': instance.name,
  'weekdays': ?RouteFields$Response._write_weekdays(instance.weekdays),
};

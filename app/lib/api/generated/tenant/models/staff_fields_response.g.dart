// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'staff_fields_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

StaffFields$Response _$StaffFields$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'active', 'designation', 'name', 'phone'],
    requiredKeys: const ['active', 'designation', 'name'],
    disallowNullValues: const [r'$schema', 'active', 'designation', 'name', 'phone'],
  );
  return StaffFields$Response(
    schema: json[r'$schema'] as String?,
    active: json['active'] as bool,
    designation: json['designation'] as String,
    name: json['name'] as String,
    phone: json['phone'] as String?,
  );
}

Map<String, dynamic> _$StaffFields$ResponseToJson(StaffFields$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'active': instance.active,
  'designation': instance.designation,
  'name': instance.name,
  'phone': ?instance.phone,
};

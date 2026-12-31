// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'staff_body.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

StaffBody _$StaffBodyFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['active', 'designation', 'id', 'name', 'phone'],
    requiredKeys: const ['active', 'designation', 'id', 'name'],
    disallowNullValues: const ['active', 'designation', 'id', 'name', 'phone'],
  );
  return StaffBody(
    active: json['active'] as bool,
    designation: json['designation'] as String,
    id: json['id'] as String,
    name: json['name'] as String,
    phone: json['phone'] as String?,
  );
}

Map<String, dynamic> _$StaffBodyToJson(StaffBody instance) => <String, dynamic>{
  'active': instance.active,
  'designation': instance.designation,
  'id': instance.id,
  'name': instance.name,
  'phone': ?instance.phone,
};

// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'staff_fields_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

StaffFields$Request _$StaffFields$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['active', 'designation', 'name', 'phone'],
    requiredKeys: const ['active', 'designation', 'name'],
    disallowNullValues: const ['active', 'designation', 'name', 'phone'],
  );
  return StaffFields$Request(
    active: json['active'] as bool,
    designation: json['designation'] as String,
    name: json['name'] as String,
    phone: json['phone'] as String?,
  );
}

Map<String, dynamic> _$StaffFields$RequestToJson(StaffFields$Request instance) => <String, dynamic>{
  'active': instance.active,
  'designation': instance.designation,
  'name': instance.name,
  'phone': ?instance.phone,
};

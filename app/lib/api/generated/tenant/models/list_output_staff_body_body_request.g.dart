// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'list_output_staff_body_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ListOutputStaffBodyBody$Request _$ListOutputStaffBodyBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(json, allowedKeys: const ['items'], requiredKeys: const ['items'], disallowNullValues: const ['items']);
  return ListOutputStaffBodyBody$Request(
    items: (json['items'] as List<dynamic>).map((e) => StaffBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$ListOutputStaffBodyBody$RequestToJson(ListOutputStaffBodyBody$Request instance) =>
    <String, dynamic>{'items': instance.items.map((e) => e.toJson()).toList()};

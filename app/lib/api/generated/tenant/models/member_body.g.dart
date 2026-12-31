// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'member_body.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

MemberBody _$MemberBodyFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['name', 'phone', 'roles', 'user_id'],
    requiredKeys: const ['name', 'phone', 'roles', 'user_id'],
    disallowNullValues: const ['name', 'phone', 'roles', 'user_id'],
  );
  return MemberBody(
    name: json['name'] as String,
    phone: json['phone'] as String,
    roles: (json['roles'] as List<dynamic>).map((e) => e as String).toList(),
    userId: json['user_id'] as String,
  );
}

Map<String, dynamic> _$MemberBodyToJson(MemberBody instance) => <String, dynamic>{
  'name': instance.name,
  'phone': instance.phone,
  'roles': instance.roles,
  'user_id': instance.userId,
};

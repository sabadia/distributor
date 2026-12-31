// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'me_output_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

MeOutputBody$Request _$MeOutputBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['id', 'memberships', 'name', 'phone'],
    requiredKeys: const ['id', 'memberships', 'name', 'phone'],
    disallowNullValues: const ['id', 'memberships', 'name', 'phone'],
  );
  return MeOutputBody$Request(
    id: json['id'] as String,
    memberships: (json['memberships'] as List<dynamic>)
        .map((e) => MembershipBody.fromJson(e as Map<String, dynamic>))
        .toList(),
    name: json['name'] as String,
    phone: json['phone'] as String,
  );
}

Map<String, dynamic> _$MeOutputBody$RequestToJson(MeOutputBody$Request instance) => <String, dynamic>{
  'id': instance.id,
  'memberships': instance.memberships.map((e) => e.toJson()).toList(),
  'name': instance.name,
  'phone': instance.phone,
};

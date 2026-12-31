// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'me_output_body_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

MeOutputBody$Response _$MeOutputBody$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'id', 'memberships', 'name', 'phone'],
    requiredKeys: const ['id', 'memberships', 'name', 'phone'],
    disallowNullValues: const [r'$schema', 'id', 'memberships', 'name', 'phone'],
  );
  return MeOutputBody$Response(
    schema: json[r'$schema'] as String?,
    id: json['id'] as String,
    memberships: (json['memberships'] as List<dynamic>)
        .map((e) => MembershipBody.fromJson(e as Map<String, dynamic>))
        .toList(),
    name: json['name'] as String,
    phone: json['phone'] as String,
  );
}

Map<String, dynamic> _$MeOutputBody$ResponseToJson(MeOutputBody$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'id': instance.id,
  'memberships': instance.memberships.map((e) => e.toJson()).toList(),
  'name': instance.name,
  'phone': instance.phone,
};

// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'members_output_body_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

MembersOutputBody$Response _$MembersOutputBody$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'members'],
    requiredKeys: const ['members'],
    disallowNullValues: const [r'$schema', 'members'],
  );
  return MembersOutputBody$Response(
    schema: json[r'$schema'] as String?,
    members: (json['members'] as List<dynamic>).map((e) => MemberBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$MembersOutputBody$ResponseToJson(MembersOutputBody$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'members': instance.members.map((e) => e.toJson()).toList(),
};

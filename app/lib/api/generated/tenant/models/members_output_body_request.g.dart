// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'members_output_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

MembersOutputBody$Request _$MembersOutputBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['members'],
    requiredKeys: const ['members'],
    disallowNullValues: const ['members'],
  );
  return MembersOutputBody$Request(
    members: (json['members'] as List<dynamic>).map((e) => MemberBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$MembersOutputBody$RequestToJson(MembersOutputBody$Request instance) => <String, dynamic>{
  'members': instance.members.map((e) => e.toJson()).toList(),
};

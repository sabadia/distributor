// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'reverse_input_body_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ReverseInputBody$Response _$ReverseInputBody$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'date', 'reason'],
    requiredKeys: const ['reason'],
    disallowNullValues: const [r'$schema', 'date', 'reason'],
  );
  return ReverseInputBody$Response(
    schema: json[r'$schema'] as String?,
    date: json['date'] as String?,
    reason: json['reason'] as String,
  );
}

Map<String, dynamic> _$ReverseInputBody$ResponseToJson(ReverseInputBody$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'date': ?instance.date,
  'reason': instance.reason,
};

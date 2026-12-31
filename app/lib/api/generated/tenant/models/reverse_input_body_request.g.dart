// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'reverse_input_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ReverseInputBody$Request _$ReverseInputBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['date', 'reason'],
    requiredKeys: const ['reason'],
    disallowNullValues: const ['date', 'reason'],
  );
  return ReverseInputBody$Request(date: json['date'] as String?, reason: json['reason'] as String);
}

Map<String, dynamic> _$ReverseInputBody$RequestToJson(ReverseInputBody$Request instance) => <String, dynamic>{
  'date': ?instance.date,
  'reason': instance.reason,
};

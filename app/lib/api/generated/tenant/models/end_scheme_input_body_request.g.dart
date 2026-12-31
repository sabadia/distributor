// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'end_scheme_input_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

EndSchemeInputBody$Request _$EndSchemeInputBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(json, allowedKeys: const ['last_day'], disallowNullValues: const ['last_day']);
  return EndSchemeInputBody$Request(lastDay: json['last_day'] as String?);
}

Map<String, dynamic> _$EndSchemeInputBody$RequestToJson(EndSchemeInputBody$Request instance) => <String, dynamic>{
  'last_day': ?instance.lastDay,
};

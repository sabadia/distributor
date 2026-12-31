// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'end_scheme_input_body_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

EndSchemeInputBody$Response _$EndSchemeInputBody$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(json, allowedKeys: const [r'$schema', 'last_day'], disallowNullValues: const [r'$schema', 'last_day']);
  return EndSchemeInputBody$Response(schema: json[r'$schema'] as String?, lastDay: json['last_day'] as String?);
}

Map<String, dynamic> _$EndSchemeInputBody$ResponseToJson(EndSchemeInputBody$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'last_day': ?instance.lastDay,
};

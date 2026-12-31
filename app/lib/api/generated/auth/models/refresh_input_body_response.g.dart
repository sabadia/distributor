// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'refresh_input_body_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

RefreshInputBody$Response _$RefreshInputBody$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'refresh_token'],
    requiredKeys: const ['refresh_token'],
    disallowNullValues: const [r'$schema', 'refresh_token'],
  );
  return RefreshInputBody$Response(schema: json[r'$schema'] as String?, refreshToken: json['refresh_token'] as String);
}

Map<String, dynamic> _$RefreshInputBody$ResponseToJson(RefreshInputBody$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'refresh_token': instance.refreshToken,
};

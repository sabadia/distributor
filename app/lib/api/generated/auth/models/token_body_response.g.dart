// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'token_body_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

TokenBody$Response _$TokenBody$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'access_token', 'expires_in', 'refresh_token'],
    requiredKeys: const ['access_token', 'expires_in', 'refresh_token'],
    disallowNullValues: const [r'$schema', 'access_token', 'expires_in', 'refresh_token'],
  );
  return TokenBody$Response(
    schema: json[r'$schema'] as String?,
    accessToken: json['access_token'] as String,
    expiresIn: TokenBody$Response._read_expiresIn(json['expires_in']),
    refreshToken: json['refresh_token'] as String,
  );
}

Map<String, dynamic> _$TokenBody$ResponseToJson(TokenBody$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'access_token': instance.accessToken,
  'expires_in': ?TokenBody$Response._write_expiresIn(instance.expiresIn),
  'refresh_token': instance.refreshToken,
};

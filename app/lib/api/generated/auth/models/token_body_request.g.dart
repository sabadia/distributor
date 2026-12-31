// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'token_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

TokenBody$Request _$TokenBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['access_token', 'expires_in', 'refresh_token'],
    requiredKeys: const ['access_token', 'expires_in', 'refresh_token'],
    disallowNullValues: const ['access_token', 'expires_in', 'refresh_token'],
  );
  return TokenBody$Request(
    accessToken: json['access_token'] as String,
    expiresIn: TokenBody$Request._read_expiresIn(json['expires_in']),
    refreshToken: json['refresh_token'] as String,
  );
}

Map<String, dynamic> _$TokenBody$RequestToJson(TokenBody$Request instance) => <String, dynamic>{
  'access_token': instance.accessToken,
  'expires_in': ?TokenBody$Request._write_expiresIn(instance.expiresIn),
  'refresh_token': instance.refreshToken,
};

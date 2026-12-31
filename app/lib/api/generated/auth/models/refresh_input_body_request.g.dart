// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'refresh_input_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

RefreshInputBody$Request _$RefreshInputBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['refresh_token'],
    requiredKeys: const ['refresh_token'],
    disallowNullValues: const ['refresh_token'],
  );
  return RefreshInputBody$Request(refreshToken: json['refresh_token'] as String);
}

Map<String, dynamic> _$RefreshInputBody$RequestToJson(RefreshInputBody$Request instance) => <String, dynamic>{
  'refresh_token': instance.refreshToken,
};

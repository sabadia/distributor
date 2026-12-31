// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'login_input_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

LoginInputBody$Request _$LoginInputBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['device', 'password', 'phone'],
    requiredKeys: const ['device', 'password', 'phone'],
    disallowNullValues: const ['device', 'password', 'phone'],
  );
  return LoginInputBody$Request(
    device: json['device'] as String,
    password: json['password'] as String,
    phone: json['phone'] as String,
  );
}

Map<String, dynamic> _$LoginInputBody$RequestToJson(LoginInputBody$Request instance) => <String, dynamic>{
  'device': instance.device,
  'password': instance.password,
  'phone': instance.phone,
};

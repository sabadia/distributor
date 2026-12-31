// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'login_input_body_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

LoginInputBody$Response _$LoginInputBody$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'device', 'password', 'phone'],
    requiredKeys: const ['device', 'password', 'phone'],
    disallowNullValues: const [r'$schema', 'device', 'password', 'phone'],
  );
  return LoginInputBody$Response(
    schema: json[r'$schema'] as String?,
    device: json['device'] as String,
    password: json['password'] as String,
    phone: json['phone'] as String,
  );
}

Map<String, dynamic> _$LoginInputBody$ResponseToJson(LoginInputBody$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'device': instance.device,
  'password': instance.password,
  'phone': instance.phone,
};

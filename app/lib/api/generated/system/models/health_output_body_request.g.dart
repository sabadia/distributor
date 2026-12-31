// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'health_output_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

HealthOutputBody$Request _$HealthOutputBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(json, allowedKeys: const ['status'], requiredKeys: const ['status'], disallowNullValues: const ['status']);
  return HealthOutputBody$Request(status: HealthOutputBody$Request._read_status(json['status']));
}

Map<String, dynamic> _$HealthOutputBody$RequestToJson(HealthOutputBody$Request instance) => <String, dynamic>{
  'status': ?HealthOutputBody$Request._write_status(instance.status),
};

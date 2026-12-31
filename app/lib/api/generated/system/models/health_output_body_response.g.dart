// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'health_output_body_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

HealthOutputBody$Response _$HealthOutputBody$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'status'],
    requiredKeys: const ['status'],
    disallowNullValues: const [r'$schema', 'status'],
  );
  return HealthOutputBody$Response(
    schema: json[r'$schema'] as String?,
    status: HealthOutputBody$Response._read_status(json['status']),
  );
}

Map<String, dynamic> _$HealthOutputBody$ResponseToJson(HealthOutputBody$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'status': ?HealthOutputBody$Response._write_status(instance.status),
};

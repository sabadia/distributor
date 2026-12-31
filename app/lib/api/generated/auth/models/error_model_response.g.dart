// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'error_model_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ErrorModel$Response _$ErrorModel$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'detail', 'errors', 'instance', 'status', 'title', 'type'],
    disallowNullValues: const [r'$schema', 'detail', 'instance', 'status', 'title', 'type'],
  );
  return ErrorModel$Response(
    schema: json[r'$schema'] as String?,
    detail: json['detail'] as String?,
    errors: (json['errors'] as List<dynamic>?)?.map((e) => ErrorDetail.fromJson(e as Map<String, dynamic>)).toList(),
    instance: json['instance'] as String?,
    status: ErrorModel$Response._read_status(json['status']),
    title: json['title'] as String?,
    type: ErrorModel$Response._presentValue(json, 'type') == null
        ? "about:blank"
        : ErrorModel$Response._read_type(ErrorModel$Response._presentValue(json, 'type') as Object),
  );
}

Map<String, dynamic> _$ErrorModel$ResponseToJson(ErrorModel$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'detail': ?instance.detail,
  'errors': ?instance.errors?.map((e) => e.toJson()).toList(),
  'instance': ?instance.instance,
  'status': ?ErrorModel$Response._write_status(instance.status),
  'title': ?instance.title,
  'type': ?ErrorModel$Response._write_type(instance.type),
};

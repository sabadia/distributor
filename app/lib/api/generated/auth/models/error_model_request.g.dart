// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'error_model_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ErrorModel$Request _$ErrorModel$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['detail', 'errors', 'instance', 'status', 'title', 'type'],
    disallowNullValues: const ['detail', 'instance', 'status', 'title', 'type'],
  );
  return ErrorModel$Request(
    detail: json['detail'] as String?,
    errors: (json['errors'] as List<dynamic>?)?.map((e) => ErrorDetail.fromJson(e as Map<String, dynamic>)).toList(),
    instance: json['instance'] as String?,
    status: ErrorModel$Request._read_status(json['status']),
    title: json['title'] as String?,
    type: ErrorModel$Request._presentValue(json, 'type') == null
        ? "about:blank"
        : ErrorModel$Request._read_type(ErrorModel$Request._presentValue(json, 'type') as Object),
  );
}

Map<String, dynamic> _$ErrorModel$RequestToJson(ErrorModel$Request instance) => <String, dynamic>{
  'detail': ?instance.detail,
  'errors': ?instance.errors?.map((e) => e.toJson()).toList(),
  'instance': ?instance.instance,
  'status': ?ErrorModel$Request._write_status(instance.status),
  'title': ?instance.title,
  'type': ?ErrorModel$Request._write_type(instance.type),
};

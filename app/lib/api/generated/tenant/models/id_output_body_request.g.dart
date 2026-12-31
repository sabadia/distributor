// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'id_output_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

IdOutputBody$Request _$IdOutputBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(json, allowedKeys: const ['id'], requiredKeys: const ['id'], disallowNullValues: const ['id']);
  return IdOutputBody$Request(id: json['id'] as String);
}

Map<String, dynamic> _$IdOutputBody$RequestToJson(IdOutputBody$Request instance) => <String, dynamic>{
  'id': instance.id,
};

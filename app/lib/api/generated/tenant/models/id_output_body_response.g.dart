// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'id_output_body_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

IdOutputBody$Response _$IdOutputBody$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'id'],
    requiredKeys: const ['id'],
    disallowNullValues: const [r'$schema', 'id'],
  );
  return IdOutputBody$Response(schema: json[r'$schema'] as String?, id: json['id'] as String);
}

Map<String, dynamic> _$IdOutputBody$ResponseToJson(IdOutputBody$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'id': instance.id,
};

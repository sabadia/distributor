// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'set_setting_input_body_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

SetSettingInputBody$Response _$SetSettingInputBody$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'effective_from', 'value'],
    requiredKeys: const ['value'],
    disallowNullValues: const [r'$schema', 'effective_from', 'value'],
  );
  return SetSettingInputBody$Response(
    schema: json[r'$schema'] as String?,
    effectiveFrom: json['effective_from'] as String?,
    value: json['value'] as String,
  );
}

Map<String, dynamic> _$SetSettingInputBody$ResponseToJson(SetSettingInputBody$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'effective_from': ?instance.effectiveFrom,
  'value': instance.value,
};

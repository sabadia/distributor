// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'set_setting_input_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

SetSettingInputBody$Request _$SetSettingInputBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['effective_from', 'value'],
    requiredKeys: const ['value'],
    disallowNullValues: const ['effective_from', 'value'],
  );
  return SetSettingInputBody$Request(effectiveFrom: json['effective_from'] as String?, value: json['value'] as String);
}

Map<String, dynamic> _$SetSettingInputBody$RequestToJson(SetSettingInputBody$Request instance) => <String, dynamic>{
  'effective_from': ?instance.effectiveFrom,
  'value': instance.value,
};

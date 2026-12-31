// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'change_body.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ChangeBody _$ChangeBodyFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['effective_from', 'value'],
    requiredKeys: const ['effective_from', 'value'],
    disallowNullValues: const ['effective_from', 'value'],
  );
  return ChangeBody(effectiveFrom: json['effective_from'] as String, value: json['value'] as String);
}

Map<String, dynamic> _$ChangeBodyToJson(ChangeBody instance) => <String, dynamic>{
  'effective_from': instance.effectiveFrom,
  'value': instance.value,
};

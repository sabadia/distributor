// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'setting_body.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

SettingBody _$SettingBodyFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['changed', 'default', 'key', 'kind', 'levels', 'options', 'value'],
    requiredKeys: const ['changed', 'default', 'key', 'kind', 'levels', 'options', 'value'],
    disallowNullValues: const ['changed', 'default', 'key', 'kind', 'levels', 'options', 'value'],
  );
  return SettingBody(
    changed: json['changed'] as bool,
    default2: json['default'] as String,
    key: json['key'] as String,
    kind: SettingBody._read_kind(json['kind']),
    levels: (json['levels'] as List<dynamic>).map((e) => e as String).toList(),
    options: (json['options'] as List<dynamic>).map((e) => e as String).toList(),
    value: json['value'] as String,
  );
}

Map<String, dynamic> _$SettingBodyToJson(SettingBody instance) => <String, dynamic>{
  'changed': instance.changed,
  'default': instance.default2,
  'key': instance.key,
  'kind': ?SettingBody._write_kind(instance.kind),
  'levels': instance.levels,
  'options': instance.options,
  'value': instance.value,
};

// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'settings_output_body_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

SettingsOutputBody$Response _$SettingsOutputBody$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'settings'],
    requiredKeys: const ['settings'],
    disallowNullValues: const [r'$schema', 'settings'],
  );
  return SettingsOutputBody$Response(
    schema: json[r'$schema'] as String?,
    settings: (json['settings'] as List<dynamic>).map((e) => SettingBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$SettingsOutputBody$ResponseToJson(SettingsOutputBody$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'settings': instance.settings.map((e) => e.toJson()).toList(),
};

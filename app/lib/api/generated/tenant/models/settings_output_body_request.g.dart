// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'settings_output_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

SettingsOutputBody$Request _$SettingsOutputBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['settings'],
    requiredKeys: const ['settings'],
    disallowNullValues: const ['settings'],
  );
  return SettingsOutputBody$Request(
    settings: (json['settings'] as List<dynamic>).map((e) => SettingBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$SettingsOutputBody$RequestToJson(SettingsOutputBody$Request instance) => <String, dynamic>{
  'settings': instance.settings.map((e) => e.toJson()).toList(),
};

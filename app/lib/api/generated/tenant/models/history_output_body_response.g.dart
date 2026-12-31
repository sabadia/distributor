// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'history_output_body_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

HistoryOutputBody$Response _$HistoryOutputBody$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'changes'],
    requiredKeys: const ['changes'],
    disallowNullValues: const [r'$schema', 'changes'],
  );
  return HistoryOutputBody$Response(
    schema: json[r'$schema'] as String?,
    changes: (json['changes'] as List<dynamic>).map((e) => ChangeBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$HistoryOutputBody$ResponseToJson(HistoryOutputBody$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'changes': instance.changes.map((e) => e.toJson()).toList(),
};

// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'history_output_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

HistoryOutputBody$Request _$HistoryOutputBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['changes'],
    requiredKeys: const ['changes'],
    disallowNullValues: const ['changes'],
  );
  return HistoryOutputBody$Request(
    changes: (json['changes'] as List<dynamic>).map((e) => ChangeBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$HistoryOutputBody$RequestToJson(HistoryOutputBody$Request instance) => <String, dynamic>{
  'changes': instance.changes.map((e) => e.toJson()).toList(),
};

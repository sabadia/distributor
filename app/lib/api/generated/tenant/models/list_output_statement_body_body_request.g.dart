// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'list_output_statement_body_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ListOutputStatementBodyBody$Request _$ListOutputStatementBodyBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(json, allowedKeys: const ['items'], requiredKeys: const ['items'], disallowNullValues: const ['items']);
  return ListOutputStatementBodyBody$Request(
    items: (json['items'] as List<dynamic>).map((e) => StatementBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$ListOutputStatementBodyBody$RequestToJson(ListOutputStatementBodyBody$Request instance) =>
    <String, dynamic>{'items': instance.items.map((e) => e.toJson()).toList()};

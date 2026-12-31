// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'list_output_statement_body_body_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ListOutputStatementBodyBody$Response _$ListOutputStatementBodyBody$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'items'],
    requiredKeys: const ['items'],
    disallowNullValues: const [r'$schema', 'items'],
  );
  return ListOutputStatementBodyBody$Response(
    schema: json[r'$schema'] as String?,
    items: (json['items'] as List<dynamic>).map((e) => StatementBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$ListOutputStatementBodyBody$ResponseToJson(ListOutputStatementBodyBody$Response instance) =>
    <String, dynamic>{r'$schema': ?instance.schema, 'items': instance.items.map((e) => e.toJson()).toList()};

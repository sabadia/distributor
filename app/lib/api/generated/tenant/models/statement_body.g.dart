// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'statement_body.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

StatementBody _$StatementBodyFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['balance', 'change', 'date', 'document_id', 'kind', 'reference'],
    requiredKeys: const ['balance', 'change', 'date', 'document_id', 'kind', 'reference'],
    disallowNullValues: const ['balance', 'change', 'date', 'document_id', 'kind', 'reference'],
  );
  return StatementBody(
    balance: json['balance'] as String,
    change: json['change'] as String,
    date: json['date'] as String,
    documentId: json['document_id'] as String,
    kind: json['kind'] as String,
    reference: json['reference'] as String,
  );
}

Map<String, dynamic> _$StatementBodyToJson(StatementBody instance) => <String, dynamic>{
  'balance': instance.balance,
  'change': instance.change,
  'date': instance.date,
  'document_id': instance.documentId,
  'kind': instance.kind,
  'reference': instance.reference,
};

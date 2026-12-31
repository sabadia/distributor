// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'document_body.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

DocumentBody _$DocumentBodyFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['company_id', 'date', 'id', 'kind', 'memo', 'reference', 'reversed'],
    requiredKeys: const ['date', 'id', 'kind', 'memo', 'reference', 'reversed'],
    disallowNullValues: const ['company_id', 'date', 'id', 'kind', 'memo', 'reference', 'reversed'],
  );
  return DocumentBody(
    companyId: json['company_id'] as String?,
    date: json['date'] as String,
    id: json['id'] as String,
    kind: json['kind'] as String,
    memo: json['memo'] as String,
    reference: json['reference'] as String,
    reversed: json['reversed'] as bool,
  );
}

Map<String, dynamic> _$DocumentBodyToJson(DocumentBody instance) => <String, dynamic>{
  'company_id': ?instance.companyId,
  'date': instance.date,
  'id': instance.id,
  'kind': instance.kind,
  'memo': instance.memo,
  'reference': instance.reference,
  'reversed': instance.reversed,
};

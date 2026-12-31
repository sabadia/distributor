// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'return_fields_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ReturnFields$Request _$ReturnFields$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['company_id', 'credit', 'date', 'godown_id', 'lines', 'reference'],
    requiredKeys: const ['company_id', 'credit', 'godown_id', 'lines'],
    disallowNullValues: const ['company_id', 'credit', 'date', 'godown_id', 'lines', 'reference'],
  );
  return ReturnFields$Request(
    companyId: json['company_id'] as String,
    credit: json['credit'] as String,
    date: json['date'] as String?,
    godownId: json['godown_id'] as String,
    lines: (json['lines'] as List<dynamic>).map((e) => ReturnLineFields.fromJson(e as Map<String, dynamic>)).toList(),
    reference: json['reference'] as String?,
  );
}

Map<String, dynamic> _$ReturnFields$RequestToJson(ReturnFields$Request instance) => <String, dynamic>{
  'company_id': instance.companyId,
  'credit': instance.credit,
  'date': ?instance.date,
  'godown_id': instance.godownId,
  'lines': instance.lines.map((e) => e.toJson()).toList(),
  'reference': ?instance.reference,
};

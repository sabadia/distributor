// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'return_fields_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ReturnFields$Response _$ReturnFields$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'company_id', 'credit', 'date', 'godown_id', 'lines', 'reference'],
    requiredKeys: const ['company_id', 'credit', 'godown_id', 'lines'],
    disallowNullValues: const [r'$schema', 'company_id', 'credit', 'date', 'godown_id', 'lines', 'reference'],
  );
  return ReturnFields$Response(
    schema: json[r'$schema'] as String?,
    companyId: json['company_id'] as String,
    credit: json['credit'] as String,
    date: json['date'] as String?,
    godownId: json['godown_id'] as String,
    lines: (json['lines'] as List<dynamic>).map((e) => ReturnLineFields.fromJson(e as Map<String, dynamic>)).toList(),
    reference: json['reference'] as String?,
  );
}

Map<String, dynamic> _$ReturnFields$ResponseToJson(ReturnFields$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'company_id': instance.companyId,
  'credit': instance.credit,
  'date': ?instance.date,
  'godown_id': instance.godownId,
  'lines': instance.lines.map((e) => e.toJson()).toList(),
  'reference': ?instance.reference,
};

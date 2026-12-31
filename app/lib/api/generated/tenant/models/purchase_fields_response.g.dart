// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'purchase_fields_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

PurchaseFields$Response _$PurchaseFields$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'company_id', 'date', 'godown_id', 'invoice_total', 'lines', 'reference'],
    requiredKeys: const ['company_id', 'godown_id', 'invoice_total', 'lines', 'reference'],
    disallowNullValues: const [r'$schema', 'company_id', 'date', 'godown_id', 'invoice_total', 'lines', 'reference'],
  );
  return PurchaseFields$Response(
    schema: json[r'$schema'] as String?,
    companyId: json['company_id'] as String,
    date: json['date'] as String?,
    godownId: json['godown_id'] as String,
    invoiceTotal: json['invoice_total'] as String,
    lines: (json['lines'] as List<dynamic>).map((e) => PurchaseLineFields.fromJson(e as Map<String, dynamic>)).toList(),
    reference: json['reference'] as String,
  );
}

Map<String, dynamic> _$PurchaseFields$ResponseToJson(PurchaseFields$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'company_id': instance.companyId,
  'date': ?instance.date,
  'godown_id': instance.godownId,
  'invoice_total': instance.invoiceTotal,
  'lines': instance.lines.map((e) => e.toJson()).toList(),
  'reference': instance.reference,
};

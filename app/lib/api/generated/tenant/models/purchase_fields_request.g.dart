// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'purchase_fields_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

PurchaseFields$Request _$PurchaseFields$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['company_id', 'date', 'godown_id', 'invoice_total', 'lines', 'reference'],
    requiredKeys: const ['company_id', 'godown_id', 'invoice_total', 'lines', 'reference'],
    disallowNullValues: const ['company_id', 'date', 'godown_id', 'invoice_total', 'lines', 'reference'],
  );
  return PurchaseFields$Request(
    companyId: json['company_id'] as String,
    date: json['date'] as String?,
    godownId: json['godown_id'] as String,
    invoiceTotal: json['invoice_total'] as String,
    lines: (json['lines'] as List<dynamic>).map((e) => PurchaseLineFields.fromJson(e as Map<String, dynamic>)).toList(),
    reference: json['reference'] as String,
  );
}

Map<String, dynamic> _$PurchaseFields$RequestToJson(PurchaseFields$Request instance) => <String, dynamic>{
  'company_id': instance.companyId,
  'date': ?instance.date,
  'godown_id': instance.godownId,
  'invoice_total': instance.invoiceTotal,
  'lines': instance.lines.map((e) => e.toJson()).toList(),
  'reference': instance.reference,
};

// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'payment_fields_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

PaymentFields$Response _$PaymentFields$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'amount', 'company_id', 'date', 'from', 'reference'],
    requiredKeys: const ['amount', 'company_id', 'from'],
    disallowNullValues: const [r'$schema', 'amount', 'company_id', 'date', 'from', 'reference'],
  );
  return PaymentFields$Response(
    schema: json[r'$schema'] as String?,
    amount: json['amount'] as String,
    companyId: json['company_id'] as String,
    date: json['date'] as String?,
    from: PaymentFields$Response._read_from(json['from']),
    reference: json['reference'] as String?,
  );
}

Map<String, dynamic> _$PaymentFields$ResponseToJson(PaymentFields$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'amount': instance.amount,
  'company_id': instance.companyId,
  'date': ?instance.date,
  'from': ?PaymentFields$Response._write_from(instance.from),
  'reference': ?instance.reference,
};

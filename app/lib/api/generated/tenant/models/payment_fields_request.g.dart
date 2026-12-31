// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'payment_fields_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

PaymentFields$Request _$PaymentFields$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['amount', 'company_id', 'date', 'from', 'reference'],
    requiredKeys: const ['amount', 'company_id', 'from'],
    disallowNullValues: const ['amount', 'company_id', 'date', 'from', 'reference'],
  );
  return PaymentFields$Request(
    amount: json['amount'] as String,
    companyId: json['company_id'] as String,
    date: json['date'] as String?,
    from: PaymentFields$Request._read_from(json['from']),
    reference: json['reference'] as String?,
  );
}

Map<String, dynamic> _$PaymentFields$RequestToJson(PaymentFields$Request instance) => <String, dynamic>{
  'amount': instance.amount,
  'company_id': instance.companyId,
  'date': ?instance.date,
  'from': ?PaymentFields$Request._write_from(instance.from),
  'reference': ?instance.reference,
};

// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'applied_body.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

AppliedBody _$AppliedBodyFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['amount', 'funded_by', 'name'],
    requiredKeys: const ['amount', 'funded_by', 'name'],
    disallowNullValues: const ['amount', 'funded_by', 'name'],
  );
  return AppliedBody(
    amount: json['amount'] as String,
    fundedBy: json['funded_by'] as String,
    name: json['name'] as String,
  );
}

Map<String, dynamic> _$AppliedBodyToJson(AppliedBody instance) => <String, dynamic>{
  'amount': instance.amount,
  'funded_by': instance.fundedBy,
  'name': instance.name,
};

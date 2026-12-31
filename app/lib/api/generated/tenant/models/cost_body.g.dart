// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'cost_body.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

CostBody _$CostBodyFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['cost', 'cost_vat', 'margin'],
    requiredKeys: const ['cost', 'cost_vat', 'margin'],
    disallowNullValues: const ['cost', 'cost_vat', 'margin'],
  );
  return CostBody(cost: json['cost'] as String, costVat: json['cost_vat'] as String, margin: json['margin'] as String);
}

Map<String, dynamic> _$CostBodyToJson(CostBody instance) => <String, dynamic>{
  'cost': instance.cost,
  'cost_vat': instance.costVat,
  'margin': instance.margin,
};

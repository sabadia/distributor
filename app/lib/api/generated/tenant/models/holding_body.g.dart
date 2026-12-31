// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'holding_body.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

HoldingBody _$HoldingBodyFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['bucket', 'godown_id', 'product_id', 'quantity', 'value'],
    requiredKeys: const ['bucket', 'godown_id', 'product_id', 'quantity'],
    disallowNullValues: const ['bucket', 'godown_id', 'product_id', 'quantity', 'value'],
  );
  return HoldingBody(
    bucket: json['bucket'] as String,
    godownId: json['godown_id'] as String,
    productId: json['product_id'] as String,
    quantity: HoldingBody._read_quantity(json['quantity']),
    value: json['value'] as String?,
  );
}

Map<String, dynamic> _$HoldingBodyToJson(HoldingBody instance) => <String, dynamic>{
  'bucket': instance.bucket,
  'godown_id': instance.godownId,
  'product_id': instance.productId,
  'quantity': ?HoldingBody._write_quantity(instance.quantity),
  'value': ?instance.value,
};

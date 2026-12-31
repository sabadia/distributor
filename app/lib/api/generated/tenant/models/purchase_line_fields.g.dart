// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'purchase_line_fields.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

PurchaseLineFields _$PurchaseLineFieldsFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['damaged', 'free', 'product_id', 'quantity', 'unit_cost'],
    requiredKeys: const ['product_id', 'quantity', 'unit_cost'],
    disallowNullValues: const ['damaged', 'free', 'product_id', 'quantity', 'unit_cost'],
  );
  return PurchaseLineFields(
    damaged: PurchaseLineFields._read_damaged(json['damaged']),
    free: PurchaseLineFields._read_free(json['free']),
    productId: json['product_id'] as String,
    quantity: PurchaseLineFields._read_quantity(json['quantity']),
    unitCost: json['unit_cost'] as String,
  );
}

Map<String, dynamic> _$PurchaseLineFieldsToJson(PurchaseLineFields instance) => <String, dynamic>{
  'damaged': ?PurchaseLineFields._write_damaged(instance.damaged),
  'free': ?PurchaseLineFields._write_free(instance.free),
  'product_id': instance.productId,
  'quantity': ?PurchaseLineFields._write_quantity(instance.quantity),
  'unit_cost': instance.unitCost,
};

// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'return_line_fields.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ReturnLineFields _$ReturnLineFieldsFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['bucket', 'product_id', 'quantity'],
    requiredKeys: const ['bucket', 'product_id', 'quantity'],
    disallowNullValues: const ['bucket', 'product_id', 'quantity'],
  );
  return ReturnLineFields(
    bucket: ReturnLineFields._read_bucket(json['bucket']),
    productId: json['product_id'] as String,
    quantity: ReturnLineFields._read_quantity(json['quantity']),
  );
}

Map<String, dynamic> _$ReturnLineFieldsToJson(ReturnLineFields instance) => <String, dynamic>{
  'bucket': ?ReturnLineFields._write_bucket(instance.bucket),
  'product_id': instance.productId,
  'quantity': ?ReturnLineFields._write_quantity(instance.quantity),
};

// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'scheme_body.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

SchemeBody _$SchemeBodyFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [
      'cash_off',
      'from',
      'funded_by',
      'id',
      'min_quantity',
      'name',
      'product_id',
      'to',
      'unit_price',
    ],
    requiredKeys: const ['funded_by', 'id', 'min_quantity', 'name', 'product_id', 'to'],
    disallowNullValues: const [
      'cash_off',
      'from',
      'funded_by',
      'id',
      'min_quantity',
      'name',
      'product_id',
      'to',
      'unit_price',
    ],
  );
  return SchemeBody(
    cashOff: json['cash_off'] as String?,
    from: json['from'] as String?,
    fundedBy: SchemeBody._read_fundedBy(json['funded_by']),
    id: json['id'] as String,
    minQuantity: SchemeBody._read_minQuantity(json['min_quantity']),
    name: json['name'] as String,
    productId: json['product_id'] as String,
    to: json['to'] as String,
    unitPrice: json['unit_price'] as String?,
  );
}

Map<String, dynamic> _$SchemeBodyToJson(SchemeBody instance) => <String, dynamic>{
  'cash_off': ?instance.cashOff,
  'from': ?instance.from,
  'funded_by': ?SchemeBody._write_fundedBy(instance.fundedBy),
  'id': instance.id,
  'min_quantity': ?SchemeBody._write_minQuantity(instance.minQuantity),
  'name': instance.name,
  'product_id': instance.productId,
  'to': instance.to,
  'unit_price': ?instance.unitPrice,
};

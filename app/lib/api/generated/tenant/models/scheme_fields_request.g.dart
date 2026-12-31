// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'scheme_fields_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

SchemeFields$Request _$SchemeFields$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['cash_off', 'from', 'funded_by', 'min_quantity', 'name', 'product_id', 'to', 'unit_price'],
    requiredKeys: const ['funded_by', 'min_quantity', 'name', 'product_id', 'to'],
    disallowNullValues: const [
      'cash_off',
      'from',
      'funded_by',
      'min_quantity',
      'name',
      'product_id',
      'to',
      'unit_price',
    ],
  );
  return SchemeFields$Request(
    cashOff: json['cash_off'] as String?,
    from: json['from'] as String?,
    fundedBy: SchemeFields$Request._read_fundedBy(json['funded_by']),
    minQuantity: SchemeFields$Request._read_minQuantity(json['min_quantity']),
    name: json['name'] as String,
    productId: json['product_id'] as String,
    to: json['to'] as String,
    unitPrice: json['unit_price'] as String?,
  );
}

Map<String, dynamic> _$SchemeFields$RequestToJson(SchemeFields$Request instance) => <String, dynamic>{
  'cash_off': ?instance.cashOff,
  'from': ?instance.from,
  'funded_by': ?SchemeFields$Request._write_fundedBy(instance.fundedBy),
  'min_quantity': ?SchemeFields$Request._write_minQuantity(instance.minQuantity),
  'name': instance.name,
  'product_id': instance.productId,
  'to': instance.to,
  'unit_price': ?instance.unitPrice,
};

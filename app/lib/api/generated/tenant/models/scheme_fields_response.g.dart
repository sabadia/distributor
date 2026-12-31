// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'scheme_fields_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

SchemeFields$Response _$SchemeFields$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [
      r'$schema',
      'cash_off',
      'from',
      'funded_by',
      'min_quantity',
      'name',
      'product_id',
      'to',
      'unit_price',
    ],
    requiredKeys: const ['funded_by', 'min_quantity', 'name', 'product_id', 'to'],
    disallowNullValues: const [
      r'$schema',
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
  return SchemeFields$Response(
    schema: json[r'$schema'] as String?,
    cashOff: json['cash_off'] as String?,
    from: json['from'] as String?,
    fundedBy: SchemeFields$Response._read_fundedBy(json['funded_by']),
    minQuantity: SchemeFields$Response._read_minQuantity(json['min_quantity']),
    name: json['name'] as String,
    productId: json['product_id'] as String,
    to: json['to'] as String,
    unitPrice: json['unit_price'] as String?,
  );
}

Map<String, dynamic> _$SchemeFields$ResponseToJson(SchemeFields$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'cash_off': ?instance.cashOff,
  'from': ?instance.from,
  'funded_by': ?SchemeFields$Response._write_fundedBy(instance.fundedBy),
  'min_quantity': ?SchemeFields$Response._write_minQuantity(instance.minQuantity),
  'name': instance.name,
  'product_id': instance.productId,
  'to': instance.to,
  'unit_price': ?instance.unitPrice,
};

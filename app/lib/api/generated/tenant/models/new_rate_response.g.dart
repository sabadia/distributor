// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'new_rate_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

NewRate$Response _$NewRate$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'amount', 'buy_qty', 'cash_off', 'effective_from', 'free_qty', 'per', 'shop_price'],
    requiredKeys: const ['amount', 'per'],
    disallowNullValues: const [
      r'$schema',
      'amount',
      'buy_qty',
      'cash_off',
      'effective_from',
      'free_qty',
      'per',
      'shop_price',
    ],
  );
  return NewRate$Response(
    schema: json[r'$schema'] as String?,
    amount: json['amount'] as String,
    buyQty: NewRate$Response._read_buyQty(json['buy_qty']),
    cashOff: json['cash_off'] as String?,
    effectiveFrom: json['effective_from'] as String?,
    freeQty: NewRate$Response._read_freeQty(json['free_qty']),
    per: NewRate$Response._read_per(json['per']),
    shopPrice: json['shop_price'] as String?,
  );
}

Map<String, dynamic> _$NewRate$ResponseToJson(NewRate$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'amount': instance.amount,
  'buy_qty': ?NewRate$Response._write_buyQty(instance.buyQty),
  'cash_off': ?instance.cashOff,
  'effective_from': ?instance.effectiveFrom,
  'free_qty': ?NewRate$Response._write_freeQty(instance.freeQty),
  'per': ?NewRate$Response._write_per(instance.per),
  'shop_price': ?instance.shopPrice,
};

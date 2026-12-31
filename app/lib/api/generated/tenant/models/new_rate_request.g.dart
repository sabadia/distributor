// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'new_rate_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

NewRate$Request _$NewRate$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['amount', 'buy_qty', 'cash_off', 'effective_from', 'free_qty', 'per', 'shop_price'],
    requiredKeys: const ['amount', 'per'],
    disallowNullValues: const ['amount', 'buy_qty', 'cash_off', 'effective_from', 'free_qty', 'per', 'shop_price'],
  );
  return NewRate$Request(
    amount: json['amount'] as String,
    buyQty: NewRate$Request._read_buyQty(json['buy_qty']),
    cashOff: json['cash_off'] as String?,
    effectiveFrom: json['effective_from'] as String?,
    freeQty: NewRate$Request._read_freeQty(json['free_qty']),
    per: NewRate$Request._read_per(json['per']),
    shopPrice: json['shop_price'] as String?,
  );
}

Map<String, dynamic> _$NewRate$RequestToJson(NewRate$Request instance) => <String, dynamic>{
  'amount': instance.amount,
  'buy_qty': ?NewRate$Request._write_buyQty(instance.buyQty),
  'cash_off': ?instance.cashOff,
  'effective_from': ?instance.effectiveFrom,
  'free_qty': ?NewRate$Request._write_freeQty(instance.freeQty),
  'per': ?NewRate$Request._write_per(instance.per),
  'shop_price': ?instance.shopPrice,
};

// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'dated_rate.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

DatedRate _$DatedRateFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['amount', 'buy_qty', 'cash_off', 'effective_from', 'free_qty', 'per', 'shop_price'],
    requiredKeys: const ['amount', 'effective_from', 'per'],
    disallowNullValues: const ['amount', 'buy_qty', 'cash_off', 'effective_from', 'free_qty', 'per', 'shop_price'],
  );
  return DatedRate(
    amount: json['amount'] as String,
    buyQty: DatedRate._read_buyQty(json['buy_qty']),
    cashOff: json['cash_off'] as String?,
    effectiveFrom: json['effective_from'] as String,
    freeQty: DatedRate._read_freeQty(json['free_qty']),
    per: DatedRate._read_per(json['per']),
    shopPrice: json['shop_price'] as String?,
  );
}

Map<String, dynamic> _$DatedRateToJson(DatedRate instance) => <String, dynamic>{
  'amount': instance.amount,
  'buy_qty': ?DatedRate._write_buyQty(instance.buyQty),
  'cash_off': ?instance.cashOff,
  'effective_from': instance.effectiveFrom,
  'free_qty': ?DatedRate._write_freeQty(instance.freeQty),
  'per': ?DatedRate._write_per(instance.per),
  'shop_price': ?instance.shopPrice,
};

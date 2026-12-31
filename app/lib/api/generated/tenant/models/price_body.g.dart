// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'price_body.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

PriceBody _$PriceBodyFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [
      'buy_qty',
      'costs',
      'effective_from',
      'free_qty',
      'name',
      'pack_name',
      'pack_size',
      'product_id',
      'shop_price',
    ],
    requiredKeys: const [
      'buy_qty',
      'effective_from',
      'free_qty',
      'name',
      'pack_name',
      'pack_size',
      'product_id',
      'shop_price',
    ],
    disallowNullValues: const [
      'buy_qty',
      'costs',
      'effective_from',
      'free_qty',
      'name',
      'pack_name',
      'pack_size',
      'product_id',
      'shop_price',
    ],
  );
  return PriceBody(
    buyQty: PriceBody._read_buyQty(json['buy_qty']),
    costs: json['costs'] == null ? null : CostBody.fromJson(json['costs'] as Map<String, dynamic>),
    effectiveFrom: json['effective_from'] as String,
    freeQty: PriceBody._read_freeQty(json['free_qty']),
    name: json['name'] as String,
    packName: json['pack_name'] as String,
    packSize: PriceBody._read_packSize(json['pack_size']),
    productId: json['product_id'] as String,
    shopPrice: json['shop_price'] as String,
  );
}

Map<String, dynamic> _$PriceBodyToJson(PriceBody instance) => <String, dynamic>{
  'buy_qty': ?PriceBody._write_buyQty(instance.buyQty),
  'costs': ?instance.costs?.toJson(),
  'effective_from': instance.effectiveFrom,
  'free_qty': ?PriceBody._write_freeQty(instance.freeQty),
  'name': instance.name,
  'pack_name': instance.packName,
  'pack_size': ?PriceBody._write_packSize(instance.packSize),
  'product_id': instance.productId,
  'shop_price': instance.shopPrice,
};

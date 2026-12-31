// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'prices_output_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

PricesOutputBody$Request _$PricesOutputBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(json, allowedKeys: const ['prices'], requiredKeys: const ['prices'], disallowNullValues: const ['prices']);
  return PricesOutputBody$Request(
    prices: (json['prices'] as List<dynamic>).map((e) => PriceBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$PricesOutputBody$RequestToJson(PricesOutputBody$Request instance) => <String, dynamic>{
  'prices': instance.prices.map((e) => e.toJson()).toList(),
};

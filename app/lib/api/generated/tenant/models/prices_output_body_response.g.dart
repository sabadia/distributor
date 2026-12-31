// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'prices_output_body_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

PricesOutputBody$Response _$PricesOutputBody$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'prices'],
    requiredKeys: const ['prices'],
    disallowNullValues: const [r'$schema', 'prices'],
  );
  return PricesOutputBody$Response(
    schema: json[r'$schema'] as String?,
    prices: (json['prices'] as List<dynamic>).map((e) => PriceBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$PricesOutputBody$ResponseToJson(PricesOutputBody$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'prices': instance.prices.map((e) => e.toJson()).toList(),
};

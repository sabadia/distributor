// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'quote_output_body_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

QuoteOutputBody$Response _$QuoteOutputBody$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'gross', 'net', 'offers', 'quantity'],
    requiredKeys: const ['gross', 'net', 'offers', 'quantity'],
    disallowNullValues: const [r'$schema', 'gross', 'net', 'offers', 'quantity'],
  );
  return QuoteOutputBody$Response(
    schema: json[r'$schema'] as String?,
    gross: json['gross'] as String,
    net: json['net'] as String,
    offers: (json['offers'] as List<dynamic>).map((e) => AppliedBody.fromJson(e as Map<String, dynamic>)).toList(),
    quantity: QuoteOutputBody$Response._read_quantity(json['quantity']),
  );
}

Map<String, dynamic> _$QuoteOutputBody$ResponseToJson(QuoteOutputBody$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'gross': instance.gross,
  'net': instance.net,
  'offers': instance.offers.map((e) => e.toJson()).toList(),
  'quantity': ?QuoteOutputBody$Response._write_quantity(instance.quantity),
};

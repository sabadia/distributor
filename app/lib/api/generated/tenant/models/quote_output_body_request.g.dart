// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'quote_output_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

QuoteOutputBody$Request _$QuoteOutputBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['gross', 'net', 'offers', 'quantity'],
    requiredKeys: const ['gross', 'net', 'offers', 'quantity'],
    disallowNullValues: const ['gross', 'net', 'offers', 'quantity'],
  );
  return QuoteOutputBody$Request(
    gross: json['gross'] as String,
    net: json['net'] as String,
    offers: (json['offers'] as List<dynamic>).map((e) => AppliedBody.fromJson(e as Map<String, dynamic>)).toList(),
    quantity: QuoteOutputBody$Request._read_quantity(json['quantity']),
  );
}

Map<String, dynamic> _$QuoteOutputBody$RequestToJson(QuoteOutputBody$Request instance) => <String, dynamic>{
  'gross': instance.gross,
  'net': instance.net,
  'offers': instance.offers.map((e) => e.toJson()).toList(),
  'quantity': ?QuoteOutputBody$Request._write_quantity(instance.quantity),
};

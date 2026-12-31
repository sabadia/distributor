// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'rate_history_output_body_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

RateHistoryOutputBody$Response _$RateHistoryOutputBody$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'rates'],
    requiredKeys: const ['rates'],
    disallowNullValues: const [r'$schema', 'rates'],
  );
  return RateHistoryOutputBody$Response(
    schema: json[r'$schema'] as String?,
    rates: (json['rates'] as List<dynamic>).map((e) => DatedRate.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$RateHistoryOutputBody$ResponseToJson(RateHistoryOutputBody$Response instance) =>
    <String, dynamic>{r'$schema': ?instance.schema, 'rates': instance.rates.map((e) => e.toJson()).toList()};

// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'rate_history_output_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

RateHistoryOutputBody$Request _$RateHistoryOutputBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(json, allowedKeys: const ['rates'], requiredKeys: const ['rates'], disallowNullValues: const ['rates']);
  return RateHistoryOutputBody$Request(
    rates: (json['rates'] as List<dynamic>).map((e) => DatedRate.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$RateHistoryOutputBody$RequestToJson(RateHistoryOutputBody$Request instance) => <String, dynamic>{
  'rates': instance.rates.map((e) => e.toJson()).toList(),
};

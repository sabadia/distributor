// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'adjust_fields_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

AdjustFields$Request _$AdjustFields$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['bucket', 'change', 'date', 'godown_id', 'product_id', 'reason'],
    requiredKeys: const ['bucket', 'change', 'godown_id', 'product_id', 'reason'],
    disallowNullValues: const ['bucket', 'change', 'date', 'godown_id', 'product_id', 'reason'],
  );
  return AdjustFields$Request(
    bucket: AdjustFields$Request._read_bucket(json['bucket']),
    change: AdjustFields$Request._read_change(json['change']),
    date: json['date'] as String?,
    godownId: json['godown_id'] as String,
    productId: json['product_id'] as String,
    reason: json['reason'] as String,
  );
}

Map<String, dynamic> _$AdjustFields$RequestToJson(AdjustFields$Request instance) => <String, dynamic>{
  'bucket': ?AdjustFields$Request._write_bucket(instance.bucket),
  'change': ?AdjustFields$Request._write_change(instance.change),
  'date': ?instance.date,
  'godown_id': instance.godownId,
  'product_id': instance.productId,
  'reason': instance.reason,
};

// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'adjust_fields_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

AdjustFields$Response _$AdjustFields$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'bucket', 'change', 'date', 'godown_id', 'product_id', 'reason'],
    requiredKeys: const ['bucket', 'change', 'godown_id', 'product_id', 'reason'],
    disallowNullValues: const [r'$schema', 'bucket', 'change', 'date', 'godown_id', 'product_id', 'reason'],
  );
  return AdjustFields$Response(
    schema: json[r'$schema'] as String?,
    bucket: AdjustFields$Response._read_bucket(json['bucket']),
    change: AdjustFields$Response._read_change(json['change']),
    date: json['date'] as String?,
    godownId: json['godown_id'] as String,
    productId: json['product_id'] as String,
    reason: json['reason'] as String,
  );
}

Map<String, dynamic> _$AdjustFields$ResponseToJson(AdjustFields$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'bucket': ?AdjustFields$Response._write_bucket(instance.bucket),
  'change': ?AdjustFields$Response._write_change(instance.change),
  'date': ?instance.date,
  'godown_id': instance.godownId,
  'product_id': instance.productId,
  'reason': instance.reason,
};

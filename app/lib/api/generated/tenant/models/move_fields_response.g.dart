// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'move_fields_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

MoveFields$Response _$MoveFields$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [
      r'$schema',
      'date',
      'from_bucket',
      'from_godown_id',
      'product_id',
      'quantity',
      'reason',
      'to_bucket',
      'to_godown_id',
    ],
    requiredKeys: const ['from_bucket', 'from_godown_id', 'product_id', 'quantity', 'to_bucket', 'to_godown_id'],
    disallowNullValues: const [
      r'$schema',
      'date',
      'from_bucket',
      'from_godown_id',
      'product_id',
      'quantity',
      'reason',
      'to_bucket',
      'to_godown_id',
    ],
  );
  return MoveFields$Response(
    schema: json[r'$schema'] as String?,
    date: json['date'] as String?,
    fromBucket: MoveFields$Response._read_fromBucket(json['from_bucket']),
    fromGodownId: json['from_godown_id'] as String,
    productId: json['product_id'] as String,
    quantity: MoveFields$Response._read_quantity(json['quantity']),
    reason: json['reason'] as String?,
    toBucket: MoveFields$Response._read_toBucket(json['to_bucket']),
    toGodownId: json['to_godown_id'] as String,
  );
}

Map<String, dynamic> _$MoveFields$ResponseToJson(MoveFields$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'date': ?instance.date,
  'from_bucket': ?MoveFields$Response._write_fromBucket(instance.fromBucket),
  'from_godown_id': instance.fromGodownId,
  'product_id': instance.productId,
  'quantity': ?MoveFields$Response._write_quantity(instance.quantity),
  'reason': ?instance.reason,
  'to_bucket': ?MoveFields$Response._write_toBucket(instance.toBucket),
  'to_godown_id': instance.toGodownId,
};

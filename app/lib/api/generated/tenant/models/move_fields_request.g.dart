// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'move_fields_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

MoveFields$Request _$MoveFields$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [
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
  return MoveFields$Request(
    date: json['date'] as String?,
    fromBucket: MoveFields$Request._read_fromBucket(json['from_bucket']),
    fromGodownId: json['from_godown_id'] as String,
    productId: json['product_id'] as String,
    quantity: MoveFields$Request._read_quantity(json['quantity']),
    reason: json['reason'] as String?,
    toBucket: MoveFields$Request._read_toBucket(json['to_bucket']),
    toGodownId: json['to_godown_id'] as String,
  );
}

Map<String, dynamic> _$MoveFields$RequestToJson(MoveFields$Request instance) => <String, dynamic>{
  'date': ?instance.date,
  'from_bucket': ?MoveFields$Request._write_fromBucket(instance.fromBucket),
  'from_godown_id': instance.fromGodownId,
  'product_id': instance.productId,
  'quantity': ?MoveFields$Request._write_quantity(instance.quantity),
  'reason': ?instance.reason,
  'to_bucket': ?MoveFields$Request._write_toBucket(instance.toBucket),
  'to_godown_id': instance.toGodownId,
};

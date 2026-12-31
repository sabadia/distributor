// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'product_body.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ProductBody _$ProductBodyFromJson(Map<String, dynamic> json) {
  $checkKeys(json, allowedKeys: const ['id'], requiredKeys: const ['id'], disallowNullValues: const ['id']);
  return ProductBody(id: json['id'] as String);
}

Map<String, dynamic> _$ProductBodyToJson(ProductBody instance) => <String, dynamic>{'id': instance.id};

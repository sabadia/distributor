// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'product_fields_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ProductFields$Request _$ProductFields$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [
      'active',
      'brand_id',
      'code',
      'company_id',
      'group_id',
      'name',
      'name_bn',
      'pack_name',
      'pack_size',
      'weight_grams',
    ],
    requiredKeys: const ['active', 'company_id', 'name', 'pack_name', 'pack_size'],
    disallowNullValues: const [
      'active',
      'brand_id',
      'code',
      'company_id',
      'group_id',
      'name',
      'name_bn',
      'pack_name',
      'pack_size',
      'weight_grams',
    ],
  );
  return ProductFields$Request(
    active: json['active'] as bool,
    brandId: json['brand_id'] as String?,
    code: json['code'] as String?,
    companyId: json['company_id'] as String,
    groupId: json['group_id'] as String?,
    name: json['name'] as String,
    nameBn: json['name_bn'] as String?,
    packName: json['pack_name'] as String,
    packSize: ProductFields$Request._read_packSize(json['pack_size']),
    weightGrams: json['weight_grams'] as String?,
  );
}

Map<String, dynamic> _$ProductFields$RequestToJson(ProductFields$Request instance) => <String, dynamic>{
  'active': instance.active,
  'brand_id': ?instance.brandId,
  'code': ?instance.code,
  'company_id': instance.companyId,
  'group_id': ?instance.groupId,
  'name': instance.name,
  'name_bn': ?instance.nameBn,
  'pack_name': instance.packName,
  'pack_size': ?ProductFields$Request._write_packSize(instance.packSize),
  'weight_grams': ?instance.weightGrams,
};

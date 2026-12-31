// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'shop_body.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ShopBody _$ShopBodyFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['active', 'address', 'id', 'name', 'name_bn', 'owner_name', 'phone', 'route_id'],
    requiredKeys: const ['active', 'id', 'name', 'route_id'],
    disallowNullValues: const ['active', 'address', 'id', 'name', 'name_bn', 'owner_name', 'phone', 'route_id'],
  );
  return ShopBody(
    active: json['active'] as bool,
    address: json['address'] as String?,
    id: json['id'] as String,
    name: json['name'] as String,
    nameBn: json['name_bn'] as String?,
    ownerName: json['owner_name'] as String?,
    phone: json['phone'] as String?,
    routeId: json['route_id'] as String,
  );
}

Map<String, dynamic> _$ShopBodyToJson(ShopBody instance) => <String, dynamic>{
  'active': instance.active,
  'address': ?instance.address,
  'id': instance.id,
  'name': instance.name,
  'name_bn': ?instance.nameBn,
  'owner_name': ?instance.ownerName,
  'phone': ?instance.phone,
  'route_id': instance.routeId,
};

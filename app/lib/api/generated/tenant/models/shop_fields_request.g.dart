// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'shop_fields_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ShopFields$Request _$ShopFields$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['active', 'address', 'name', 'name_bn', 'owner_name', 'phone', 'route_id'],
    requiredKeys: const ['active', 'name', 'route_id'],
    disallowNullValues: const ['active', 'address', 'name', 'name_bn', 'owner_name', 'phone', 'route_id'],
  );
  return ShopFields$Request(
    active: json['active'] as bool,
    address: json['address'] as String?,
    name: json['name'] as String,
    nameBn: json['name_bn'] as String?,
    ownerName: json['owner_name'] as String?,
    phone: json['phone'] as String?,
    routeId: json['route_id'] as String,
  );
}

Map<String, dynamic> _$ShopFields$RequestToJson(ShopFields$Request instance) => <String, dynamic>{
  'active': instance.active,
  'address': ?instance.address,
  'name': instance.name,
  'name_bn': ?instance.nameBn,
  'owner_name': ?instance.ownerName,
  'phone': ?instance.phone,
  'route_id': instance.routeId,
};

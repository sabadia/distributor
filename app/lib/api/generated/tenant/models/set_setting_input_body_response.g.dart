// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'set_setting_input_body_response.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

SetSettingInputBody$Response _$SetSettingInputBody$ResponseFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const [r'$schema', 'company_id', 'effective_from', 'product_id', 'route_id', 'staff_id', 'value'],
    requiredKeys: const ['value'],
    disallowNullValues: const [
      r'$schema',
      'company_id',
      'effective_from',
      'product_id',
      'route_id',
      'staff_id',
      'value',
    ],
  );
  return SetSettingInputBody$Response(
    schema: json[r'$schema'] as String?,
    companyId: json['company_id'] as String?,
    effectiveFrom: json['effective_from'] as String?,
    productId: json['product_id'] as String?,
    routeId: json['route_id'] as String?,
    staffId: json['staff_id'] as String?,
    value: json['value'] as String,
  );
}

Map<String, dynamic> _$SetSettingInputBody$ResponseToJson(SetSettingInputBody$Response instance) => <String, dynamic>{
  r'$schema': ?instance.schema,
  'company_id': ?instance.companyId,
  'effective_from': ?instance.effectiveFrom,
  'product_id': ?instance.productId,
  'route_id': ?instance.routeId,
  'staff_id': ?instance.staffId,
  'value': instance.value,
};

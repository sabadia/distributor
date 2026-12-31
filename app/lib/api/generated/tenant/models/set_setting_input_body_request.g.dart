// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'set_setting_input_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

SetSettingInputBody$Request _$SetSettingInputBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(
    json,
    allowedKeys: const ['company_id', 'effective_from', 'product_id', 'value'],
    requiredKeys: const ['value'],
    disallowNullValues: const ['company_id', 'effective_from', 'product_id', 'value'],
  );
  return SetSettingInputBody$Request(
    companyId: json['company_id'] as String?,
    effectiveFrom: json['effective_from'] as String?,
    productId: json['product_id'] as String?,
    value: json['value'] as String,
  );
}

Map<String, dynamic> _$SetSettingInputBody$RequestToJson(SetSettingInputBody$Request instance) => <String, dynamic>{
  'company_id': ?instance.companyId,
  'effective_from': ?instance.effectiveFrom,
  'product_id': ?instance.productId,
  'value': instance.value,
};

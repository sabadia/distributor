// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'list_output_company_body_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ListOutputCompanyBodyBody$Request _$ListOutputCompanyBodyBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(json, allowedKeys: const ['items'], requiredKeys: const ['items'], disallowNullValues: const ['items']);
  return ListOutputCompanyBodyBody$Request(
    items: (json['items'] as List<dynamic>).map((e) => CompanyBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$ListOutputCompanyBodyBody$RequestToJson(ListOutputCompanyBodyBody$Request instance) =>
    <String, dynamic>{'items': instance.items.map((e) => e.toJson()).toList()};

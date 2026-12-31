// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'list_output_label_body_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ListOutputLabelBodyBody$Request _$ListOutputLabelBodyBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(json, allowedKeys: const ['items'], requiredKeys: const ['items'], disallowNullValues: const ['items']);
  return ListOutputLabelBodyBody$Request(
    items: (json['items'] as List<dynamic>).map((e) => LabelBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$ListOutputLabelBodyBody$RequestToJson(ListOutputLabelBodyBody$Request instance) =>
    <String, dynamic>{'items': instance.items.map((e) => e.toJson()).toList()};

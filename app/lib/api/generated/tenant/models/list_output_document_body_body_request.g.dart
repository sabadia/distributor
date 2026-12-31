// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'list_output_document_body_body_request.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

ListOutputDocumentBodyBody$Request _$ListOutputDocumentBodyBody$RequestFromJson(Map<String, dynamic> json) {
  $checkKeys(json, allowedKeys: const ['items'], requiredKeys: const ['items'], disallowNullValues: const ['items']);
  return ListOutputDocumentBodyBody$Request(
    items: (json['items'] as List<dynamic>).map((e) => DocumentBody.fromJson(e as Map<String, dynamic>)).toList(),
  );
}

Map<String, dynamic> _$ListOutputDocumentBodyBody$RequestToJson(ListOutputDocumentBodyBody$Request instance) =>
    <String, dynamic>{'items': instance.items.map((e) => e.toJson()).toList()};

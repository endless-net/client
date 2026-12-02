// This is a generated file - do not edit.
//
// Generated from client/files/v1/exchange.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports
// ignore_for_file: unused_import

import 'dart:convert' as $convert;
import 'dart:core' as $core;
import 'dart:typed_data' as $typed_data;

@$core.Deprecated('Use fileOperationBindingDescriptor instead')
const FileOperationBinding$json = {
  '1': 'FileOperationBinding',
  '2': [
    {'1': 'operation_id', '3': 1, '4': 1, '5': 9, '10': 'operationId'},
    {'1': 'grant_id', '3': 2, '4': 1, '5': 9, '10': 'grantId'},
    {'1': 'resource_id', '3': 3, '4': 1, '5': 9, '10': 'resourceId'},
    {'1': 'grant_revision', '3': 4, '4': 1, '5': 4, '10': 'grantRevision'},
  ],
};

/// Descriptor for `FileOperationBinding`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List fileOperationBindingDescriptor = $convert.base64Decode(
    'ChRGaWxlT3BlcmF0aW9uQmluZGluZxIhCgxvcGVyYXRpb25faWQYASABKAlSC29wZXJhdGlvbk'
    'lkEhkKCGdyYW50X2lkGAIgASgJUgdncmFudElkEh8KC3Jlc291cmNlX2lkGAMgASgJUgpyZXNv'
    'dXJjZUlkEiUKDmdyYW50X3JldmlzaW9uGAQgASgEUg1ncmFudFJldmlzaW9u');

@$core.Deprecated('Use filePayloadChunkDescriptor instead')
const FilePayloadChunk$json = {
  '1': 'FilePayloadChunk',
  '2': [
    {'1': 'offset', '3': 1, '4': 1, '5': 4, '10': 'offset'},
    {'1': 'data', '3': 2, '4': 1, '5': 12, '10': 'data'},
  ],
};

/// Descriptor for `FilePayloadChunk`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List filePayloadChunkDescriptor = $convert.base64Decode(
    'ChBGaWxlUGF5bG9hZENodW5rEhYKBm9mZnNldBgBIAEoBFIGb2Zmc2V0EhIKBGRhdGEYAiABKA'
    'xSBGRhdGE=');

@$core.Deprecated('Use filePayloadEndDescriptor instead')
const FilePayloadEnd$json = {
  '1': 'FilePayloadEnd',
  '2': [
    {'1': 'sha256', '3': 1, '4': 1, '5': 12, '10': 'sha256'},
    {'1': 'size_bytes', '3': 2, '4': 1, '5': 4, '10': 'sizeBytes'},
  ],
};

/// Descriptor for `FilePayloadEnd`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List filePayloadEndDescriptor = $convert.base64Decode(
    'Cg5GaWxlUGF5bG9hZEVuZBIWCgZzaGEyNTYYASABKAxSBnNoYTI1NhIdCgpzaXplX2J5dGVzGA'
    'IgASgEUglzaXplQnl0ZXM=');

@$core.Deprecated('Use offeredFileDescriptor instead')
const OfferedFile$json = {
  '1': 'OfferedFile',
  '2': [
    {'1': 'display_name', '3': 1, '4': 1, '5': 9, '10': 'displayName'},
  ],
};

/// Descriptor for `OfferedFile`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List offeredFileDescriptor = $convert.base64Decode(
    'CgtPZmZlcmVkRmlsZRIhCgxkaXNwbGF5X25hbWUYASABKAlSC2Rpc3BsYXlOYW1l');

@$core.Deprecated('Use offerFileRequestDescriptor instead')
const OfferFileRequest$json = {
  '1': 'OfferFileRequest',
  '2': [
    {
      '1': 'binding',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.files.v1.FileOperationBinding',
      '10': 'binding'
    },
    {
      '1': 'file',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.client.files.v1.OfferedFile',
      '10': 'file'
    },
    {'1': 'size_bytes', '3': 3, '4': 1, '5': 4, '10': 'sizeBytes'},
  ],
};

/// Descriptor for `OfferFileRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List offerFileRequestDescriptor = $convert.base64Decode(
    'ChBPZmZlckZpbGVSZXF1ZXN0Ej8KB2JpbmRpbmcYASABKAsyJS5jbGllbnQuZmlsZXMudjEuRm'
    'lsZU9wZXJhdGlvbkJpbmRpbmdSB2JpbmRpbmcSMAoEZmlsZRgCIAEoCzIcLmNsaWVudC5maWxl'
    'cy52MS5PZmZlcmVkRmlsZVIEZmlsZRIdCgpzaXplX2J5dGVzGAMgASgEUglzaXplQnl0ZXM=');

@$core.Deprecated('Use offerFileResponseDescriptor instead')
const OfferFileResponse$json = {
  '1': 'OfferFileResponse',
  '2': [
    {
      '1': 'state',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.client.v0.FileDeliveryState',
      '10': 'state'
    },
  ],
};

/// Descriptor for `OfferFileResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List offerFileResponseDescriptor = $convert.base64Decode(
    'ChFPZmZlckZpbGVSZXNwb25zZRIyCgVzdGF0ZRgBIAEoDjIcLmNsaWVudC52MC5GaWxlRGVsaX'
    'ZlcnlTdGF0ZVIFc3RhdGU=');

@$core.Deprecated('Use folderWriteDescriptor instead')
const FolderWrite$json = {
  '1': 'FolderWrite',
  '2': [
    {
      '1': 'path',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.SharedFolderPath',
      '10': 'path'
    },
    {'1': 'replace', '3': 2, '4': 1, '5': 8, '10': 'replace'},
  ],
};

/// Descriptor for `FolderWrite`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List folderWriteDescriptor = $convert.base64Decode(
    'CgtGb2xkZXJXcml0ZRIvCgRwYXRoGAEgASgLMhsuY2xpZW50LnYwLlNoYXJlZEZvbGRlclBhdG'
    'hSBHBhdGgSGAoHcmVwbGFjZRgCIAEoCFIHcmVwbGFjZQ==');

@$core.Deprecated('Use fileWriteHeaderDescriptor instead')
const FileWriteHeader$json = {
  '1': 'FileWriteHeader',
  '2': [
    {
      '1': 'binding',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.files.v1.FileOperationBinding',
      '10': 'binding'
    },
    {'1': 'size_bytes', '3': 2, '4': 1, '5': 4, '10': 'sizeBytes'},
    {
      '1': 'transfer',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.client.files.v1.OfferedFile',
      '9': 0,
      '10': 'transfer'
    },
    {
      '1': 'folder',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.client.files.v1.FolderWrite',
      '9': 0,
      '10': 'folder'
    },
  ],
  '8': [
    {'1': 'target'},
  ],
};

/// Descriptor for `FileWriteHeader`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List fileWriteHeaderDescriptor = $convert.base64Decode(
    'Cg9GaWxlV3JpdGVIZWFkZXISPwoHYmluZGluZxgBIAEoCzIlLmNsaWVudC5maWxlcy52MS5GaW'
    'xlT3BlcmF0aW9uQmluZGluZ1IHYmluZGluZxIdCgpzaXplX2J5dGVzGAIgASgEUglzaXplQnl0'
    'ZXMSOgoIdHJhbnNmZXIYAyABKAsyHC5jbGllbnQuZmlsZXMudjEuT2ZmZXJlZEZpbGVIAFIIdH'
    'JhbnNmZXISNgoGZm9sZGVyGAQgASgLMhwuY2xpZW50LmZpbGVzLnYxLkZvbGRlcldyaXRlSABS'
    'BmZvbGRlckIICgZ0YXJnZXQ=');

@$core.Deprecated('Use writeFileRequestDescriptor instead')
const WriteFileRequest$json = {
  '1': 'WriteFileRequest',
  '2': [
    {
      '1': 'header',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.files.v1.FileWriteHeader',
      '9': 0,
      '10': 'header'
    },
    {
      '1': 'chunk',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.client.files.v1.FilePayloadChunk',
      '9': 0,
      '10': 'chunk'
    },
    {
      '1': 'end',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.client.files.v1.FilePayloadEnd',
      '9': 0,
      '10': 'end'
    },
  ],
  '8': [
    {'1': 'frame'},
  ],
};

/// Descriptor for `WriteFileRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List writeFileRequestDescriptor = $convert.base64Decode(
    'ChBXcml0ZUZpbGVSZXF1ZXN0EjoKBmhlYWRlchgBIAEoCzIgLmNsaWVudC5maWxlcy52MS5GaW'
    'xlV3JpdGVIZWFkZXJIAFIGaGVhZGVyEjkKBWNodW5rGAIgASgLMiEuY2xpZW50LmZpbGVzLnYx'
    'LkZpbGVQYXlsb2FkQ2h1bmtIAFIFY2h1bmsSMwoDZW5kGAMgASgLMh8uY2xpZW50LmZpbGVzLn'
    'YxLkZpbGVQYXlsb2FkRW5kSABSA2VuZEIHCgVmcmFtZQ==');

@$core.Deprecated('Use writeFileResponseDescriptor instead')
const WriteFileResponse$json = {
  '1': 'WriteFileResponse',
  '2': [
    {'1': 'operation_id', '3': 1, '4': 1, '5': 9, '10': 'operationId'},
  ],
};

/// Descriptor for `WriteFileResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List writeFileResponseDescriptor = $convert.base64Decode(
    'ChFXcml0ZUZpbGVSZXNwb25zZRIhCgxvcGVyYXRpb25faWQYASABKAlSC29wZXJhdGlvbklk');

@$core.Deprecated('Use readFileRequestDescriptor instead')
const ReadFileRequest$json = {
  '1': 'ReadFileRequest',
  '2': [
    {
      '1': 'binding',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.files.v1.FileOperationBinding',
      '10': 'binding'
    },
    {
      '1': 'path',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.client.v0.SharedFolderPath',
      '10': 'path'
    },
  ],
};

/// Descriptor for `ReadFileRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List readFileRequestDescriptor = $convert.base64Decode(
    'Cg9SZWFkRmlsZVJlcXVlc3QSPwoHYmluZGluZxgBIAEoCzIlLmNsaWVudC5maWxlcy52MS5GaW'
    'xlT3BlcmF0aW9uQmluZGluZ1IHYmluZGluZxIvCgRwYXRoGAIgASgLMhsuY2xpZW50LnYwLlNo'
    'YXJlZEZvbGRlclBhdGhSBHBhdGg=');

@$core.Deprecated('Use fileReadHeaderDescriptor instead')
const FileReadHeader$json = {
  '1': 'FileReadHeader',
  '2': [
    {'1': 'size_bytes', '3': 1, '4': 1, '5': 4, '10': 'sizeBytes'},
  ],
};

/// Descriptor for `FileReadHeader`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List fileReadHeaderDescriptor = $convert.base64Decode(
    'Cg5GaWxlUmVhZEhlYWRlchIdCgpzaXplX2J5dGVzGAEgASgEUglzaXplQnl0ZXM=');

@$core.Deprecated('Use readFileResponseDescriptor instead')
const ReadFileResponse$json = {
  '1': 'ReadFileResponse',
  '2': [
    {
      '1': 'header',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.files.v1.FileReadHeader',
      '9': 0,
      '10': 'header'
    },
    {
      '1': 'chunk',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.client.files.v1.FilePayloadChunk',
      '9': 0,
      '10': 'chunk'
    },
    {
      '1': 'end',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.client.files.v1.FilePayloadEnd',
      '9': 0,
      '10': 'end'
    },
  ],
  '8': [
    {'1': 'frame'},
  ],
};

/// Descriptor for `ReadFileResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List readFileResponseDescriptor = $convert.base64Decode(
    'ChBSZWFkRmlsZVJlc3BvbnNlEjkKBmhlYWRlchgBIAEoCzIfLmNsaWVudC5maWxlcy52MS5GaW'
    'xlUmVhZEhlYWRlckgAUgZoZWFkZXISOQoFY2h1bmsYAiABKAsyIS5jbGllbnQuZmlsZXMudjEu'
    'RmlsZVBheWxvYWRDaHVua0gAUgVjaHVuaxIzCgNlbmQYAyABKAsyHy5jbGllbnQuZmlsZXMudj'
    'EuRmlsZVBheWxvYWRFbmRIAFIDZW5kQgcKBWZyYW1l');

@$core.Deprecated('Use browseFolderRequestDescriptor instead')
const BrowseFolderRequest$json = {
  '1': 'BrowseFolderRequest',
  '2': [
    {
      '1': 'binding',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.files.v1.FileOperationBinding',
      '10': 'binding'
    },
    {
      '1': 'directory',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.client.v0.SharedFolderPath',
      '10': 'directory'
    },
    {'1': 'page_size', '3': 3, '4': 1, '5': 13, '10': 'pageSize'},
    {'1': 'page_token', '3': 4, '4': 1, '5': 9, '10': 'pageToken'},
  ],
};

/// Descriptor for `BrowseFolderRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List browseFolderRequestDescriptor = $convert.base64Decode(
    'ChNCcm93c2VGb2xkZXJSZXF1ZXN0Ej8KB2JpbmRpbmcYASABKAsyJS5jbGllbnQuZmlsZXMudj'
    'EuRmlsZU9wZXJhdGlvbkJpbmRpbmdSB2JpbmRpbmcSOQoJZGlyZWN0b3J5GAIgASgLMhsuY2xp'
    'ZW50LnYwLlNoYXJlZEZvbGRlclBhdGhSCWRpcmVjdG9yeRIbCglwYWdlX3NpemUYAyABKA1SCH'
    'BhZ2VTaXplEh0KCnBhZ2VfdG9rZW4YBCABKAlSCXBhZ2VUb2tlbg==');

@$core.Deprecated('Use browseFolderResponseDescriptor instead')
const BrowseFolderResponse$json = {
  '1': 'BrowseFolderResponse',
  '2': [
    {
      '1': 'entries',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.client.v0.SharedFolderEntry',
      '10': 'entries'
    },
    {'1': 'next_page_token', '3': 2, '4': 1, '5': 9, '10': 'nextPageToken'},
  ],
};

/// Descriptor for `BrowseFolderResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List browseFolderResponseDescriptor = $convert.base64Decode(
    'ChRCcm93c2VGb2xkZXJSZXNwb25zZRI2CgdlbnRyaWVzGAEgAygLMhwuY2xpZW50LnYwLlNoYX'
    'JlZEZvbGRlckVudHJ5UgdlbnRyaWVzEiYKD25leHRfcGFnZV90b2tlbhgCIAEoCVINbmV4dFBh'
    'Z2VUb2tlbg==');

@$core.Deprecated('Use renameFileRequestDescriptor instead')
const RenameFileRequest$json = {
  '1': 'RenameFileRequest',
  '2': [
    {
      '1': 'binding',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.files.v1.FileOperationBinding',
      '10': 'binding'
    },
    {
      '1': 'source',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.client.v0.SharedFolderPath',
      '10': 'source'
    },
    {
      '1': 'destination',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.client.v0.SharedFolderPath',
      '10': 'destination'
    },
  ],
};

/// Descriptor for `RenameFileRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List renameFileRequestDescriptor = $convert.base64Decode(
    'ChFSZW5hbWVGaWxlUmVxdWVzdBI/CgdiaW5kaW5nGAEgASgLMiUuY2xpZW50LmZpbGVzLnYxLk'
    'ZpbGVPcGVyYXRpb25CaW5kaW5nUgdiaW5kaW5nEjMKBnNvdXJjZRgCIAEoCzIbLmNsaWVudC52'
    'MC5TaGFyZWRGb2xkZXJQYXRoUgZzb3VyY2USPQoLZGVzdGluYXRpb24YAyABKAsyGy5jbGllbn'
    'QudjAuU2hhcmVkRm9sZGVyUGF0aFILZGVzdGluYXRpb24=');

@$core.Deprecated('Use renameFileResponseDescriptor instead')
const RenameFileResponse$json = {
  '1': 'RenameFileResponse',
  '2': [
    {'1': 'operation_id', '3': 1, '4': 1, '5': 9, '10': 'operationId'},
  ],
};

/// Descriptor for `RenameFileResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List renameFileResponseDescriptor = $convert.base64Decode(
    'ChJSZW5hbWVGaWxlUmVzcG9uc2USIQoMb3BlcmF0aW9uX2lkGAEgASgJUgtvcGVyYXRpb25JZA'
    '==');

@$core.Deprecated('Use deleteFileRequestDescriptor instead')
const DeleteFileRequest$json = {
  '1': 'DeleteFileRequest',
  '2': [
    {
      '1': 'binding',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.files.v1.FileOperationBinding',
      '10': 'binding'
    },
    {
      '1': 'path',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.client.v0.SharedFolderPath',
      '10': 'path'
    },
  ],
};

/// Descriptor for `DeleteFileRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteFileRequestDescriptor = $convert.base64Decode(
    'ChFEZWxldGVGaWxlUmVxdWVzdBI/CgdiaW5kaW5nGAEgASgLMiUuY2xpZW50LmZpbGVzLnYxLk'
    'ZpbGVPcGVyYXRpb25CaW5kaW5nUgdiaW5kaW5nEi8KBHBhdGgYAiABKAsyGy5jbGllbnQudjAu'
    'U2hhcmVkRm9sZGVyUGF0aFIEcGF0aA==');

@$core.Deprecated('Use deleteFileResponseDescriptor instead')
const DeleteFileResponse$json = {
  '1': 'DeleteFileResponse',
  '2': [
    {'1': 'operation_id', '3': 1, '4': 1, '5': 9, '10': 'operationId'},
  ],
};

/// Descriptor for `DeleteFileResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteFileResponseDescriptor = $convert.base64Decode(
    'ChJEZWxldGVGaWxlUmVzcG9uc2USIQoMb3BlcmF0aW9uX2lkGAEgASgJUgtvcGVyYXRpb25JZA'
    '==');

// This is a generated file - do not edit.
//
// Generated from client/v0/files.proto.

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

@$core.Deprecated('Use folderAccessModeDescriptor instead')
const FolderAccessMode$json = {
  '1': 'FolderAccessMode',
  '2': [
    {'1': 'FOLDER_ACCESS_MODE_UNSPECIFIED', '2': 0},
    {'1': 'FOLDER_ACCESS_MODE_READ', '2': 1},
    {'1': 'FOLDER_ACCESS_MODE_READ_WRITE', '2': 2},
  ],
};

/// Descriptor for `FolderAccessMode`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List folderAccessModeDescriptor = $convert.base64Decode(
    'ChBGb2xkZXJBY2Nlc3NNb2RlEiIKHkZPTERFUl9BQ0NFU1NfTU9ERV9VTlNQRUNJRklFRBAAEh'
    'sKF0ZPTERFUl9BQ0NFU1NfTU9ERV9SRUFEEAESIQodRk9MREVSX0FDQ0VTU19NT0RFX1JFQURf'
    'V1JJVEUQAg==');

@$core.Deprecated('Use fileDeliveryStateDescriptor instead')
const FileDeliveryState$json = {
  '1': 'FileDeliveryState',
  '2': [
    {'1': 'FILE_DELIVERY_STATE_UNSPECIFIED', '2': 0},
    {'1': 'FILE_DELIVERY_STATE_PENDING', '2': 1},
    {'1': 'FILE_DELIVERY_STATE_TRANSFERRING', '2': 2},
    {'1': 'FILE_DELIVERY_STATE_UNCONFIRMED', '2': 3},
    {'1': 'FILE_DELIVERY_STATE_DELIVERED', '2': 4},
    {'1': 'FILE_DELIVERY_STATE_FAILED', '2': 5},
    {'1': 'FILE_DELIVERY_STATE_CANCELLED', '2': 6},
    {'1': 'FILE_DELIVERY_STATE_RESTRICTED', '2': 7},
    {'1': 'FILE_DELIVERY_STATE_AWAITING_ACCEPTANCE', '2': 8},
    {'1': 'FILE_DELIVERY_STATE_ACCEPTED', '2': 9},
  ],
};

/// Descriptor for `FileDeliveryState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List fileDeliveryStateDescriptor = $convert.base64Decode(
    'ChFGaWxlRGVsaXZlcnlTdGF0ZRIjCh9GSUxFX0RFTElWRVJZX1NUQVRFX1VOU1BFQ0lGSUVEEA'
    'ASHwobRklMRV9ERUxJVkVSWV9TVEFURV9QRU5ESU5HEAESJAogRklMRV9ERUxJVkVSWV9TVEFU'
    'RV9UUkFOU0ZFUlJJTkcQAhIjCh9GSUxFX0RFTElWRVJZX1NUQVRFX1VOQ09ORklSTUVEEAMSIQ'
    'odRklMRV9ERUxJVkVSWV9TVEFURV9ERUxJVkVSRUQQBBIeChpGSUxFX0RFTElWRVJZX1NUQVRF'
    'X0ZBSUxFRBAFEiEKHUZJTEVfREVMSVZFUllfU1RBVEVfQ0FOQ0VMTEVEEAYSIgoeRklMRV9ERU'
    'xJVkVSWV9TVEFURV9SRVNUUklDVEVEEAcSKwonRklMRV9ERUxJVkVSWV9TVEFURV9BV0FJVElO'
    'R19BQ0NFUFRBTkNFEAgSIAocRklMRV9ERUxJVkVSWV9TVEFURV9BQ0NFUFRFRBAJ');

@$core.Deprecated('Use sharedFolderViewDescriptor instead')
const SharedFolderView$json = {
  '1': 'SharedFolderView',
  '2': [
    {'1': 'SHARED_FOLDER_VIEW_UNSPECIFIED', '2': 0},
    {'1': 'SHARED_FOLDER_VIEW_OWNED', '2': 1},
    {'1': 'SHARED_FOLDER_VIEW_RECEIVED', '2': 2},
  ],
};

/// Descriptor for `SharedFolderView`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List sharedFolderViewDescriptor = $convert.base64Decode(
    'ChBTaGFyZWRGb2xkZXJWaWV3EiIKHlNIQVJFRF9GT0xERVJfVklFV19VTlNQRUNJRklFRBAAEh'
    'wKGFNIQVJFRF9GT0xERVJfVklFV19PV05FRBABEh8KG1NIQVJFRF9GT0xERVJfVklFV19SRUNF'
    'SVZFRBAC');

@$core.Deprecated('Use fileRecipientDescriptor instead')
const FileRecipient$json = {
  '1': 'FileRecipient',
  '2': [
    {'1': 'user_id', '3': 1, '4': 1, '5': 9, '10': 'userId'},
    {'1': 'node_id', '3': 2, '4': 1, '5': 9, '10': 'nodeId'},
  ],
};

/// Descriptor for `FileRecipient`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List fileRecipientDescriptor = $convert.base64Decode(
    'Cg1GaWxlUmVjaXBpZW50EhcKB3VzZXJfaWQYASABKAlSBnVzZXJJZBIXCgdub2RlX2lkGAIgAS'
    'gJUgZub2RlSWQ=');

@$core.Deprecated('Use fileDeliveryDescriptor instead')
const FileDelivery$json = {
  '1': 'FileDelivery',
  '2': [
    {'1': 'operation_id', '3': 1, '4': 1, '5': 9, '10': 'operationId'},
    {
      '1': 'state',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.client.v0.FileDeliveryState',
      '10': 'state'
    },
    {
      '1': 'sender',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.client.v0.FileRecipient',
      '10': 'sender'
    },
    {
      '1': 'recipient',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.client.v0.FileRecipient',
      '10': 'recipient'
    },
    {'1': 'display_name', '3': 5, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'size_bytes', '3': 6, '4': 1, '5': 4, '10': 'sizeBytes'},
    {
      '1': 'received_local_path',
      '3': 7,
      '4': 1,
      '5': 9,
      '10': 'receivedLocalPath'
    },
    {
      '1': 'error_code',
      '3': 8,
      '4': 1,
      '5': 14,
      '6': '.client.v0.ErrorCode',
      '10': 'errorCode'
    },
  ],
};

/// Descriptor for `FileDelivery`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List fileDeliveryDescriptor = $convert.base64Decode(
    'CgxGaWxlRGVsaXZlcnkSIQoMb3BlcmF0aW9uX2lkGAEgASgJUgtvcGVyYXRpb25JZBIyCgVzdG'
    'F0ZRgCIAEoDjIcLmNsaWVudC52MC5GaWxlRGVsaXZlcnlTdGF0ZVIFc3RhdGUSMAoGc2VuZGVy'
    'GAMgASgLMhguY2xpZW50LnYwLkZpbGVSZWNpcGllbnRSBnNlbmRlchI2CglyZWNpcGllbnQYBC'
    'ABKAsyGC5jbGllbnQudjAuRmlsZVJlY2lwaWVudFIJcmVjaXBpZW50EiEKDGRpc3BsYXlfbmFt'
    'ZRgFIAEoCVILZGlzcGxheU5hbWUSHQoKc2l6ZV9ieXRlcxgGIAEoBFIJc2l6ZUJ5dGVzEi4KE3'
    'JlY2VpdmVkX2xvY2FsX3BhdGgYByABKAlSEXJlY2VpdmVkTG9jYWxQYXRoEjMKCmVycm9yX2Nv'
    'ZGUYCCABKA4yFC5jbGllbnQudjAuRXJyb3JDb2RlUgllcnJvckNvZGU=');

@$core.Deprecated('Use startFileTransferRequestDescriptor instead')
const StartFileTransferRequest$json = {
  '1': 'StartFileTransferRequest',
  '2': [
    {
      '1': 'profile',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ProfileRef',
      '10': 'profile'
    },
    {
      '1': 'mutation',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.client.v0.MutationContext',
      '10': 'mutation'
    },
    {'1': 'operation_id', '3': 3, '4': 1, '5': 9, '10': 'operationId'},
    {
      '1': 'recipient',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.client.v0.FileRecipient',
      '10': 'recipient'
    },
    {'1': 'local_source', '3': 5, '4': 1, '5': 9, '10': 'localSource'},
    {
      '1': 'expires_at',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'expiresAt'
    },
  ],
};

/// Descriptor for `StartFileTransferRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List startFileTransferRequestDescriptor = $convert.base64Decode(
    'ChhTdGFydEZpbGVUcmFuc2ZlclJlcXVlc3QSLwoHcHJvZmlsZRgBIAEoCzIVLmNsaWVudC52MC'
    '5Qcm9maWxlUmVmUgdwcm9maWxlEjYKCG11dGF0aW9uGAIgASgLMhouY2xpZW50LnYwLk11dGF0'
    'aW9uQ29udGV4dFIIbXV0YXRpb24SIQoMb3BlcmF0aW9uX2lkGAMgASgJUgtvcGVyYXRpb25JZB'
    'I2CglyZWNpcGllbnQYBCABKAsyGC5jbGllbnQudjAuRmlsZVJlY2lwaWVudFIJcmVjaXBpZW50'
    'EiEKDGxvY2FsX3NvdXJjZRgFIAEoCVILbG9jYWxTb3VyY2USOQoKZXhwaXJlc19hdBgGIAEoCz'
    'IaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSCWV4cGlyZXNBdA==');

@$core.Deprecated('Use startFileTransferResponseDescriptor instead')
const StartFileTransferResponse$json = {
  '1': 'StartFileTransferResponse',
  '2': [
    {
      '1': 'transfer',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.FileDelivery',
      '10': 'transfer'
    },
  ],
};

/// Descriptor for `StartFileTransferResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List startFileTransferResponseDescriptor =
    $convert.base64Decode(
        'ChlTdGFydEZpbGVUcmFuc2ZlclJlc3BvbnNlEjMKCHRyYW5zZmVyGAEgASgLMhcuY2xpZW50Ln'
        'YwLkZpbGVEZWxpdmVyeVIIdHJhbnNmZXI=');

@$core.Deprecated('Use acceptFileTransferRequestDescriptor instead')
const AcceptFileTransferRequest$json = {
  '1': 'AcceptFileTransferRequest',
  '2': [
    {
      '1': 'profile',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ProfileRef',
      '10': 'profile'
    },
    {
      '1': 'mutation',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.client.v0.MutationContext',
      '10': 'mutation'
    },
    {'1': 'operation_id', '3': 3, '4': 1, '5': 9, '10': 'operationId'},
    {'1': 'command_id', '3': 4, '4': 1, '5': 9, '10': 'commandId'},
    {
      '1': 'local_destination',
      '3': 5,
      '4': 1,
      '5': 9,
      '10': 'localDestination'
    },
  ],
};

/// Descriptor for `AcceptFileTransferRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List acceptFileTransferRequestDescriptor = $convert.base64Decode(
    'ChlBY2NlcHRGaWxlVHJhbnNmZXJSZXF1ZXN0Ei8KB3Byb2ZpbGUYASABKAsyFS5jbGllbnQudj'
    'AuUHJvZmlsZVJlZlIHcHJvZmlsZRI2CghtdXRhdGlvbhgCIAEoCzIaLmNsaWVudC52MC5NdXRh'
    'dGlvbkNvbnRleHRSCG11dGF0aW9uEiEKDG9wZXJhdGlvbl9pZBgDIAEoCVILb3BlcmF0aW9uSW'
    'QSHQoKY29tbWFuZF9pZBgEIAEoCVIJY29tbWFuZElkEisKEWxvY2FsX2Rlc3RpbmF0aW9uGAUg'
    'ASgJUhBsb2NhbERlc3RpbmF0aW9u');

@$core.Deprecated('Use acceptFileTransferResponseDescriptor instead')
const AcceptFileTransferResponse$json = {
  '1': 'AcceptFileTransferResponse',
  '2': [
    {
      '1': 'transfer',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.FileDelivery',
      '10': 'transfer'
    },
  ],
};

/// Descriptor for `AcceptFileTransferResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List acceptFileTransferResponseDescriptor =
    $convert.base64Decode(
        'ChpBY2NlcHRGaWxlVHJhbnNmZXJSZXNwb25zZRIzCgh0cmFuc2ZlchgBIAEoCzIXLmNsaWVudC'
        '52MC5GaWxlRGVsaXZlcnlSCHRyYW5zZmVy');

@$core.Deprecated('Use getFileTransferRequestDescriptor instead')
const GetFileTransferRequest$json = {
  '1': 'GetFileTransferRequest',
  '2': [
    {
      '1': 'profile',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ProfileRef',
      '10': 'profile'
    },
    {'1': 'operation_id', '3': 2, '4': 1, '5': 9, '10': 'operationId'},
  ],
};

/// Descriptor for `GetFileTransferRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getFileTransferRequestDescriptor = $convert.base64Decode(
    'ChZHZXRGaWxlVHJhbnNmZXJSZXF1ZXN0Ei8KB3Byb2ZpbGUYASABKAsyFS5jbGllbnQudjAuUH'
    'JvZmlsZVJlZlIHcHJvZmlsZRIhCgxvcGVyYXRpb25faWQYAiABKAlSC29wZXJhdGlvbklk');

@$core.Deprecated('Use getFileTransferResponseDescriptor instead')
const GetFileTransferResponse$json = {
  '1': 'GetFileTransferResponse',
  '2': [
    {
      '1': 'transfer',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.FileDelivery',
      '10': 'transfer'
    },
  ],
};

/// Descriptor for `GetFileTransferResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getFileTransferResponseDescriptor =
    $convert.base64Decode(
        'ChdHZXRGaWxlVHJhbnNmZXJSZXNwb25zZRIzCgh0cmFuc2ZlchgBIAEoCzIXLmNsaWVudC52MC'
        '5GaWxlRGVsaXZlcnlSCHRyYW5zZmVy');

@$core.Deprecated('Use listFileTransfersRequestDescriptor instead')
const ListFileTransfersRequest$json = {
  '1': 'ListFileTransfersRequest',
  '2': [
    {
      '1': 'profile',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ProfileRef',
      '10': 'profile'
    },
    {'1': 'page_size', '3': 2, '4': 1, '5': 13, '10': 'pageSize'},
    {'1': 'page_token', '3': 3, '4': 1, '5': 9, '10': 'pageToken'},
  ],
};

/// Descriptor for `ListFileTransfersRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listFileTransfersRequestDescriptor = $convert.base64Decode(
    'ChhMaXN0RmlsZVRyYW5zZmVyc1JlcXVlc3QSLwoHcHJvZmlsZRgBIAEoCzIVLmNsaWVudC52MC'
    '5Qcm9maWxlUmVmUgdwcm9maWxlEhsKCXBhZ2Vfc2l6ZRgCIAEoDVIIcGFnZVNpemUSHQoKcGFn'
    'ZV90b2tlbhgDIAEoCVIJcGFnZVRva2Vu');

@$core.Deprecated('Use listFileTransfersResponseDescriptor instead')
const ListFileTransfersResponse$json = {
  '1': 'ListFileTransfersResponse',
  '2': [
    {
      '1': 'transfers',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.client.v0.FileDelivery',
      '10': 'transfers'
    },
    {'1': 'next_page_token', '3': 2, '4': 1, '5': 9, '10': 'nextPageToken'},
  ],
};

/// Descriptor for `ListFileTransfersResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listFileTransfersResponseDescriptor = $convert.base64Decode(
    'ChlMaXN0RmlsZVRyYW5zZmVyc1Jlc3BvbnNlEjUKCXRyYW5zZmVycxgBIAMoCzIXLmNsaWVudC'
    '52MC5GaWxlRGVsaXZlcnlSCXRyYW5zZmVycxImCg9uZXh0X3BhZ2VfdG9rZW4YAiABKAlSDW5l'
    'eHRQYWdlVG9rZW4=');

@$core.Deprecated('Use cancelFileTransferRequestDescriptor instead')
const CancelFileTransferRequest$json = {
  '1': 'CancelFileTransferRequest',
  '2': [
    {
      '1': 'profile',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ProfileRef',
      '10': 'profile'
    },
    {
      '1': 'mutation',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.client.v0.MutationContext',
      '10': 'mutation'
    },
    {'1': 'operation_id', '3': 3, '4': 1, '5': 9, '10': 'operationId'},
    {'1': 'command_id', '3': 4, '4': 1, '5': 9, '10': 'commandId'},
  ],
};

/// Descriptor for `CancelFileTransferRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List cancelFileTransferRequestDescriptor = $convert.base64Decode(
    'ChlDYW5jZWxGaWxlVHJhbnNmZXJSZXF1ZXN0Ei8KB3Byb2ZpbGUYASABKAsyFS5jbGllbnQudj'
    'AuUHJvZmlsZVJlZlIHcHJvZmlsZRI2CghtdXRhdGlvbhgCIAEoCzIaLmNsaWVudC52MC5NdXRh'
    'dGlvbkNvbnRleHRSCG11dGF0aW9uEiEKDG9wZXJhdGlvbl9pZBgDIAEoCVILb3BlcmF0aW9uSW'
    'QSHQoKY29tbWFuZF9pZBgEIAEoCVIJY29tbWFuZElk');

@$core.Deprecated('Use cancelFileTransferResponseDescriptor instead')
const CancelFileTransferResponse$json = {
  '1': 'CancelFileTransferResponse',
  '2': [
    {
      '1': 'transfer',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.FileDelivery',
      '10': 'transfer'
    },
  ],
};

/// Descriptor for `CancelFileTransferResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List cancelFileTransferResponseDescriptor =
    $convert.base64Decode(
        'ChpDYW5jZWxGaWxlVHJhbnNmZXJSZXNwb25zZRIzCgh0cmFuc2ZlchgBIAEoCzIXLmNsaWVudC'
        '52MC5GaWxlRGVsaXZlcnlSCHRyYW5zZmVy');

@$core.Deprecated('Use sharedFolderGrantDescriptor instead')
const SharedFolderGrant$json = {
  '1': 'SharedFolderGrant',
  '2': [
    {'1': 'grant_id', '3': 1, '4': 1, '5': 9, '10': 'grantId'},
    {'1': 'folder_id', '3': 2, '4': 1, '5': 9, '10': 'folderId'},
    {
      '1': 'owner',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.client.v0.FileRecipient',
      '10': 'owner'
    },
    {
      '1': 'recipient',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.client.v0.FileRecipient',
      '10': 'recipient'
    },
    {
      '1': 'mode',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.client.v0.FolderAccessMode',
      '10': 'mode'
    },
    {
      '1': 'expires_at',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'expiresAt'
    },
    {'1': 'revision', '3': 7, '4': 1, '5': 4, '10': 'revision'},
    {
      '1': 'revoked_at',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'revokedAt'
    },
    {'1': 'applied_revision', '3': 9, '4': 1, '5': 4, '10': 'appliedRevision'},
    {'1': 'display_name', '3': 10, '4': 1, '5': 9, '10': 'displayName'},
  ],
};

/// Descriptor for `SharedFolderGrant`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sharedFolderGrantDescriptor = $convert.base64Decode(
    'ChFTaGFyZWRGb2xkZXJHcmFudBIZCghncmFudF9pZBgBIAEoCVIHZ3JhbnRJZBIbCglmb2xkZX'
    'JfaWQYAiABKAlSCGZvbGRlcklkEi4KBW93bmVyGAMgASgLMhguY2xpZW50LnYwLkZpbGVSZWNp'
    'cGllbnRSBW93bmVyEjYKCXJlY2lwaWVudBgEIAEoCzIYLmNsaWVudC52MC5GaWxlUmVjaXBpZW'
    '50UglyZWNpcGllbnQSLwoEbW9kZRgFIAEoDjIbLmNsaWVudC52MC5Gb2xkZXJBY2Nlc3NNb2Rl'
    'UgRtb2RlEjkKCmV4cGlyZXNfYXQYBiABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUg'
    'lleHBpcmVzQXQSGgoIcmV2aXNpb24YByABKARSCHJldmlzaW9uEjkKCnJldm9rZWRfYXQYCCAB'
    'KAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUglyZXZva2VkQXQSKQoQYXBwbGllZF9yZX'
    'Zpc2lvbhgJIAEoBFIPYXBwbGllZFJldmlzaW9uEiEKDGRpc3BsYXlfbmFtZRgKIAEoCVILZGlz'
    'cGxheU5hbWU=');

@$core.Deprecated('Use setSharedFolderGrantRequestDescriptor instead')
const SetSharedFolderGrantRequest$json = {
  '1': 'SetSharedFolderGrantRequest',
  '2': [
    {
      '1': 'profile',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ProfileRef',
      '10': 'profile'
    },
    {
      '1': 'mutation',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.client.v0.MutationContext',
      '10': 'mutation'
    },
    {'1': 'command_id', '3': 3, '4': 1, '5': 9, '10': 'commandId'},
    {'1': 'grant_id', '3': 4, '4': 1, '5': 9, '10': 'grantId'},
    {'1': 'folder_id', '3': 5, '4': 1, '5': 9, '10': 'folderId'},
    {
      '1': 'recipient',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.client.v0.FileRecipient',
      '10': 'recipient'
    },
    {
      '1': 'mode',
      '3': 7,
      '4': 1,
      '5': 14,
      '6': '.client.v0.FolderAccessMode',
      '10': 'mode'
    },
    {
      '1': 'expires_at',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'expiresAt'
    },
    {
      '1': 'expected_revision',
      '3': 9,
      '4': 1,
      '5': 4,
      '10': 'expectedRevision'
    },
    {'1': 'local_folder', '3': 10, '4': 1, '5': 9, '10': 'localFolder'},
  ],
};

/// Descriptor for `SetSharedFolderGrantRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setSharedFolderGrantRequestDescriptor = $convert.base64Decode(
    'ChtTZXRTaGFyZWRGb2xkZXJHcmFudFJlcXVlc3QSLwoHcHJvZmlsZRgBIAEoCzIVLmNsaWVudC'
    '52MC5Qcm9maWxlUmVmUgdwcm9maWxlEjYKCG11dGF0aW9uGAIgASgLMhouY2xpZW50LnYwLk11'
    'dGF0aW9uQ29udGV4dFIIbXV0YXRpb24SHQoKY29tbWFuZF9pZBgDIAEoCVIJY29tbWFuZElkEh'
    'kKCGdyYW50X2lkGAQgASgJUgdncmFudElkEhsKCWZvbGRlcl9pZBgFIAEoCVIIZm9sZGVySWQS'
    'NgoJcmVjaXBpZW50GAYgASgLMhguY2xpZW50LnYwLkZpbGVSZWNpcGllbnRSCXJlY2lwaWVudB'
    'IvCgRtb2RlGAcgASgOMhsuY2xpZW50LnYwLkZvbGRlckFjY2Vzc01vZGVSBG1vZGUSOQoKZXhw'
    'aXJlc19hdBgIIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSCWV4cGlyZXNBdBIrCh'
    'FleHBlY3RlZF9yZXZpc2lvbhgJIAEoBFIQZXhwZWN0ZWRSZXZpc2lvbhIhCgxsb2NhbF9mb2xk'
    'ZXIYCiABKAlSC2xvY2FsRm9sZGVy');

@$core.Deprecated('Use setSharedFolderGrantResponseDescriptor instead')
const SetSharedFolderGrantResponse$json = {
  '1': 'SetSharedFolderGrantResponse',
  '2': [
    {
      '1': 'grant',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.SharedFolderGrant',
      '10': 'grant'
    },
  ],
};

/// Descriptor for `SetSharedFolderGrantResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setSharedFolderGrantResponseDescriptor =
    $convert.base64Decode(
        'ChxTZXRTaGFyZWRGb2xkZXJHcmFudFJlc3BvbnNlEjIKBWdyYW50GAEgASgLMhwuY2xpZW50Ln'
        'YwLlNoYXJlZEZvbGRlckdyYW50UgVncmFudA==');

@$core.Deprecated('Use revokeSharedFolderGrantRequestDescriptor instead')
const RevokeSharedFolderGrantRequest$json = {
  '1': 'RevokeSharedFolderGrantRequest',
  '2': [
    {
      '1': 'profile',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ProfileRef',
      '10': 'profile'
    },
    {
      '1': 'mutation',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.client.v0.MutationContext',
      '10': 'mutation'
    },
    {'1': 'command_id', '3': 3, '4': 1, '5': 9, '10': 'commandId'},
    {'1': 'grant_id', '3': 4, '4': 1, '5': 9, '10': 'grantId'},
    {
      '1': 'expected_revision',
      '3': 5,
      '4': 1,
      '5': 4,
      '10': 'expectedRevision'
    },
  ],
};

/// Descriptor for `RevokeSharedFolderGrantRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List revokeSharedFolderGrantRequestDescriptor = $convert.base64Decode(
    'Ch5SZXZva2VTaGFyZWRGb2xkZXJHcmFudFJlcXVlc3QSLwoHcHJvZmlsZRgBIAEoCzIVLmNsaW'
    'VudC52MC5Qcm9maWxlUmVmUgdwcm9maWxlEjYKCG11dGF0aW9uGAIgASgLMhouY2xpZW50LnYw'
    'Lk11dGF0aW9uQ29udGV4dFIIbXV0YXRpb24SHQoKY29tbWFuZF9pZBgDIAEoCVIJY29tbWFuZE'
    'lkEhkKCGdyYW50X2lkGAQgASgJUgdncmFudElkEisKEWV4cGVjdGVkX3JldmlzaW9uGAUgASgE'
    'UhBleHBlY3RlZFJldmlzaW9u');

@$core.Deprecated('Use revokeSharedFolderGrantResponseDescriptor instead')
const RevokeSharedFolderGrantResponse$json = {
  '1': 'RevokeSharedFolderGrantResponse',
  '2': [
    {
      '1': 'grant',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.SharedFolderGrant',
      '10': 'grant'
    },
  ],
};

/// Descriptor for `RevokeSharedFolderGrantResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List revokeSharedFolderGrantResponseDescriptor =
    $convert.base64Decode(
        'Ch9SZXZva2VTaGFyZWRGb2xkZXJHcmFudFJlc3BvbnNlEjIKBWdyYW50GAEgASgLMhwuY2xpZW'
        '50LnYwLlNoYXJlZEZvbGRlckdyYW50UgVncmFudA==');

@$core.Deprecated('Use listSharedFolderGrantsRequestDescriptor instead')
const ListSharedFolderGrantsRequest$json = {
  '1': 'ListSharedFolderGrantsRequest',
  '2': [
    {
      '1': 'profile',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ProfileRef',
      '10': 'profile'
    },
    {
      '1': 'view',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.client.v0.SharedFolderView',
      '10': 'view'
    },
    {'1': 'page_size', '3': 3, '4': 1, '5': 13, '10': 'pageSize'},
    {'1': 'page_token', '3': 4, '4': 1, '5': 9, '10': 'pageToken'},
  ],
};

/// Descriptor for `ListSharedFolderGrantsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listSharedFolderGrantsRequestDescriptor = $convert.base64Decode(
    'Ch1MaXN0U2hhcmVkRm9sZGVyR3JhbnRzUmVxdWVzdBIvCgdwcm9maWxlGAEgASgLMhUuY2xpZW'
    '50LnYwLlByb2ZpbGVSZWZSB3Byb2ZpbGUSLwoEdmlldxgCIAEoDjIbLmNsaWVudC52MC5TaGFy'
    'ZWRGb2xkZXJWaWV3UgR2aWV3EhsKCXBhZ2Vfc2l6ZRgDIAEoDVIIcGFnZVNpemUSHQoKcGFnZV'
    '90b2tlbhgEIAEoCVIJcGFnZVRva2Vu');

@$core.Deprecated('Use listSharedFolderGrantsResponseDescriptor instead')
const ListSharedFolderGrantsResponse$json = {
  '1': 'ListSharedFolderGrantsResponse',
  '2': [
    {
      '1': 'grants',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.client.v0.SharedFolderGrant',
      '10': 'grants'
    },
    {'1': 'next_page_token', '3': 2, '4': 1, '5': 9, '10': 'nextPageToken'},
  ],
};

/// Descriptor for `ListSharedFolderGrantsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listSharedFolderGrantsResponseDescriptor =
    $convert.base64Decode(
        'Ch5MaXN0U2hhcmVkRm9sZGVyR3JhbnRzUmVzcG9uc2USNAoGZ3JhbnRzGAEgAygLMhwuY2xpZW'
        '50LnYwLlNoYXJlZEZvbGRlckdyYW50UgZncmFudHMSJgoPbmV4dF9wYWdlX3Rva2VuGAIgASgJ'
        'Ug1uZXh0UGFnZVRva2Vu');

@$core.Deprecated('Use sharedFolderPathDescriptor instead')
const SharedFolderPath$json = {
  '1': 'SharedFolderPath',
  '2': [
    {'1': 'components', '3': 1, '4': 3, '5': 9, '10': 'components'},
  ],
};

/// Descriptor for `SharedFolderPath`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sharedFolderPathDescriptor = $convert.base64Decode(
    'ChBTaGFyZWRGb2xkZXJQYXRoEh4KCmNvbXBvbmVudHMYASADKAlSCmNvbXBvbmVudHM=');

@$core.Deprecated('Use sharedFolderEntryDescriptor instead')
const SharedFolderEntry$json = {
  '1': 'SharedFolderEntry',
  '2': [
    {'1': 'name', '3': 1, '4': 1, '5': 9, '10': 'name'},
    {'1': 'directory', '3': 2, '4': 1, '5': 8, '10': 'directory'},
    {'1': 'size_bytes', '3': 3, '4': 1, '5': 4, '10': 'sizeBytes'},
  ],
};

/// Descriptor for `SharedFolderEntry`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sharedFolderEntryDescriptor = $convert.base64Decode(
    'ChFTaGFyZWRGb2xkZXJFbnRyeRISCgRuYW1lGAEgASgJUgRuYW1lEhwKCWRpcmVjdG9yeRgCIA'
    'EoCFIJZGlyZWN0b3J5Eh0KCnNpemVfYnl0ZXMYAyABKARSCXNpemVCeXRlcw==');

@$core.Deprecated('Use listSharedFolderEntriesRequestDescriptor instead')
const ListSharedFolderEntriesRequest$json = {
  '1': 'ListSharedFolderEntriesRequest',
  '2': [
    {
      '1': 'profile',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ProfileRef',
      '10': 'profile'
    },
    {'1': 'grant_id', '3': 2, '4': 1, '5': 9, '10': 'grantId'},
    {'1': 'grant_revision', '3': 3, '4': 1, '5': 4, '10': 'grantRevision'},
    {
      '1': 'directory',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.client.v0.SharedFolderPath',
      '10': 'directory'
    },
    {'1': 'page_size', '3': 5, '4': 1, '5': 13, '10': 'pageSize'},
    {'1': 'page_token', '3': 6, '4': 1, '5': 9, '10': 'pageToken'},
  ],
};

/// Descriptor for `ListSharedFolderEntriesRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listSharedFolderEntriesRequestDescriptor = $convert.base64Decode(
    'Ch5MaXN0U2hhcmVkRm9sZGVyRW50cmllc1JlcXVlc3QSLwoHcHJvZmlsZRgBIAEoCzIVLmNsaW'
    'VudC52MC5Qcm9maWxlUmVmUgdwcm9maWxlEhkKCGdyYW50X2lkGAIgASgJUgdncmFudElkEiUK'
    'DmdyYW50X3JldmlzaW9uGAMgASgEUg1ncmFudFJldmlzaW9uEjkKCWRpcmVjdG9yeRgEIAEoCz'
    'IbLmNsaWVudC52MC5TaGFyZWRGb2xkZXJQYXRoUglkaXJlY3RvcnkSGwoJcGFnZV9zaXplGAUg'
    'ASgNUghwYWdlU2l6ZRIdCgpwYWdlX3Rva2VuGAYgASgJUglwYWdlVG9rZW4=');

@$core.Deprecated('Use listSharedFolderEntriesResponseDescriptor instead')
const ListSharedFolderEntriesResponse$json = {
  '1': 'ListSharedFolderEntriesResponse',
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

/// Descriptor for `ListSharedFolderEntriesResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listSharedFolderEntriesResponseDescriptor =
    $convert.base64Decode(
        'Ch9MaXN0U2hhcmVkRm9sZGVyRW50cmllc1Jlc3BvbnNlEjYKB2VudHJpZXMYASADKAsyHC5jbG'
        'llbnQudjAuU2hhcmVkRm9sZGVyRW50cnlSB2VudHJpZXMSJgoPbmV4dF9wYWdlX3Rva2VuGAIg'
        'ASgJUg1uZXh0UGFnZVRva2Vu');

@$core.Deprecated('Use readSharedFileDescriptor instead')
const ReadSharedFile$json = {
  '1': 'ReadSharedFile',
  '2': [
    {
      '1': 'local_destination',
      '3': 1,
      '4': 1,
      '5': 9,
      '10': 'localDestination'
    },
  ],
};

/// Descriptor for `ReadSharedFile`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List readSharedFileDescriptor = $convert.base64Decode(
    'Cg5SZWFkU2hhcmVkRmlsZRIrChFsb2NhbF9kZXN0aW5hdGlvbhgBIAEoCVIQbG9jYWxEZXN0aW'
    '5hdGlvbg==');

@$core.Deprecated('Use writeSharedFileDescriptor instead')
const WriteSharedFile$json = {
  '1': 'WriteSharedFile',
  '2': [
    {'1': 'local_source', '3': 1, '4': 1, '5': 9, '10': 'localSource'},
    {'1': 'replace', '3': 2, '4': 1, '5': 8, '10': 'replace'},
  ],
};

/// Descriptor for `WriteSharedFile`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List writeSharedFileDescriptor = $convert.base64Decode(
    'Cg9Xcml0ZVNoYXJlZEZpbGUSIQoMbG9jYWxfc291cmNlGAEgASgJUgtsb2NhbFNvdXJjZRIYCg'
    'dyZXBsYWNlGAIgASgIUgdyZXBsYWNl');

@$core.Deprecated('Use renameSharedFileDescriptor instead')
const RenameSharedFile$json = {
  '1': 'RenameSharedFile',
  '2': [
    {
      '1': 'destination',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.SharedFolderPath',
      '10': 'destination'
    },
  ],
};

/// Descriptor for `RenameSharedFile`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List renameSharedFileDescriptor = $convert.base64Decode(
    'ChBSZW5hbWVTaGFyZWRGaWxlEj0KC2Rlc3RpbmF0aW9uGAEgASgLMhsuY2xpZW50LnYwLlNoYX'
    'JlZEZvbGRlclBhdGhSC2Rlc3RpbmF0aW9u');

@$core.Deprecated('Use deleteSharedFileDescriptor instead')
const DeleteSharedFile$json = {
  '1': 'DeleteSharedFile',
};

/// Descriptor for `DeleteSharedFile`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteSharedFileDescriptor =
    $convert.base64Decode('ChBEZWxldGVTaGFyZWRGaWxl');

@$core.Deprecated('Use startSharedFileOperationRequestDescriptor instead')
const StartSharedFileOperationRequest$json = {
  '1': 'StartSharedFileOperationRequest',
  '2': [
    {
      '1': 'profile',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ProfileRef',
      '10': 'profile'
    },
    {
      '1': 'mutation',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.client.v0.MutationContext',
      '10': 'mutation'
    },
    {'1': 'operation_id', '3': 3, '4': 1, '5': 9, '10': 'operationId'},
    {'1': 'grant_id', '3': 4, '4': 1, '5': 9, '10': 'grantId'},
    {'1': 'grant_revision', '3': 5, '4': 1, '5': 4, '10': 'grantRevision'},
    {
      '1': 'path',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.client.v0.SharedFolderPath',
      '10': 'path'
    },
    {
      '1': 'read',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ReadSharedFile',
      '9': 0,
      '10': 'read'
    },
    {
      '1': 'write',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.client.v0.WriteSharedFile',
      '9': 0,
      '10': 'write'
    },
    {
      '1': 'rename',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.client.v0.RenameSharedFile',
      '9': 0,
      '10': 'rename'
    },
    {
      '1': 'delete',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.client.v0.DeleteSharedFile',
      '9': 0,
      '10': 'delete'
    },
  ],
  '8': [
    {'1': 'action'},
  ],
};

/// Descriptor for `StartSharedFileOperationRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List startSharedFileOperationRequestDescriptor = $convert.base64Decode(
    'Ch9TdGFydFNoYXJlZEZpbGVPcGVyYXRpb25SZXF1ZXN0Ei8KB3Byb2ZpbGUYASABKAsyFS5jbG'
    'llbnQudjAuUHJvZmlsZVJlZlIHcHJvZmlsZRI2CghtdXRhdGlvbhgCIAEoCzIaLmNsaWVudC52'
    'MC5NdXRhdGlvbkNvbnRleHRSCG11dGF0aW9uEiEKDG9wZXJhdGlvbl9pZBgDIAEoCVILb3Blcm'
    'F0aW9uSWQSGQoIZ3JhbnRfaWQYBCABKAlSB2dyYW50SWQSJQoOZ3JhbnRfcmV2aXNpb24YBSAB'
    'KARSDWdyYW50UmV2aXNpb24SLwoEcGF0aBgGIAEoCzIbLmNsaWVudC52MC5TaGFyZWRGb2xkZX'
    'JQYXRoUgRwYXRoEi8KBHJlYWQYByABKAsyGS5jbGllbnQudjAuUmVhZFNoYXJlZEZpbGVIAFIE'
    'cmVhZBIyCgV3cml0ZRgIIAEoCzIaLmNsaWVudC52MC5Xcml0ZVNoYXJlZEZpbGVIAFIFd3JpdG'
    'USNQoGcmVuYW1lGAkgASgLMhsuY2xpZW50LnYwLlJlbmFtZVNoYXJlZEZpbGVIAFIGcmVuYW1l'
    'EjUKBmRlbGV0ZRgKIAEoCzIbLmNsaWVudC52MC5EZWxldGVTaGFyZWRGaWxlSABSBmRlbGV0ZU'
    'IICgZhY3Rpb24=');

@$core.Deprecated('Use sharedFileResultDescriptor instead')
const SharedFileResult$json = {
  '1': 'SharedFileResult',
  '2': [
    {'1': 'operation_id', '3': 1, '4': 1, '5': 9, '10': 'operationId'},
    {'1': 'completed', '3': 2, '4': 1, '5': 8, '10': 'completed'},
    {
      '1': 'outcome_confirmed',
      '3': 3,
      '4': 1,
      '5': 8,
      '10': 'outcomeConfirmed'
    },
    {
      '1': 'error_code',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.client.v0.ErrorCode',
      '10': 'errorCode'
    },
  ],
};

/// Descriptor for `SharedFileResult`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sharedFileResultDescriptor = $convert.base64Decode(
    'ChBTaGFyZWRGaWxlUmVzdWx0EiEKDG9wZXJhdGlvbl9pZBgBIAEoCVILb3BlcmF0aW9uSWQSHA'
    'oJY29tcGxldGVkGAIgASgIUgljb21wbGV0ZWQSKwoRb3V0Y29tZV9jb25maXJtZWQYAyABKAhS'
    'EG91dGNvbWVDb25maXJtZWQSMwoKZXJyb3JfY29kZRgEIAEoDjIULmNsaWVudC52MC5FcnJvck'
    'NvZGVSCWVycm9yQ29kZQ==');

@$core.Deprecated('Use startSharedFileOperationResponseDescriptor instead')
const StartSharedFileOperationResponse$json = {
  '1': 'StartSharedFileOperationResponse',
  '2': [
    {
      '1': 'result',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.SharedFileResult',
      '10': 'result'
    },
  ],
};

/// Descriptor for `StartSharedFileOperationResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List startSharedFileOperationResponseDescriptor =
    $convert.base64Decode(
        'CiBTdGFydFNoYXJlZEZpbGVPcGVyYXRpb25SZXNwb25zZRIzCgZyZXN1bHQYASABKAsyGy5jbG'
        'llbnQudjAuU2hhcmVkRmlsZVJlc3VsdFIGcmVzdWx0');

@$core.Deprecated('Use getSharedFileResultRequestDescriptor instead')
const GetSharedFileResultRequest$json = {
  '1': 'GetSharedFileResultRequest',
  '2': [
    {
      '1': 'profile',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ProfileRef',
      '10': 'profile'
    },
    {'1': 'operation_id', '3': 2, '4': 1, '5': 9, '10': 'operationId'},
  ],
};

/// Descriptor for `GetSharedFileResultRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getSharedFileResultRequestDescriptor =
    $convert.base64Decode(
        'ChpHZXRTaGFyZWRGaWxlUmVzdWx0UmVxdWVzdBIvCgdwcm9maWxlGAEgASgLMhUuY2xpZW50Ln'
        'YwLlByb2ZpbGVSZWZSB3Byb2ZpbGUSIQoMb3BlcmF0aW9uX2lkGAIgASgJUgtvcGVyYXRpb25J'
        'ZA==');

@$core.Deprecated('Use getSharedFileResultResponseDescriptor instead')
const GetSharedFileResultResponse$json = {
  '1': 'GetSharedFileResultResponse',
  '2': [
    {
      '1': 'result',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.SharedFileResult',
      '10': 'result'
    },
  ],
};

/// Descriptor for `GetSharedFileResultResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getSharedFileResultResponseDescriptor =
    $convert.base64Decode(
        'ChtHZXRTaGFyZWRGaWxlUmVzdWx0UmVzcG9uc2USMwoGcmVzdWx0GAEgASgLMhsuY2xpZW50Ln'
        'YwLlNoYXJlZEZpbGVSZXN1bHRSBnJlc3VsdA==');

// This is a generated file - do not edit.
//
// Generated from client/v0/remote_access.proto.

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

@$core.Deprecated('Use remoteAccessProtocolDescriptor instead')
const RemoteAccessProtocol$json = {
  '1': 'RemoteAccessProtocol',
  '2': [
    {'1': 'REMOTE_ACCESS_PROTOCOL_UNSPECIFIED', '2': 0},
    {'1': 'REMOTE_ACCESS_PROTOCOL_SSH', '2': 1},
    {'1': 'REMOTE_ACCESS_PROTOCOL_RDP', '2': 2},
    {'1': 'REMOTE_ACCESS_PROTOCOL_VNC_VIEW', '2': 3},
    {'1': 'REMOTE_ACCESS_PROTOCOL_VNC_CONTROL', '2': 4},
  ],
};

/// Descriptor for `RemoteAccessProtocol`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List remoteAccessProtocolDescriptor = $convert.base64Decode(
    'ChRSZW1vdGVBY2Nlc3NQcm90b2NvbBImCiJSRU1PVEVfQUNDRVNTX1BST1RPQ09MX1VOU1BFQ0'
    'lGSUVEEAASHgoaUkVNT1RFX0FDQ0VTU19QUk9UT0NPTF9TU0gQARIeChpSRU1PVEVfQUNDRVNT'
    'X1BST1RPQ09MX1JEUBACEiMKH1JFTU9URV9BQ0NFU1NfUFJPVE9DT0xfVk5DX1ZJRVcQAxImCi'
    'JSRU1PVEVfQUNDRVNTX1BST1RPQ09MX1ZOQ19DT05UUk9MEAQ=');

@$core.Deprecated('Use remoteAccessPhaseDescriptor instead')
const RemoteAccessPhase$json = {
  '1': 'RemoteAccessPhase',
  '2': [
    {'1': 'REMOTE_ACCESS_PHASE_UNSPECIFIED', '2': 0},
    {'1': 'REMOTE_ACCESS_PHASE_AWAITING_STEP_UP', '2': 1},
    {'1': 'REMOTE_ACCESS_PHASE_AUTHORIZED', '2': 2},
    {'1': 'REMOTE_ACCESS_PHASE_TARGET_LOGIN', '2': 3},
    {'1': 'REMOTE_ACCESS_PHASE_ACTIVE', '2': 4},
    {'1': 'REMOTE_ACCESS_PHASE_CLOSING', '2': 5},
    {'1': 'REMOTE_ACCESS_PHASE_STOPPED', '2': 6},
    {'1': 'REMOTE_ACCESS_PHASE_DENIED', '2': 7},
    {'1': 'REMOTE_ACCESS_PHASE_AWAITING_CONSENT', '2': 8},
    {'1': 'REMOTE_ACCESS_PHASE_AWAITING_START', '2': 9},
  ],
};

/// Descriptor for `RemoteAccessPhase`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List remoteAccessPhaseDescriptor = $convert.base64Decode(
    'ChFSZW1vdGVBY2Nlc3NQaGFzZRIjCh9SRU1PVEVfQUNDRVNTX1BIQVNFX1VOU1BFQ0lGSUVEEA'
    'ASKAokUkVNT1RFX0FDQ0VTU19QSEFTRV9BV0FJVElOR19TVEVQX1VQEAESIgoeUkVNT1RFX0FD'
    'Q0VTU19QSEFTRV9BVVRIT1JJWkVEEAISJAogUkVNT1RFX0FDQ0VTU19QSEFTRV9UQVJHRVRfTE'
    '9HSU4QAxIeChpSRU1PVEVfQUNDRVNTX1BIQVNFX0FDVElWRRAEEh8KG1JFTU9URV9BQ0NFU1Nf'
    'UEhBU0VfQ0xPU0lORxAFEh8KG1JFTU9URV9BQ0NFU1NfUEhBU0VfU1RPUFBFRBAGEh4KGlJFTU'
    '9URV9BQ0NFU1NfUEhBU0VfREVOSUVEEAcSKAokUkVNT1RFX0FDQ0VTU19QSEFTRV9BV0FJVElO'
    'R19DT05TRU5UEAgSJgoiUkVNT1RFX0FDQ0VTU19QSEFTRV9BV0FJVElOR19TVEFSVBAJ');

@$core.Deprecated('Use remoteAccessReasonDescriptor instead')
const RemoteAccessReason$json = {
  '1': 'RemoteAccessReason',
  '2': [
    {'1': 'REMOTE_ACCESS_REASON_UNSPECIFIED', '2': 0},
    {'1': 'REMOTE_ACCESS_REASON_OPERATOR_CLOSED', '2': 1},
    {'1': 'REMOTE_ACCESS_REASON_EXPIRED', '2': 2},
    {'1': 'REMOTE_ACCESS_REASON_ACCESS_REVOKED', '2': 3},
    {'1': 'REMOTE_ACCESS_REASON_STEP_UP_FAILED', '2': 4},
    {'1': 'REMOTE_ACCESS_REASON_SERVICE_UNAVAILABLE', '2': 5},
    {'1': 'REMOTE_ACCESS_REASON_TARGET_AUTH_FAILED', '2': 6},
    {'1': 'REMOTE_ACCESS_REASON_TARGET_IDENTITY_REJECTED', '2': 7},
    {'1': 'REMOTE_ACCESS_REASON_UI_LOST', '2': 8},
    {'1': 'REMOTE_ACCESS_REASON_AUTHORITY_UNAVAILABLE', '2': 9},
    {'1': 'REMOTE_ACCESS_REASON_SIGNED_OUT', '2': 10},
    {'1': 'REMOTE_ACCESS_REASON_CANCELLED', '2': 11},
    {'1': 'REMOTE_ACCESS_REASON_ACCESS_DENIED', '2': 12},
  ],
};

/// Descriptor for `RemoteAccessReason`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List remoteAccessReasonDescriptor = $convert.base64Decode(
    'ChJSZW1vdGVBY2Nlc3NSZWFzb24SJAogUkVNT1RFX0FDQ0VTU19SRUFTT05fVU5TUEVDSUZJRU'
    'QQABIoCiRSRU1PVEVfQUNDRVNTX1JFQVNPTl9PUEVSQVRPUl9DTE9TRUQQARIgChxSRU1PVEVf'
    'QUNDRVNTX1JFQVNPTl9FWFBJUkVEEAISJwojUkVNT1RFX0FDQ0VTU19SRUFTT05fQUNDRVNTX1'
    'JFVk9LRUQQAxInCiNSRU1PVEVfQUNDRVNTX1JFQVNPTl9TVEVQX1VQX0ZBSUxFRBAEEiwKKFJF'
    'TU9URV9BQ0NFU1NfUkVBU09OX1NFUlZJQ0VfVU5BVkFJTEFCTEUQBRIrCidSRU1PVEVfQUNDRV'
    'NTX1JFQVNPTl9UQVJHRVRfQVVUSF9GQUlMRUQQBhIxCi1SRU1PVEVfQUNDRVNTX1JFQVNPTl9U'
    'QVJHRVRfSURFTlRJVFlfUkVKRUNURUQQBxIgChxSRU1PVEVfQUNDRVNTX1JFQVNPTl9VSV9MT1'
    'NUEAgSLgoqUkVNT1RFX0FDQ0VTU19SRUFTT05fQVVUSE9SSVRZX1VOQVZBSUxBQkxFEAkSIwof'
    'UkVNT1RFX0FDQ0VTU19SRUFTT05fU0lHTkVEX09VVBAKEiIKHlJFTU9URV9BQ0NFU1NfUkVBU0'
    '9OX0NBTkNFTExFRBALEiYKIlJFTU9URV9BQ0NFU1NfUkVBU09OX0FDQ0VTU19ERU5JRUQQDA==');

@$core.Deprecated('Use remoteAccessLoginResultDescriptor instead')
const RemoteAccessLoginResult$json = {
  '1': 'RemoteAccessLoginResult',
  '2': [
    {'1': 'REMOTE_ACCESS_LOGIN_RESULT_UNSPECIFIED', '2': 0},
    {'1': 'REMOTE_ACCESS_LOGIN_RESULT_AUTHENTICATED', '2': 1},
    {'1': 'REMOTE_ACCESS_LOGIN_RESULT_TARGET_AUTH_FAILED', '2': 2},
    {'1': 'REMOTE_ACCESS_LOGIN_RESULT_TARGET_IDENTITY_REJECTED', '2': 3},
    {'1': 'REMOTE_ACCESS_LOGIN_RESULT_SERVICE_UNAVAILABLE', '2': 4},
  ],
};

/// Descriptor for `RemoteAccessLoginResult`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List remoteAccessLoginResultDescriptor = $convert.base64Decode(
    'ChdSZW1vdGVBY2Nlc3NMb2dpblJlc3VsdBIqCiZSRU1PVEVfQUNDRVNTX0xPR0lOX1JFU1VMVF'
    '9VTlNQRUNJRklFRBAAEiwKKFJFTU9URV9BQ0NFU1NfTE9HSU5fUkVTVUxUX0FVVEhFTlRJQ0FU'
    'RUQQARIxCi1SRU1PVEVfQUNDRVNTX0xPR0lOX1JFU1VMVF9UQVJHRVRfQVVUSF9GQUlMRUQQAh'
    'I3CjNSRU1PVEVfQUNDRVNTX0xPR0lOX1JFU1VMVF9UQVJHRVRfSURFTlRJVFlfUkVKRUNURUQQ'
    'AxIyCi5SRU1PVEVfQUNDRVNTX0xPR0lOX1JFU1VMVF9TRVJWSUNFX1VOQVZBSUxBQkxFEAQ=');

@$core.Deprecated('Use remoteAccessTargetDescriptor instead')
const RemoteAccessTarget$json = {
  '1': 'RemoteAccessTarget',
  '2': [
    {'1': 'account_id', '3': 1, '4': 1, '5': 9, '10': 'accountId'},
    {'1': 'network_id', '3': 2, '4': 1, '5': 9, '10': 'networkId'},
    {'1': 'node_id', '3': 3, '4': 1, '5': 9, '10': 'nodeId'},
    {
      '1': 'protocol',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.client.v0.RemoteAccessProtocol',
      '10': 'protocol'
    },
    {'1': 'port', '3': 5, '4': 1, '5': 13, '10': 'port'},
  ],
};

/// Descriptor for `RemoteAccessTarget`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List remoteAccessTargetDescriptor = $convert.base64Decode(
    'ChJSZW1vdGVBY2Nlc3NUYXJnZXQSHQoKYWNjb3VudF9pZBgBIAEoCVIJYWNjb3VudElkEh0KCm'
    '5ldHdvcmtfaWQYAiABKAlSCW5ldHdvcmtJZBIXCgdub2RlX2lkGAMgASgJUgZub2RlSWQSOwoI'
    'cHJvdG9jb2wYBCABKA4yHy5jbGllbnQudjAuUmVtb3RlQWNjZXNzUHJvdG9jb2xSCHByb3RvY2'
    '9sEhIKBHBvcnQYBSABKA1SBHBvcnQ=');

@$core.Deprecated('Use remoteAccessViewDescriptor instead')
const RemoteAccessView$json = {
  '1': 'RemoteAccessView',
  '2': [
    {
      '1': 'profile',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ProfileRef',
      '10': 'profile'
    },
    {'1': 'attempt_id', '3': 2, '4': 1, '5': 9, '10': 'attemptId'},
    {'1': 'view_secret', '3': 3, '4': 1, '5': 12, '10': 'viewSecret'},
  ],
};

/// Descriptor for `RemoteAccessView`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List remoteAccessViewDescriptor = $convert.base64Decode(
    'ChBSZW1vdGVBY2Nlc3NWaWV3Ei8KB3Byb2ZpbGUYASABKAsyFS5jbGllbnQudjAuUHJvZmlsZV'
    'JlZlIHcHJvZmlsZRIdCgphdHRlbXB0X2lkGAIgASgJUglhdHRlbXB0SWQSHwoLdmlld19zZWNy'
    'ZXQYAyABKAxSCnZpZXdTZWNyZXQ=');

@$core.Deprecated('Use remoteAccessSnapshotDescriptor instead')
const RemoteAccessSnapshot$json = {
  '1': 'RemoteAccessSnapshot',
  '2': [
    {'1': 'attempt_id', '3': 1, '4': 1, '5': 9, '10': 'attemptId'},
    {'1': 'session_id', '3': 2, '4': 1, '5': 9, '10': 'sessionId'},
    {
      '1': 'target',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.client.v0.RemoteAccessTarget',
      '10': 'target'
    },
    {
      '1': 'target_server_name',
      '3': 4,
      '4': 1,
      '5': 9,
      '10': 'targetServerName'
    },
    {
      '1': 'phase',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.client.v0.RemoteAccessPhase',
      '10': 'phase'
    },
    {
      '1': 'reason',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.client.v0.RemoteAccessReason',
      '10': 'reason'
    },
    {
      '1': 'challenge_expires_at',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'challengeExpiresAt'
    },
    {
      '1': 'access_until',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'accessUntil'
    },
    {
      '1': 'close_accepted_at',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'closeAcceptedAt'
    },
    {
      '1': 'stop_confirmed_at',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'stopConfirmedAt'
    },
  ],
};

/// Descriptor for `RemoteAccessSnapshot`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List remoteAccessSnapshotDescriptor = $convert.base64Decode(
    'ChRSZW1vdGVBY2Nlc3NTbmFwc2hvdBIdCgphdHRlbXB0X2lkGAEgASgJUglhdHRlbXB0SWQSHQ'
    'oKc2Vzc2lvbl9pZBgCIAEoCVIJc2Vzc2lvbklkEjUKBnRhcmdldBgDIAEoCzIdLmNsaWVudC52'
    'MC5SZW1vdGVBY2Nlc3NUYXJnZXRSBnRhcmdldBIsChJ0YXJnZXRfc2VydmVyX25hbWUYBCABKA'
    'lSEHRhcmdldFNlcnZlck5hbWUSMgoFcGhhc2UYBSABKA4yHC5jbGllbnQudjAuUmVtb3RlQWNj'
    'ZXNzUGhhc2VSBXBoYXNlEjUKBnJlYXNvbhgGIAEoDjIdLmNsaWVudC52MC5SZW1vdGVBY2Nlc3'
    'NSZWFzb25SBnJlYXNvbhJMChRjaGFsbGVuZ2VfZXhwaXJlc19hdBgHIAEoCzIaLmdvb2dsZS5w'
    'cm90b2J1Zi5UaW1lc3RhbXBSEmNoYWxsZW5nZUV4cGlyZXNBdBI9CgxhY2Nlc3NfdW50aWwYCC'
    'ABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUgthY2Nlc3NVbnRpbBJGChFjbG9zZV9h'
    'Y2NlcHRlZF9hdBgJIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSD2Nsb3NlQWNjZX'
    'B0ZWRBdBJGChFzdG9wX2NvbmZpcm1lZF9hdBgKIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1l'
    'c3RhbXBSD3N0b3BDb25maXJtZWRBdA==');

@$core.Deprecated('Use listRemoteAccessOptionsRequestDescriptor instead')
const ListRemoteAccessOptionsRequest$json = {
  '1': 'ListRemoteAccessOptionsRequest',
  '2': [
    {
      '1': 'profile',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ProfileRef',
      '10': 'profile'
    },
    {'1': 'target_node_id', '3': 2, '4': 1, '5': 9, '10': 'targetNodeId'},
    {'1': 'page_token', '3': 3, '4': 1, '5': 9, '10': 'pageToken'},
  ],
};

/// Descriptor for `ListRemoteAccessOptionsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listRemoteAccessOptionsRequestDescriptor =
    $convert.base64Decode(
        'Ch5MaXN0UmVtb3RlQWNjZXNzT3B0aW9uc1JlcXVlc3QSLwoHcHJvZmlsZRgBIAEoCzIVLmNsaW'
        'VudC52MC5Qcm9maWxlUmVmUgdwcm9maWxlEiQKDnRhcmdldF9ub2RlX2lkGAIgASgJUgx0YXJn'
        'ZXROb2RlSWQSHQoKcGFnZV90b2tlbhgDIAEoCVIJcGFnZVRva2Vu');

@$core.Deprecated('Use listRemoteAccessOptionsResponseDescriptor instead')
const ListRemoteAccessOptionsResponse$json = {
  '1': 'ListRemoteAccessOptionsResponse',
  '2': [
    {
      '1': 'options',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.client.v0.RemoteAccessTarget',
      '10': 'options'
    },
    {'1': 'next_page_token', '3': 2, '4': 1, '5': 9, '10': 'nextPageToken'},
  ],
};

/// Descriptor for `ListRemoteAccessOptionsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listRemoteAccessOptionsResponseDescriptor =
    $convert.base64Decode(
        'Ch9MaXN0UmVtb3RlQWNjZXNzT3B0aW9uc1Jlc3BvbnNlEjcKB29wdGlvbnMYASADKAsyHS5jbG'
        'llbnQudjAuUmVtb3RlQWNjZXNzVGFyZ2V0UgdvcHRpb25zEiYKD25leHRfcGFnZV90b2tlbhgC'
        'IAEoCVINbmV4dFBhZ2VUb2tlbg==');

@$core.Deprecated('Use prepareRemoteAccessRequestDescriptor instead')
const PrepareRemoteAccessRequest$json = {
  '1': 'PrepareRemoteAccessRequest',
  '2': [
    {
      '1': 'view',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.RemoteAccessView',
      '10': 'view'
    },
    {
      '1': 'mutation',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.client.v0.MutationContext',
      '10': 'mutation'
    },
    {
      '1': 'target',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.client.v0.RemoteAccessTarget',
      '10': 'target'
    },
    {
      '1': 'requested_access_until',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'requestedAccessUntil'
    },
  ],
};

/// Descriptor for `PrepareRemoteAccessRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List prepareRemoteAccessRequestDescriptor = $convert.base64Decode(
    'ChpQcmVwYXJlUmVtb3RlQWNjZXNzUmVxdWVzdBIvCgR2aWV3GAEgASgLMhsuY2xpZW50LnYwLl'
    'JlbW90ZUFjY2Vzc1ZpZXdSBHZpZXcSNgoIbXV0YXRpb24YAiABKAsyGi5jbGllbnQudjAuTXV0'
    'YXRpb25Db250ZXh0UghtdXRhdGlvbhI1CgZ0YXJnZXQYAyABKAsyHS5jbGllbnQudjAuUmVtb3'
    'RlQWNjZXNzVGFyZ2V0UgZ0YXJnZXQSUAoWcmVxdWVzdGVkX2FjY2Vzc191bnRpbBgEIAEoCzIa'
    'Lmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSFHJlcXVlc3RlZEFjY2Vzc1VudGls');

@$core.Deprecated('Use prepareRemoteAccessResponseDescriptor instead')
const PrepareRemoteAccessResponse$json = {
  '1': 'PrepareRemoteAccessResponse',
  '2': [
    {
      '1': 'attempt',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.RemoteAccessSnapshot',
      '10': 'attempt'
    },
  ],
};

/// Descriptor for `PrepareRemoteAccessResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List prepareRemoteAccessResponseDescriptor =
    $convert.base64Decode(
        'ChtQcmVwYXJlUmVtb3RlQWNjZXNzUmVzcG9uc2USOQoHYXR0ZW1wdBgBIAEoCzIfLmNsaWVudC'
        '52MC5SZW1vdGVBY2Nlc3NTbmFwc2hvdFIHYXR0ZW1wdA==');

@$core.Deprecated('Use submitRemoteAccessCodeRequestDescriptor instead')
const SubmitRemoteAccessCodeRequest$json = {
  '1': 'SubmitRemoteAccessCodeRequest',
  '2': [
    {
      '1': 'view',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.RemoteAccessView',
      '10': 'view'
    },
    {'1': 'totp_code', '3': 2, '4': 1, '5': 9, '10': 'totpCode'},
  ],
};

/// Descriptor for `SubmitRemoteAccessCodeRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List submitRemoteAccessCodeRequestDescriptor =
    $convert.base64Decode(
        'Ch1TdWJtaXRSZW1vdGVBY2Nlc3NDb2RlUmVxdWVzdBIvCgR2aWV3GAEgASgLMhsuY2xpZW50Ln'
        'YwLlJlbW90ZUFjY2Vzc1ZpZXdSBHZpZXcSGwoJdG90cF9jb2RlGAIgASgJUgh0b3RwQ29kZQ==');

@$core.Deprecated('Use submitRemoteAccessCodeResponseDescriptor instead')
const SubmitRemoteAccessCodeResponse$json = {
  '1': 'SubmitRemoteAccessCodeResponse',
};

/// Descriptor for `SubmitRemoteAccessCodeResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List submitRemoteAccessCodeResponseDescriptor =
    $convert.base64Decode('Ch5TdWJtaXRSZW1vdGVBY2Nlc3NDb2RlUmVzcG9uc2U=');

@$core.Deprecated('Use activateRemoteAccessRequestDescriptor instead')
const ActivateRemoteAccessRequest$json = {
  '1': 'ActivateRemoteAccessRequest',
  '2': [
    {
      '1': 'view',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.RemoteAccessView',
      '10': 'view'
    },
  ],
};

/// Descriptor for `ActivateRemoteAccessRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List activateRemoteAccessRequestDescriptor =
    $convert.base64Decode(
        'ChtBY3RpdmF0ZVJlbW90ZUFjY2Vzc1JlcXVlc3QSLwoEdmlldxgBIAEoCzIbLmNsaWVudC52MC'
        '5SZW1vdGVBY2Nlc3NWaWV3UgR2aWV3');

@$core.Deprecated('Use activateRemoteAccessResponseDescriptor instead')
const ActivateRemoteAccessResponse$json = {
  '1': 'ActivateRemoteAccessResponse',
  '2': [
    {
      '1': 'attempt',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.RemoteAccessSnapshot',
      '10': 'attempt'
    },
  ],
};

/// Descriptor for `ActivateRemoteAccessResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List activateRemoteAccessResponseDescriptor =
    $convert.base64Decode(
        'ChxBY3RpdmF0ZVJlbW90ZUFjY2Vzc1Jlc3BvbnNlEjkKB2F0dGVtcHQYASABKAsyHy5jbGllbn'
        'QudjAuUmVtb3RlQWNjZXNzU25hcHNob3RSB2F0dGVtcHQ=');

@$core.Deprecated('Use getRemoteAccessStateRequestDescriptor instead')
const GetRemoteAccessStateRequest$json = {
  '1': 'GetRemoteAccessStateRequest',
  '2': [
    {
      '1': 'view',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.RemoteAccessView',
      '10': 'view'
    },
  ],
};

/// Descriptor for `GetRemoteAccessStateRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getRemoteAccessStateRequestDescriptor =
    $convert.base64Decode(
        'ChtHZXRSZW1vdGVBY2Nlc3NTdGF0ZVJlcXVlc3QSLwoEdmlldxgBIAEoCzIbLmNsaWVudC52MC'
        '5SZW1vdGVBY2Nlc3NWaWV3UgR2aWV3');

@$core.Deprecated('Use getRemoteAccessStateResponseDescriptor instead')
const GetRemoteAccessStateResponse$json = {
  '1': 'GetRemoteAccessStateResponse',
  '2': [
    {
      '1': 'attempt',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.RemoteAccessSnapshot',
      '10': 'attempt'
    },
  ],
};

/// Descriptor for `GetRemoteAccessStateResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getRemoteAccessStateResponseDescriptor =
    $convert.base64Decode(
        'ChxHZXRSZW1vdGVBY2Nlc3NTdGF0ZVJlc3BvbnNlEjkKB2F0dGVtcHQYASABKAsyHy5jbGllbn'
        'QudjAuUmVtb3RlQWNjZXNzU25hcHNob3RSB2F0dGVtcHQ=');

@$core.Deprecated('Use closeRemoteAccessRequestDescriptor instead')
const CloseRemoteAccessRequest$json = {
  '1': 'CloseRemoteAccessRequest',
  '2': [
    {
      '1': 'view',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.RemoteAccessView',
      '10': 'view'
    },
  ],
};

/// Descriptor for `CloseRemoteAccessRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List closeRemoteAccessRequestDescriptor =
    $convert.base64Decode(
        'ChhDbG9zZVJlbW90ZUFjY2Vzc1JlcXVlc3QSLwoEdmlldxgBIAEoCzIbLmNsaWVudC52MC5SZW'
        '1vdGVBY2Nlc3NWaWV3UgR2aWV3');

@$core.Deprecated('Use closeRemoteAccessResponseDescriptor instead')
const CloseRemoteAccessResponse$json = {
  '1': 'CloseRemoteAccessResponse',
  '2': [
    {
      '1': 'attempt',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.RemoteAccessSnapshot',
      '10': 'attempt'
    },
  ],
};

/// Descriptor for `CloseRemoteAccessResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List closeRemoteAccessResponseDescriptor =
    $convert.base64Decode(
        'ChlDbG9zZVJlbW90ZUFjY2Vzc1Jlc3BvbnNlEjkKB2F0dGVtcHQYASABKAsyHy5jbGllbnQudj'
        'AuUmVtb3RlQWNjZXNzU25hcHNob3RSB2F0dGVtcHQ=');

@$core.Deprecated('Use openRemoteAccessStreamRequestDescriptor instead')
const OpenRemoteAccessStreamRequest$json = {
  '1': 'OpenRemoteAccessStreamRequest',
  '2': [
    {
      '1': 'attach',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.RemoteAccessView',
      '9': 0,
      '10': 'attach'
    },
    {'1': 'data', '3': 2, '4': 1, '5': 12, '9': 0, '10': 'data'},
    {
      '1': 'presence_reply',
      '3': 3,
      '4': 1,
      '5': 12,
      '9': 0,
      '10': 'presenceReply'
    },
    {
      '1': 'login_result',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.client.v0.RemoteAccessLoginResult',
      '9': 0,
      '10': 'loginResult'
    },
  ],
  '8': [
    {'1': 'frame'},
  ],
};

/// Descriptor for `OpenRemoteAccessStreamRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List openRemoteAccessStreamRequestDescriptor = $convert.base64Decode(
    'Ch1PcGVuUmVtb3RlQWNjZXNzU3RyZWFtUmVxdWVzdBI1CgZhdHRhY2gYASABKAsyGy5jbGllbn'
    'QudjAuUmVtb3RlQWNjZXNzVmlld0gAUgZhdHRhY2gSFAoEZGF0YRgCIAEoDEgAUgRkYXRhEicK'
    'DnByZXNlbmNlX3JlcGx5GAMgASgMSABSDXByZXNlbmNlUmVwbHkSRwoMbG9naW5fcmVzdWx0GA'
    'QgASgOMiIuY2xpZW50LnYwLlJlbW90ZUFjY2Vzc0xvZ2luUmVzdWx0SABSC2xvZ2luUmVzdWx0'
    'QgcKBWZyYW1l');

@$core.Deprecated('Use openRemoteAccessStreamResponseDescriptor instead')
const OpenRemoteAccessStreamResponse$json = {
  '1': 'OpenRemoteAccessStreamResponse',
  '2': [
    {
      '1': 'state',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.RemoteAccessSnapshot',
      '9': 0,
      '10': 'state'
    },
    {'1': 'data', '3': 2, '4': 1, '5': 12, '9': 0, '10': 'data'},
    {
      '1': 'presence_probe',
      '3': 3,
      '4': 1,
      '5': 12,
      '9': 0,
      '10': 'presenceProbe'
    },
  ],
  '8': [
    {'1': 'frame'},
  ],
};

/// Descriptor for `OpenRemoteAccessStreamResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List openRemoteAccessStreamResponseDescriptor =
    $convert.base64Decode(
        'Ch5PcGVuUmVtb3RlQWNjZXNzU3RyZWFtUmVzcG9uc2USNwoFc3RhdGUYASABKAsyHy5jbGllbn'
        'QudjAuUmVtb3RlQWNjZXNzU25hcHNob3RIAFIFc3RhdGUSFAoEZGF0YRgCIAEoDEgAUgRkYXRh'
        'EicKDnByZXNlbmNlX3Byb2JlGAMgASgMSABSDXByZXNlbmNlUHJvYmVCBwoFZnJhbWU=');

@$core.Deprecated('Use watchRemoteAssistanceRequestDescriptor instead')
const WatchRemoteAssistanceRequest$json = {
  '1': 'WatchRemoteAssistanceRequest',
  '2': [
    {
      '1': 'attach',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ProfileRef',
      '9': 0,
      '10': 'attach'
    },
    {
      '1': 'decision',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.client.v0.RemoteAssistanceDecision',
      '9': 0,
      '10': 'decision'
    },
    {'1': 'stop', '3': 3, '4': 1, '5': 8, '9': 0, '10': 'stop'},
    {'1': 'data', '3': 4, '4': 1, '5': 12, '9': 0, '10': 'data'},
    {
      '1': 'presence_reply',
      '3': 5,
      '4': 1,
      '5': 12,
      '9': 0,
      '10': 'presenceReply'
    },
  ],
  '8': [
    {'1': 'frame'},
  ],
};

/// Descriptor for `WatchRemoteAssistanceRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List watchRemoteAssistanceRequestDescriptor = $convert.base64Decode(
    'ChxXYXRjaFJlbW90ZUFzc2lzdGFuY2VSZXF1ZXN0Ei8KBmF0dGFjaBgBIAEoCzIVLmNsaWVudC'
    '52MC5Qcm9maWxlUmVmSABSBmF0dGFjaBJBCghkZWNpc2lvbhgCIAEoCzIjLmNsaWVudC52MC5S'
    'ZW1vdGVBc3Npc3RhbmNlRGVjaXNpb25IAFIIZGVjaXNpb24SFAoEc3RvcBgDIAEoCEgAUgRzdG'
    '9wEhQKBGRhdGEYBCABKAxIAFIEZGF0YRInCg5wcmVzZW5jZV9yZXBseRgFIAEoDEgAUg1wcmVz'
    'ZW5jZVJlcGx5QgcKBWZyYW1l');

@$core.Deprecated('Use remoteAssistanceInvitationDescriptor instead')
const RemoteAssistanceInvitation$json = {
  '1': 'RemoteAssistanceInvitation',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'operator_user_id', '3': 2, '4': 1, '5': 9, '10': 'operatorUserId'},
    {'1': 'source_node_id', '3': 3, '4': 1, '5': 9, '10': 'sourceNodeId'},
    {
      '1': 'protocol',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.client.v0.RemoteAccessProtocol',
      '10': 'protocol'
    },
    {
      '1': 'access_until',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'accessUntil'
    },
    {'1': 'challenge', '3': 6, '4': 1, '5': 12, '10': 'challenge'},
  ],
};

/// Descriptor for `RemoteAssistanceInvitation`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List remoteAssistanceInvitationDescriptor = $convert.base64Decode(
    'ChpSZW1vdGVBc3Npc3RhbmNlSW52aXRhdGlvbhIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW'
    '9uSWQSKAoQb3BlcmF0b3JfdXNlcl9pZBgCIAEoCVIOb3BlcmF0b3JVc2VySWQSJAoOc291cmNl'
    'X25vZGVfaWQYAyABKAlSDHNvdXJjZU5vZGVJZBI7Cghwcm90b2NvbBgEIAEoDjIfLmNsaWVudC'
    '52MC5SZW1vdGVBY2Nlc3NQcm90b2NvbFIIcHJvdG9jb2wSPQoMYWNjZXNzX3VudGlsGAUgASgL'
    'MhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFILYWNjZXNzVW50aWwSHAoJY2hhbGxlbmdlGA'
    'YgASgMUgljaGFsbGVuZ2U=');

@$core.Deprecated('Use remoteAssistanceDecisionDescriptor instead')
const RemoteAssistanceDecision$json = {
  '1': 'RemoteAssistanceDecision',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'challenge', '3': 2, '4': 1, '5': 12, '10': 'challenge'},
    {
      '1': 'accepted_protocol',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.client.v0.RemoteAccessProtocol',
      '10': 'acceptedProtocol'
    },
  ],
};

/// Descriptor for `RemoteAssistanceDecision`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List remoteAssistanceDecisionDescriptor = $convert.base64Decode(
    'ChhSZW1vdGVBc3Npc3RhbmNlRGVjaXNpb24SHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2lvbk'
    'lkEhwKCWNoYWxsZW5nZRgCIAEoDFIJY2hhbGxlbmdlEkwKEWFjY2VwdGVkX3Byb3RvY29sGAMg'
    'ASgOMh8uY2xpZW50LnYwLlJlbW90ZUFjY2Vzc1Byb3RvY29sUhBhY2NlcHRlZFByb3RvY29s');

@$core.Deprecated('Use watchRemoteAssistanceResponseDescriptor instead')
const WatchRemoteAssistanceResponse$json = {
  '1': 'WatchRemoteAssistanceResponse',
  '2': [
    {
      '1': 'invitation',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.RemoteAssistanceInvitation',
      '9': 0,
      '10': 'invitation'
    },
    {'1': 'active', '3': 2, '4': 1, '5': 8, '9': 0, '10': 'active'},
    {'1': 'data', '3': 3, '4': 1, '5': 12, '9': 0, '10': 'data'},
    {
      '1': 'presence_probe',
      '3': 4,
      '4': 1,
      '5': 12,
      '9': 0,
      '10': 'presenceProbe'
    },
  ],
  '8': [
    {'1': 'frame'},
  ],
};

/// Descriptor for `WatchRemoteAssistanceResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List watchRemoteAssistanceResponseDescriptor = $convert.base64Decode(
    'Ch1XYXRjaFJlbW90ZUFzc2lzdGFuY2VSZXNwb25zZRJHCgppbnZpdGF0aW9uGAEgASgLMiUuY2'
    'xpZW50LnYwLlJlbW90ZUFzc2lzdGFuY2VJbnZpdGF0aW9uSABSCmludml0YXRpb24SGAoGYWN0'
    'aXZlGAIgASgISABSBmFjdGl2ZRIUCgRkYXRhGAMgASgMSABSBGRhdGESJwoOcHJlc2VuY2VfcH'
    'JvYmUYBCABKAxIAFINcHJlc2VuY2VQcm9iZUIHCgVmcmFtZQ==');

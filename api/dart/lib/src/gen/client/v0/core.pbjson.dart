// This is a generated file - do not edit.
//
// Generated from client/v0/core.proto.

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

@$core.Deprecated('Use launchCallerDescriptor instead')
const LaunchCaller$json = {
  '1': 'LaunchCaller',
  '2': [
    {'1': 'LAUNCH_CALLER_UNSPECIFIED', '2': 0},
    {'1': 'LAUNCH_CALLER_SHELL', '2': 1},
    {'1': 'LAUNCH_CALLER_APPLICATION', '2': 2},
    {'1': 'LAUNCH_CALLER_PARTICIPANT', '2': 3},
    {'1': 'LAUNCH_CALLER_HANDLER', '2': 4},
  ],
};

/// Descriptor for `LaunchCaller`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List launchCallerDescriptor = $convert.base64Decode(
    'CgxMYXVuY2hDYWxsZXISHQoZTEFVTkNIX0NBTExFUl9VTlNQRUNJRklFRBAAEhcKE0xBVU5DSF'
    '9DQUxMRVJfU0hFTEwQARIdChlMQVVOQ0hfQ0FMTEVSX0FQUExJQ0FUSU9OEAISHQoZTEFVTkNI'
    'X0NBTExFUl9QQVJUSUNJUEFOVBADEhkKFUxBVU5DSF9DQUxMRVJfSEFORExFUhAE');

@$core.Deprecated('Use accessPhaseDescriptor instead')
const AccessPhase$json = {
  '1': 'AccessPhase',
  '2': [
    {'1': 'ACCESS_PHASE_UNSPECIFIED', '2': 0},
    {'1': 'ACCESS_PHASE_BOUND', '2': 1},
    {'1': 'ACCESS_PHASE_AWAITING_STEP_UP', '2': 2},
    {'1': 'ACCESS_PHASE_AWAITING_START', '2': 3},
    {'1': 'ACCESS_PHASE_AUTHORIZED', '2': 4},
    {'1': 'ACCESS_PHASE_CONNECTING', '2': 5},
    {'1': 'ACCESS_PHASE_OPEN', '2': 6},
    {'1': 'ACCESS_PHASE_CLOSING', '2': 7},
    {'1': 'ACCESS_PHASE_CLOSED', '2': 8},
  ],
};

/// Descriptor for `AccessPhase`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List accessPhaseDescriptor = $convert.base64Decode(
    'CgtBY2Nlc3NQaGFzZRIcChhBQ0NFU1NfUEhBU0VfVU5TUEVDSUZJRUQQABIWChJBQ0NFU1NfUE'
    'hBU0VfQk9VTkQQARIhCh1BQ0NFU1NfUEhBU0VfQVdBSVRJTkdfU1RFUF9VUBACEh8KG0FDQ0VT'
    'U19QSEFTRV9BV0FJVElOR19TVEFSVBADEhsKF0FDQ0VTU19QSEFTRV9BVVRIT1JJWkVEEAQSGw'
    'oXQUNDRVNTX1BIQVNFX0NPTk5FQ1RJTkcQBRIVChFBQ0NFU1NfUEhBU0VfT1BFThAGEhgKFEFD'
    'Q0VTU19QSEFTRV9DTE9TSU5HEAcSFwoTQUNDRVNTX1BIQVNFX0NMT1NFRBAI');

@$core.Deprecated('Use accessReasonDescriptor instead')
const AccessReason$json = {
  '1': 'AccessReason',
  '2': [
    {'1': 'ACCESS_REASON_UNSPECIFIED', '2': 0},
    {'1': 'ACCESS_REASON_DENIED', '2': 1},
    {'1': 'ACCESS_REASON_STALE_CONTEXT', '2': 2},
    {'1': 'ACCESS_REASON_EXPIRED', '2': 3},
    {'1': 'ACCESS_REASON_REVOKED', '2': 4},
    {'1': 'ACCESS_REASON_UNAVAILABLE', '2': 5},
    {'1': 'ACCESS_REASON_ALREADY_ATTACHED', '2': 6},
    {'1': 'ACCESS_REASON_CONFLICT', '2': 7},
    {'1': 'ACCESS_REASON_CANCELLED', '2': 8},
    {'1': 'ACCESS_REASON_OWNER_LOST', '2': 9},
  ],
};

/// Descriptor for `AccessReason`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List accessReasonDescriptor = $convert.base64Decode(
    'CgxBY2Nlc3NSZWFzb24SHQoZQUNDRVNTX1JFQVNPTl9VTlNQRUNJRklFRBAAEhgKFEFDQ0VTU1'
    '9SRUFTT05fREVOSUVEEAESHwobQUNDRVNTX1JFQVNPTl9TVEFMRV9DT05URVhUEAISGQoVQUND'
    'RVNTX1JFQVNPTl9FWFBJUkVEEAMSGQoVQUNDRVNTX1JFQVNPTl9SRVZPS0VEEAQSHQoZQUNDRV'
    'NTX1JFQVNPTl9VTkFWQUlMQUJMRRAFEiIKHkFDQ0VTU19SRUFTT05fQUxSRUFEWV9BVFRBQ0hF'
    'RBAGEhoKFkFDQ0VTU19SRUFTT05fQ09ORkxJQ1QQBxIbChdBQ0NFU1NfUkVBU09OX0NBTkNFTE'
    'xFRBAIEhwKGEFDQ0VTU19SRUFTT05fT1dORVJfTE9TVBAJ');

@$core.Deprecated('Use applicationOutcomeDescriptor instead')
const ApplicationOutcome$json = {
  '1': 'ApplicationOutcome',
  '2': [
    {'1': 'APPLICATION_OUTCOME_UNSPECIFIED', '2': 0},
    {'1': 'APPLICATION_OUTCOME_READY', '2': 1},
    {'1': 'APPLICATION_OUTCOME_AUTH_FAILED', '2': 2},
    {'1': 'APPLICATION_OUTCOME_IDENTITY_REJECTED', '2': 3},
    {'1': 'APPLICATION_OUTCOME_UNAVAILABLE', '2': 4},
  ],
};

/// Descriptor for `ApplicationOutcome`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List applicationOutcomeDescriptor = $convert.base64Decode(
    'ChJBcHBsaWNhdGlvbk91dGNvbWUSIwofQVBQTElDQVRJT05fT1VUQ09NRV9VTlNQRUNJRklFRB'
    'AAEh0KGUFQUExJQ0FUSU9OX09VVENPTUVfUkVBRFkQARIjCh9BUFBMSUNBVElPTl9PVVRDT01F'
    'X0FVVEhfRkFJTEVEEAISKQolQVBQTElDQVRJT05fT1VUQ09NRV9JREVOVElUWV9SRUpFQ1RFRB'
    'ADEiMKH0FQUExJQ0FUSU9OX09VVENPTUVfVU5BVkFJTEFCTEUQBA==');

@$core.Deprecated('Use resourceRefDescriptor instead')
const ResourceRef$json = {
  '1': 'ResourceRef',
  '2': [
    {'1': 'account_id', '3': 1, '4': 1, '5': 9, '10': 'accountId'},
    {'1': 'network_id', '3': 2, '4': 1, '5': 9, '10': 'networkId'},
    {'1': 'target_node_id', '3': 3, '4': 1, '5': 9, '10': 'targetNodeId'},
    {
      '1': 'target_registration_id',
      '3': 4,
      '4': 1,
      '5': 9,
      '10': 'targetRegistrationId'
    },
    {'1': 'resource_id', '3': 5, '4': 1, '5': 9, '10': 'resourceId'},
    {'1': 'revision', '3': 6, '4': 1, '5': 4, '10': 'revision'},
  ],
};

/// Descriptor for `ResourceRef`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List resourceRefDescriptor = $convert.base64Decode(
    'CgtSZXNvdXJjZVJlZhIdCgphY2NvdW50X2lkGAEgASgJUglhY2NvdW50SWQSHQoKbmV0d29ya1'
    '9pZBgCIAEoCVIJbmV0d29ya0lkEiQKDnRhcmdldF9ub2RlX2lkGAMgASgJUgx0YXJnZXROb2Rl'
    'SWQSNAoWdGFyZ2V0X3JlZ2lzdHJhdGlvbl9pZBgEIAEoCVIUdGFyZ2V0UmVnaXN0cmF0aW9uSW'
    'QSHwoLcmVzb3VyY2VfaWQYBSABKAlSCnJlc291cmNlSWQSGgoIcmV2aXNpb24YBiABKARSCHJl'
    'dmlzaW9u');

@$core.Deprecated('Use resourceOptionDescriptor instead')
const ResourceOption$json = {
  '1': 'ResourceOption',
  '2': [
    {
      '1': 'resource',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ResourceRef',
      '10': 'resource'
    },
    {'1': 'kind', '3': 2, '4': 1, '5': 9, '10': 'kind'},
    {'1': 'label', '3': 3, '4': 1, '5': 9, '10': 'label'},
    {
      '1': 'valid_until',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'validUntil'
    },
    {'1': 'variant_id', '3': 5, '4': 1, '5': 9, '10': 'variantId'},
  ],
};

/// Descriptor for `ResourceOption`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List resourceOptionDescriptor = $convert.base64Decode(
    'Cg5SZXNvdXJjZU9wdGlvbhIyCghyZXNvdXJjZRgBIAEoCzIWLmNsaWVudC52MC5SZXNvdXJjZV'
    'JlZlIIcmVzb3VyY2USEgoEa2luZBgCIAEoCVIEa2luZBIUCgVsYWJlbBgDIAEoCVIFbGFiZWwS'
    'OwoLdmFsaWRfdW50aWwYBCABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUgp2YWxpZF'
    'VudGlsEh0KCnZhcmlhbnRfaWQYBSABKAlSCXZhcmlhbnRJZA==');

@$core.Deprecated('Use listDeviceResourcesRequestDescriptor instead')
const ListDeviceResourcesRequest$json = {
  '1': 'ListDeviceResourcesRequest',
  '2': [
    {
      '1': 'profile',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ProfileRef',
      '10': 'profile'
    },
    {'1': 'network_id', '3': 2, '4': 1, '5': 9, '10': 'networkId'},
    {'1': 'target_node_id', '3': 3, '4': 1, '5': 9, '10': 'targetNodeId'},
    {'1': 'page_token', '3': 4, '4': 1, '5': 9, '10': 'pageToken'},
  ],
};

/// Descriptor for `ListDeviceResourcesRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listDeviceResourcesRequestDescriptor = $convert.base64Decode(
    'ChpMaXN0RGV2aWNlUmVzb3VyY2VzUmVxdWVzdBIvCgdwcm9maWxlGAEgASgLMhUuY2xpZW50Ln'
    'YwLlByb2ZpbGVSZWZSB3Byb2ZpbGUSHQoKbmV0d29ya19pZBgCIAEoCVIJbmV0d29ya0lkEiQK'
    'DnRhcmdldF9ub2RlX2lkGAMgASgJUgx0YXJnZXROb2RlSWQSHQoKcGFnZV90b2tlbhgEIAEoCV'
    'IJcGFnZVRva2Vu');

@$core.Deprecated('Use listDeviceResourcesResponseDescriptor instead')
const ListDeviceResourcesResponse$json = {
  '1': 'ListDeviceResourcesResponse',
  '2': [
    {
      '1': 'resources',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.client.v0.ResourceOption',
      '10': 'resources'
    },
    {'1': 'next_page_token', '3': 2, '4': 1, '5': 9, '10': 'nextPageToken'},
  ],
};

/// Descriptor for `ListDeviceResourcesResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listDeviceResourcesResponseDescriptor =
    $convert.base64Decode(
        'ChtMaXN0RGV2aWNlUmVzb3VyY2VzUmVzcG9uc2USNwoJcmVzb3VyY2VzGAEgAygLMhkuY2xpZW'
        '50LnYwLlJlc291cmNlT3B0aW9uUglyZXNvdXJjZXMSJgoPbmV4dF9wYWdlX3Rva2VuGAIgASgJ'
        'Ug1uZXh0UGFnZVRva2Vu');

@$core.Deprecated('Use bindLaunchRequestDescriptor instead')
const BindLaunchRequest$json = {
  '1': 'BindLaunchRequest',
  '2': [
    {
      '1': 'profile',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ProfileRef',
      '10': 'profile'
    },
    {'1': 'launch_id', '3': 2, '4': 1, '5': 9, '10': 'launchId'},
    {'1': 'process_ref', '3': 3, '4': 1, '5': 12, '10': 'processRef'},
    {'1': 'app_id', '3': 4, '4': 1, '5': 9, '10': 'appId'},
    {'1': 'package_version', '3': 5, '4': 1, '5': 9, '10': 'packageVersion'},
    {'1': 'action_id', '3': 6, '4': 1, '5': 9, '10': 'actionId'},
    {
      '1': 'resource',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ResourceRef',
      '10': 'resource'
    },
  ],
};

/// Descriptor for `BindLaunchRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List bindLaunchRequestDescriptor = $convert.base64Decode(
    'ChFCaW5kTGF1bmNoUmVxdWVzdBIvCgdwcm9maWxlGAEgASgLMhUuY2xpZW50LnYwLlByb2ZpbG'
    'VSZWZSB3Byb2ZpbGUSGwoJbGF1bmNoX2lkGAIgASgJUghsYXVuY2hJZBIfCgtwcm9jZXNzX3Jl'
    'ZhgDIAEoDFIKcHJvY2Vzc1JlZhIVCgZhcHBfaWQYBCABKAlSBWFwcElkEicKD3BhY2thZ2Vfdm'
    'Vyc2lvbhgFIAEoCVIOcGFja2FnZVZlcnNpb24SGwoJYWN0aW9uX2lkGAYgASgJUghhY3Rpb25J'
    'ZBIyCghyZXNvdXJjZRgHIAEoCzIWLmNsaWVudC52MC5SZXNvdXJjZVJlZlIIcmVzb3VyY2U=');

@$core.Deprecated('Use bindLaunchResponseDescriptor instead')
const BindLaunchResponse$json = {
  '1': 'BindLaunchResponse',
  '2': [
    {
      '1': 'snapshot',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.AccessSnapshot',
      '10': 'snapshot'
    },
  ],
};

/// Descriptor for `BindLaunchResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List bindLaunchResponseDescriptor = $convert.base64Decode(
    'ChJCaW5kTGF1bmNoUmVzcG9uc2USNQoIc25hcHNob3QYASABKAsyGS5jbGllbnQudjAuQWNjZX'
    'NzU25hcHNob3RSCHNuYXBzaG90');

@$core.Deprecated('Use accessSnapshotDescriptor instead')
const AccessSnapshot$json = {
  '1': 'AccessSnapshot',
  '2': [
    {'1': 'launch_id', '3': 1, '4': 1, '5': 9, '10': 'launchId'},
    {'1': 'attempt_id', '3': 2, '4': 1, '5': 9, '10': 'attemptId'},
    {'1': 'session_id', '3': 3, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'revision', '3': 4, '4': 1, '5': 4, '10': 'revision'},
    {
      '1': 'phase',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.client.v0.AccessPhase',
      '10': 'phase'
    },
    {
      '1': 'reason',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.client.v0.AccessReason',
      '10': 'reason'
    },
    {
      '1': 'confirm_until',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'confirmUntil'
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

/// Descriptor for `AccessSnapshot`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List accessSnapshotDescriptor = $convert.base64Decode(
    'Cg5BY2Nlc3NTbmFwc2hvdBIbCglsYXVuY2hfaWQYASABKAlSCGxhdW5jaElkEh0KCmF0dGVtcH'
    'RfaWQYAiABKAlSCWF0dGVtcHRJZBIdCgpzZXNzaW9uX2lkGAMgASgJUglzZXNzaW9uSWQSGgoI'
    'cmV2aXNpb24YBCABKARSCHJldmlzaW9uEiwKBXBoYXNlGAUgASgOMhYuY2xpZW50LnYwLkFjY2'
    'Vzc1BoYXNlUgVwaGFzZRIvCgZyZWFzb24YBiABKA4yFy5jbGllbnQudjAuQWNjZXNzUmVhc29u'
    'UgZyZWFzb24SPwoNY29uZmlybV91bnRpbBgHIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3'
    'RhbXBSDGNvbmZpcm1VbnRpbBI9CgxhY2Nlc3NfdW50aWwYCCABKAsyGi5nb29nbGUucHJvdG9i'
    'dWYuVGltZXN0YW1wUgthY2Nlc3NVbnRpbBJGChFjbG9zZV9hY2NlcHRlZF9hdBgJIAEoCzIaLm'
    'dvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSD2Nsb3NlQWNjZXB0ZWRBdBJGChFzdG9wX2NvbmZp'
    'cm1lZF9hdBgKIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSD3N0b3BDb25maXJtZW'
    'RBdA==');

@$core.Deprecated('Use prepareAccessRequestDescriptor instead')
const PrepareAccessRequest$json = {
  '1': 'PrepareAccessRequest',
  '2': [
    {'1': 'launch_id', '3': 1, '4': 1, '5': 9, '10': 'launchId'},
    {'1': 'request_id', '3': 2, '4': 1, '5': 9, '10': 'requestId'},
  ],
};

/// Descriptor for `PrepareAccessRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List prepareAccessRequestDescriptor = $convert.base64Decode(
    'ChRQcmVwYXJlQWNjZXNzUmVxdWVzdBIbCglsYXVuY2hfaWQYASABKAlSCGxhdW5jaElkEh0KCn'
    'JlcXVlc3RfaWQYAiABKAlSCXJlcXVlc3RJZA==');

@$core.Deprecated('Use prepareAccessResponseDescriptor instead')
const PrepareAccessResponse$json = {
  '1': 'PrepareAccessResponse',
  '2': [
    {
      '1': 'snapshot',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.AccessSnapshot',
      '10': 'snapshot'
    },
    {'1': 'attach_secret', '3': 2, '4': 1, '5': 12, '10': 'attachSecret'},
    {
      '1': 'selection',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ResourceOption',
      '10': 'selection'
    },
  ],
};

/// Descriptor for `PrepareAccessResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List prepareAccessResponseDescriptor = $convert.base64Decode(
    'ChVQcmVwYXJlQWNjZXNzUmVzcG9uc2USNQoIc25hcHNob3QYASABKAsyGS5jbGllbnQudjAuQW'
    'NjZXNzU25hcHNob3RSCHNuYXBzaG90EiMKDWF0dGFjaF9zZWNyZXQYAiABKAxSDGF0dGFjaFNl'
    'Y3JldBI3CglzZWxlY3Rpb24YAyABKAsyGS5jbGllbnQudjAuUmVzb3VyY2VPcHRpb25SCXNlbG'
    'VjdGlvbg==');

@$core.Deprecated('Use watchAccessRequestDescriptor instead')
const WatchAccessRequest$json = {
  '1': 'WatchAccessRequest',
  '2': [
    {'1': 'launch_id', '3': 1, '4': 1, '5': 9, '10': 'launchId'},
    {'1': 'after_revision', '3': 2, '4': 1, '5': 4, '10': 'afterRevision'},
  ],
};

/// Descriptor for `WatchAccessRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List watchAccessRequestDescriptor = $convert.base64Decode(
    'ChJXYXRjaEFjY2Vzc1JlcXVlc3QSGwoJbGF1bmNoX2lkGAEgASgJUghsYXVuY2hJZBIlCg5hZn'
    'Rlcl9yZXZpc2lvbhgCIAEoBFINYWZ0ZXJSZXZpc2lvbg==');

@$core.Deprecated('Use watchAccessResponseDescriptor instead')
const WatchAccessResponse$json = {
  '1': 'WatchAccessResponse',
  '2': [
    {
      '1': 'snapshot',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.AccessSnapshot',
      '10': 'snapshot'
    },
  ],
};

/// Descriptor for `WatchAccessResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List watchAccessResponseDescriptor = $convert.base64Decode(
    'ChNXYXRjaEFjY2Vzc1Jlc3BvbnNlEjUKCHNuYXBzaG90GAEgASgLMhkuY2xpZW50LnYwLkFjY2'
    'Vzc1NuYXBzaG90UghzbmFwc2hvdA==');

@$core.Deprecated('Use getConfirmationRequestDescriptor instead')
const GetConfirmationRequest$json = {
  '1': 'GetConfirmationRequest',
  '2': [
    {'1': 'attempt_id', '3': 1, '4': 1, '5': 9, '10': 'attemptId'},
  ],
};

/// Descriptor for `GetConfirmationRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getConfirmationRequestDescriptor =
    $convert.base64Decode(
        'ChZHZXRDb25maXJtYXRpb25SZXF1ZXN0Eh0KCmF0dGVtcHRfaWQYASABKAlSCWF0dGVtcHRJZA'
        '==');

@$core.Deprecated('Use getConfirmationResponseDescriptor instead')
const GetConfirmationResponse$json = {
  '1': 'GetConfirmationResponse',
  '2': [
    {
      '1': 'snapshot',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.AccessSnapshot',
      '10': 'snapshot'
    },
    {
      '1': 'resource',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ResourceRef',
      '10': 'resource'
    },
    {'1': 'operator_user_id', '3': 3, '4': 1, '5': 9, '10': 'operatorUserId'},
    {'1': 'action_label', '3': 4, '4': 1, '5': 9, '10': 'actionLabel'},
    {'1': 'target_label', '3': 5, '4': 1, '5': 9, '10': 'targetLabel'},
    {
      '1': 'destination_label',
      '3': 6,
      '4': 1,
      '5': 9,
      '10': 'destinationLabel'
    },
  ],
};

/// Descriptor for `GetConfirmationResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getConfirmationResponseDescriptor = $convert.base64Decode(
    'ChdHZXRDb25maXJtYXRpb25SZXNwb25zZRI1CghzbmFwc2hvdBgBIAEoCzIZLmNsaWVudC52MC'
    '5BY2Nlc3NTbmFwc2hvdFIIc25hcHNob3QSMgoIcmVzb3VyY2UYAiABKAsyFi5jbGllbnQudjAu'
    'UmVzb3VyY2VSZWZSCHJlc291cmNlEigKEG9wZXJhdG9yX3VzZXJfaWQYAyABKAlSDm9wZXJhdG'
    '9yVXNlcklkEiEKDGFjdGlvbl9sYWJlbBgEIAEoCVILYWN0aW9uTGFiZWwSIQoMdGFyZ2V0X2xh'
    'YmVsGAUgASgJUgt0YXJnZXRMYWJlbBIrChFkZXN0aW5hdGlvbl9sYWJlbBgGIAEoCVIQZGVzdG'
    'luYXRpb25MYWJlbA==');

@$core.Deprecated('Use confirmAccessRequestDescriptor instead')
const ConfirmAccessRequest$json = {
  '1': 'ConfirmAccessRequest',
  '2': [
    {'1': 'attempt_id', '3': 1, '4': 1, '5': 9, '10': 'attemptId'},
    {
      '1': 'expected_revision',
      '3': 2,
      '4': 1,
      '5': 4,
      '10': 'expectedRevision'
    },
    {'1': 'request_id', '3': 3, '4': 1, '5': 9, '10': 'requestId'},
    {'1': 'totp_code', '3': 4, '4': 1, '5': 9, '9': 0, '10': 'totpCode'},
    {
      '1': 'approve_start',
      '3': 5,
      '4': 1,
      '5': 8,
      '9': 0,
      '10': 'approveStart'
    },
  ],
  '8': [
    {'1': 'proof'},
  ],
};

/// Descriptor for `ConfirmAccessRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List confirmAccessRequestDescriptor = $convert.base64Decode(
    'ChRDb25maXJtQWNjZXNzUmVxdWVzdBIdCgphdHRlbXB0X2lkGAEgASgJUglhdHRlbXB0SWQSKw'
    'oRZXhwZWN0ZWRfcmV2aXNpb24YAiABKARSEGV4cGVjdGVkUmV2aXNpb24SHQoKcmVxdWVzdF9p'
    'ZBgDIAEoCVIJcmVxdWVzdElkEh0KCXRvdHBfY29kZRgEIAEoCUgAUgh0b3RwQ29kZRIlCg1hcH'
    'Byb3ZlX3N0YXJ0GAUgASgISABSDGFwcHJvdmVTdGFydEIHCgVwcm9vZg==');

@$core.Deprecated('Use confirmAccessResponseDescriptor instead')
const ConfirmAccessResponse$json = {
  '1': 'ConfirmAccessResponse',
  '2': [
    {
      '1': 'snapshot',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.AccessSnapshot',
      '10': 'snapshot'
    },
  ],
};

/// Descriptor for `ConfirmAccessResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List confirmAccessResponseDescriptor = $convert.base64Decode(
    'ChVDb25maXJtQWNjZXNzUmVzcG9uc2USNQoIc25hcHNob3QYASABKAsyGS5jbGllbnQudjAuQW'
    'NjZXNzU25hcHNob3RSCHNuYXBzaG90');

@$core.Deprecated('Use streamAttachmentDescriptor instead')
const StreamAttachment$json = {
  '1': 'StreamAttachment',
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
    {'1': 'attach_secret', '3': 3, '4': 1, '5': 12, '10': 'attachSecret'},
  ],
};

/// Descriptor for `StreamAttachment`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List streamAttachmentDescriptor = $convert.base64Decode(
    'ChBTdHJlYW1BdHRhY2htZW50Ei8KB3Byb2ZpbGUYASABKAsyFS5jbGllbnQudjAuUHJvZmlsZV'
    'JlZlIHcHJvZmlsZRIdCgphdHRlbXB0X2lkGAIgASgJUglhdHRlbXB0SWQSIwoNYXR0YWNoX3Nl'
    'Y3JldBgDIAEoDFIMYXR0YWNoU2VjcmV0');

@$core.Deprecated('Use openStreamRequestDescriptor instead')
const OpenStreamRequest$json = {
  '1': 'OpenStreamRequest',
  '2': [
    {
      '1': 'attach',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.StreamAttachment',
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
      '1': 'outcome',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.client.v0.ApplicationOutcome',
      '9': 0,
      '10': 'outcome'
    },
  ],
  '8': [
    {'1': 'frame'},
  ],
};

/// Descriptor for `OpenStreamRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List openStreamRequestDescriptor = $convert.base64Decode(
    'ChFPcGVuU3RyZWFtUmVxdWVzdBI1CgZhdHRhY2gYASABKAsyGy5jbGllbnQudjAuU3RyZWFtQX'
    'R0YWNobWVudEgAUgZhdHRhY2gSFAoEZGF0YRgCIAEoDEgAUgRkYXRhEicKDnByZXNlbmNlX3Jl'
    'cGx5GAMgASgMSABSDXByZXNlbmNlUmVwbHkSOQoHb3V0Y29tZRgEIAEoDjIdLmNsaWVudC52MC'
    '5BcHBsaWNhdGlvbk91dGNvbWVIAFIHb3V0Y29tZUIHCgVmcmFtZQ==');

@$core.Deprecated('Use streamReadyDescriptor instead')
const StreamReady$json = {
  '1': 'StreamReady',
  '2': [
    {
      '1': 'resource',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ResourceRef',
      '10': 'resource'
    },
    {
      '1': 'target_server_name',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'targetServerName'
    },
    {'1': 'session_id', '3': 3, '4': 1, '5': 9, '10': 'sessionId'},
  ],
};

/// Descriptor for `StreamReady`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List streamReadyDescriptor = $convert.base64Decode(
    'CgtTdHJlYW1SZWFkeRIyCghyZXNvdXJjZRgBIAEoCzIWLmNsaWVudC52MC5SZXNvdXJjZVJlZl'
    'IIcmVzb3VyY2USLAoSdGFyZ2V0X3NlcnZlcl9uYW1lGAIgASgJUhB0YXJnZXRTZXJ2ZXJOYW1l'
    'Eh0KCnNlc3Npb25faWQYAyABKAlSCXNlc3Npb25JZA==');

@$core.Deprecated('Use openStreamResponseDescriptor instead')
const OpenStreamResponse$json = {
  '1': 'OpenStreamResponse',
  '2': [
    {
      '1': 'ready',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.StreamReady',
      '9': 0,
      '10': 'ready'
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
    {
      '1': 'end',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.client.v0.AccessSnapshot',
      '9': 0,
      '10': 'end'
    },
  ],
  '8': [
    {'1': 'frame'},
  ],
};

/// Descriptor for `OpenStreamResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List openStreamResponseDescriptor = $convert.base64Decode(
    'ChJPcGVuU3RyZWFtUmVzcG9uc2USLgoFcmVhZHkYASABKAsyFi5jbGllbnQudjAuU3RyZWFtUm'
    'VhZHlIAFIFcmVhZHkSFAoEZGF0YRgCIAEoDEgAUgRkYXRhEicKDnByZXNlbmNlX3Byb2JlGAMg'
    'ASgMSABSDXByZXNlbmNlUHJvYmUSLQoDZW5kGAQgASgLMhkuY2xpZW50LnYwLkFjY2Vzc1NuYX'
    'BzaG90SABSA2VuZEIHCgVmcmFtZQ==');

@$core.Deprecated('Use closeAccessRequestDescriptor instead')
const CloseAccessRequest$json = {
  '1': 'CloseAccessRequest',
  '2': [
    {'1': 'launch_id', '3': 1, '4': 1, '5': 9, '10': 'launchId'},
    {'1': 'request_id', '3': 2, '4': 1, '5': 9, '10': 'requestId'},
  ],
};

/// Descriptor for `CloseAccessRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List closeAccessRequestDescriptor = $convert.base64Decode(
    'ChJDbG9zZUFjY2Vzc1JlcXVlc3QSGwoJbGF1bmNoX2lkGAEgASgJUghsYXVuY2hJZBIdCgpyZX'
    'F1ZXN0X2lkGAIgASgJUglyZXF1ZXN0SWQ=');

@$core.Deprecated('Use closeAccessResponseDescriptor instead')
const CloseAccessResponse$json = {
  '1': 'CloseAccessResponse',
  '2': [
    {
      '1': 'snapshot',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.AccessSnapshot',
      '10': 'snapshot'
    },
  ],
};

/// Descriptor for `CloseAccessResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List closeAccessResponseDescriptor = $convert.base64Decode(
    'ChNDbG9zZUFjY2Vzc1Jlc3BvbnNlEjUKCHNuYXBzaG90GAEgASgLMhkuY2xpZW50LnYwLkFjY2'
    'Vzc1NuYXBzaG90UghzbmFwc2hvdA==');

@$core.Deprecated('Use handlerRegistrationDescriptor instead')
const HandlerRegistration$json = {
  '1': 'HandlerRegistration',
  '2': [
    {
      '1': 'profile',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ProfileRef',
      '10': 'profile'
    },
    {'1': 'handler_id', '3': 2, '4': 1, '5': 9, '10': 'handlerId'},
  ],
};

/// Descriptor for `HandlerRegistration`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List handlerRegistrationDescriptor = $convert.base64Decode(
    'ChNIYW5kbGVyUmVnaXN0cmF0aW9uEi8KB3Byb2ZpbGUYASABKAsyFS5jbGllbnQudjAuUHJvZm'
    'lsZVJlZlIHcHJvZmlsZRIdCgpoYW5kbGVyX2lkGAIgASgJUgloYW5kbGVySWQ=');

@$core.Deprecated('Use handlerOfferDescriptor instead')
const HandlerOffer$json = {
  '1': 'HandlerOffer',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'operator_user_id', '3': 2, '4': 1, '5': 9, '10': 'operatorUserId'},
    {'1': 'source_node_id', '3': 3, '4': 1, '5': 9, '10': 'sourceNodeId'},
    {
      '1': 'source_registration_id',
      '3': 4,
      '4': 1,
      '5': 9,
      '10': 'sourceRegistrationId'
    },
    {
      '1': 'resource',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ResourceRef',
      '10': 'resource'
    },
    {'1': 'action_id', '3': 6, '4': 1, '5': 9, '10': 'actionId'},
    {
      '1': 'access_until',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'accessUntil'
    },
    {'1': 'challenge', '3': 8, '4': 1, '5': 12, '10': 'challenge'},
    {'1': 'handler_id', '3': 9, '4': 1, '5': 9, '10': 'handlerId'},
  ],
};

/// Descriptor for `HandlerOffer`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List handlerOfferDescriptor = $convert.base64Decode(
    'CgxIYW5kbGVyT2ZmZXISHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2lvbklkEigKEG9wZXJhdG'
    '9yX3VzZXJfaWQYAiABKAlSDm9wZXJhdG9yVXNlcklkEiQKDnNvdXJjZV9ub2RlX2lkGAMgASgJ'
    'Ugxzb3VyY2VOb2RlSWQSNAoWc291cmNlX3JlZ2lzdHJhdGlvbl9pZBgEIAEoCVIUc291cmNlUm'
    'VnaXN0cmF0aW9uSWQSMgoIcmVzb3VyY2UYBSABKAsyFi5jbGllbnQudjAuUmVzb3VyY2VSZWZS'
    'CHJlc291cmNlEhsKCWFjdGlvbl9pZBgGIAEoCVIIYWN0aW9uSWQSPQoMYWNjZXNzX3VudGlsGA'
    'cgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFILYWNjZXNzVW50aWwSHAoJY2hhbGxl'
    'bmdlGAggASgMUgljaGFsbGVuZ2USHQoKaGFuZGxlcl9pZBgJIAEoCVIJaGFuZGxlcklk');

@$core.Deprecated('Use handlerDecisionDescriptor instead')
const HandlerDecision$json = {
  '1': 'HandlerDecision',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'challenge', '3': 2, '4': 1, '5': 12, '10': 'challenge'},
    {
      '1': 'accepted_action_id',
      '3': 3,
      '4': 1,
      '5': 9,
      '10': 'acceptedActionId'
    },
  ],
};

/// Descriptor for `HandlerDecision`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List handlerDecisionDescriptor = $convert.base64Decode(
    'Cg9IYW5kbGVyRGVjaXNpb24SHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2lvbklkEhwKCWNoYW'
    'xsZW5nZRgCIAEoDFIJY2hhbGxlbmdlEiwKEmFjY2VwdGVkX2FjdGlvbl9pZBgDIAEoCVIQYWNj'
    'ZXB0ZWRBY3Rpb25JZA==');

@$core.Deprecated('Use serveRequestDescriptor instead')
const ServeRequest$json = {
  '1': 'ServeRequest',
  '2': [
    {
      '1': 'register',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.HandlerRegistration',
      '9': 0,
      '10': 'register'
    },
    {
      '1': 'decision',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.client.v0.HandlerDecision',
      '9': 0,
      '10': 'decision'
    },
    {'1': 'data', '3': 3, '4': 1, '5': 12, '9': 0, '10': 'data'},
    {'1': 'stop', '3': 4, '4': 1, '5': 8, '9': 0, '10': 'stop'},
  ],
  '8': [
    {'1': 'frame'},
  ],
};

/// Descriptor for `ServeRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List serveRequestDescriptor = $convert.base64Decode(
    'CgxTZXJ2ZVJlcXVlc3QSPAoIcmVnaXN0ZXIYASABKAsyHi5jbGllbnQudjAuSGFuZGxlclJlZ2'
    'lzdHJhdGlvbkgAUghyZWdpc3RlchI4CghkZWNpc2lvbhgCIAEoCzIaLmNsaWVudC52MC5IYW5k'
    'bGVyRGVjaXNpb25IAFIIZGVjaXNpb24SFAoEZGF0YRgDIAEoDEgAUgRkYXRhEhQKBHN0b3AYBC'
    'ABKAhIAFIEc3RvcEIHCgVmcmFtZQ==');

@$core.Deprecated('Use serveResponseDescriptor instead')
const ServeResponse$json = {
  '1': 'ServeResponse',
  '2': [
    {
      '1': 'offer',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.HandlerOffer',
      '9': 0,
      '10': 'offer'
    },
    {'1': 'ready', '3': 2, '4': 1, '5': 8, '9': 0, '10': 'ready'},
    {'1': 'data', '3': 3, '4': 1, '5': 12, '9': 0, '10': 'data'},
    {
      '1': 'end',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.client.v0.AccessReason',
      '9': 0,
      '10': 'end'
    },
  ],
  '8': [
    {'1': 'frame'},
  ],
};

/// Descriptor for `ServeResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List serveResponseDescriptor = $convert.base64Decode(
    'Cg1TZXJ2ZVJlc3BvbnNlEi8KBW9mZmVyGAEgASgLMhcuY2xpZW50LnYwLkhhbmRsZXJPZmZlck'
    'gAUgVvZmZlchIWCgVyZWFkeRgCIAEoCEgAUgVyZWFkeRIUCgRkYXRhGAMgASgMSABSBGRhdGES'
    'KwoDZW5kGAQgASgOMhcuY2xpZW50LnYwLkFjY2Vzc1JlYXNvbkgAUgNlbmRCBwoFZnJhbWU=');

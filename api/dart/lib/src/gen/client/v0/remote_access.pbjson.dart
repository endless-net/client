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
    {'1': 'REMOTE_ACCESS_PROTOCOL_VNC_VIEW', '2': 3},
    {'1': 'REMOTE_ACCESS_PROTOCOL_VNC_CONTROL', '2': 4},
  ],
  '4': [
    {'1': 1, '2': 1},
    {'1': 2, '2': 2},
  ],
};

/// Descriptor for `RemoteAccessProtocol`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List remoteAccessProtocolDescriptor = $convert.base64Decode(
    'ChRSZW1vdGVBY2Nlc3NQcm90b2NvbBImCiJSRU1PVEVfQUNDRVNTX1BST1RPQ09MX1VOU1BFQ0'
    'lGSUVEEAASIwofUkVNT1RFX0FDQ0VTU19QUk9UT0NPTF9WTkNfVklFVxADEiYKIlJFTU9URV9B'
    'Q0NFU1NfUFJPVE9DT0xfVk5DX0NPTlRST0wQBCIECAEQASIECAIQAg==');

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

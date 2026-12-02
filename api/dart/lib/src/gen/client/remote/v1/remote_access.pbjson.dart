// This is a generated file - do not edit.
//
// Generated from client/remote/v1/remote_access.proto.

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

@$core.Deprecated('Use remoteAccessAttachmentDescriptor instead')
const RemoteAccessAttachment$json = {
  '1': 'RemoteAccessAttachment',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'stream_id', '3': 2, '4': 1, '5': 9, '10': 'streamId'},
  ],
};

/// Descriptor for `RemoteAccessAttachment`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List remoteAccessAttachmentDescriptor =
    $convert.base64Decode(
        'ChZSZW1vdGVBY2Nlc3NBdHRhY2htZW50Eh0KCnNlc3Npb25faWQYASABKAlSCXNlc3Npb25JZB'
        'IbCglzdHJlYW1faWQYAiABKAlSCHN0cmVhbUlk');

@$core.Deprecated('Use exchangeRemoteAccessRequestDescriptor instead')
const ExchangeRemoteAccessRequest$json = {
  '1': 'ExchangeRemoteAccessRequest',
  '2': [
    {
      '1': 'attach',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.remote.v1.RemoteAccessAttachment',
      '9': 0,
      '10': 'attach'
    },
    {'1': 'data', '3': 2, '4': 1, '5': 12, '9': 0, '10': 'data'},
  ],
  '8': [
    {'1': 'frame'},
  ],
};

/// Descriptor for `ExchangeRemoteAccessRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List exchangeRemoteAccessRequestDescriptor =
    $convert.base64Decode(
        'ChtFeGNoYW5nZVJlbW90ZUFjY2Vzc1JlcXVlc3QSQgoGYXR0YWNoGAEgASgLMiguY2xpZW50Ln'
        'JlbW90ZS52MS5SZW1vdGVBY2Nlc3NBdHRhY2htZW50SABSBmF0dGFjaBIUCgRkYXRhGAIgASgM'
        'SABSBGRhdGFCBwoFZnJhbWU=');

@$core.Deprecated('Use exchangeRemoteAccessResponseDescriptor instead')
const ExchangeRemoteAccessResponse$json = {
  '1': 'ExchangeRemoteAccessResponse',
  '2': [
    {
      '1': 'ready',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.remote.v1.RemoteAccessAttachment',
      '9': 0,
      '10': 'ready'
    },
    {'1': 'data', '3': 2, '4': 1, '5': 12, '9': 0, '10': 'data'},
  ],
  '8': [
    {'1': 'frame'},
  ],
};

/// Descriptor for `ExchangeRemoteAccessResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List exchangeRemoteAccessResponseDescriptor =
    $convert.base64Decode(
        'ChxFeGNoYW5nZVJlbW90ZUFjY2Vzc1Jlc3BvbnNlEkAKBXJlYWR5GAEgASgLMiguY2xpZW50Ln'
        'JlbW90ZS52MS5SZW1vdGVBY2Nlc3NBdHRhY2htZW50SABSBXJlYWR5EhQKBGRhdGEYAiABKAxI'
        'AFIEZGF0YUIHCgVmcmFtZQ==');

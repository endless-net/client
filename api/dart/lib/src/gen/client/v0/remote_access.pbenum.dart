// This is a generated file - do not edit.
//
// Generated from client/v0/remote_access.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

class RemoteAccessProtocol extends $pb.ProtobufEnum {
  static const RemoteAccessProtocol REMOTE_ACCESS_PROTOCOL_UNSPECIFIED =
      RemoteAccessProtocol._(
          0, _omitEnumNames ? '' : 'REMOTE_ACCESS_PROTOCOL_UNSPECIFIED');

  /// Embedded assistance only. Port must be zero. Modes are not interchangeable.
  static const RemoteAccessProtocol REMOTE_ACCESS_PROTOCOL_VNC_VIEW =
      RemoteAccessProtocol._(
          3, _omitEnumNames ? '' : 'REMOTE_ACCESS_PROTOCOL_VNC_VIEW');
  static const RemoteAccessProtocol REMOTE_ACCESS_PROTOCOL_VNC_CONTROL =
      RemoteAccessProtocol._(
          4, _omitEnumNames ? '' : 'REMOTE_ACCESS_PROTOCOL_VNC_CONTROL');

  static const $core.List<RemoteAccessProtocol> values = <RemoteAccessProtocol>[
    REMOTE_ACCESS_PROTOCOL_UNSPECIFIED,
    REMOTE_ACCESS_PROTOCOL_VNC_VIEW,
    REMOTE_ACCESS_PROTOCOL_VNC_CONTROL,
  ];

  static final $core.Map<$core.int, RemoteAccessProtocol> _byValue =
      $pb.ProtobufEnum.initByValue(values);
  static RemoteAccessProtocol? valueOf($core.int value) => _byValue[value];

  const RemoteAccessProtocol._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');

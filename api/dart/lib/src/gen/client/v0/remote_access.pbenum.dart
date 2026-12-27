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
  static const RemoteAccessProtocol REMOTE_ACCESS_PROTOCOL_SSH =
      RemoteAccessProtocol._(
          1, _omitEnumNames ? '' : 'REMOTE_ACCESS_PROTOCOL_SSH');
  static const RemoteAccessProtocol REMOTE_ACCESS_PROTOCOL_RDP =
      RemoteAccessProtocol._(
          2, _omitEnumNames ? '' : 'REMOTE_ACCESS_PROTOCOL_RDP');

  /// Embedded assistance only. Port must be zero. Modes are not interchangeable.
  static const RemoteAccessProtocol REMOTE_ACCESS_PROTOCOL_VNC_VIEW =
      RemoteAccessProtocol._(
          3, _omitEnumNames ? '' : 'REMOTE_ACCESS_PROTOCOL_VNC_VIEW');
  static const RemoteAccessProtocol REMOTE_ACCESS_PROTOCOL_VNC_CONTROL =
      RemoteAccessProtocol._(
          4, _omitEnumNames ? '' : 'REMOTE_ACCESS_PROTOCOL_VNC_CONTROL');

  static const $core.List<RemoteAccessProtocol> values = <RemoteAccessProtocol>[
    REMOTE_ACCESS_PROTOCOL_UNSPECIFIED,
    REMOTE_ACCESS_PROTOCOL_SSH,
    REMOTE_ACCESS_PROTOCOL_RDP,
    REMOTE_ACCESS_PROTOCOL_VNC_VIEW,
    REMOTE_ACCESS_PROTOCOL_VNC_CONTROL,
  ];

  static final $core.List<RemoteAccessProtocol?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static RemoteAccessProtocol? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const RemoteAccessProtocol._(super.value, super.name);
}

class RemoteAccessPhase extends $pb.ProtobufEnum {
  static const RemoteAccessPhase REMOTE_ACCESS_PHASE_UNSPECIFIED =
      RemoteAccessPhase._(
          0, _omitEnumNames ? '' : 'REMOTE_ACCESS_PHASE_UNSPECIFIED');
  static const RemoteAccessPhase REMOTE_ACCESS_PHASE_AWAITING_STEP_UP =
      RemoteAccessPhase._(
          1, _omitEnumNames ? '' : 'REMOTE_ACCESS_PHASE_AWAITING_STEP_UP');
  static const RemoteAccessPhase REMOTE_ACCESS_PHASE_AUTHORIZED =
      RemoteAccessPhase._(
          2, _omitEnumNames ? '' : 'REMOTE_ACCESS_PHASE_AUTHORIZED');
  static const RemoteAccessPhase REMOTE_ACCESS_PHASE_TARGET_LOGIN =
      RemoteAccessPhase._(
          3, _omitEnumNames ? '' : 'REMOTE_ACCESS_PHASE_TARGET_LOGIN');
  static const RemoteAccessPhase REMOTE_ACCESS_PHASE_ACTIVE =
      RemoteAccessPhase._(
          4, _omitEnumNames ? '' : 'REMOTE_ACCESS_PHASE_ACTIVE');
  static const RemoteAccessPhase REMOTE_ACCESS_PHASE_CLOSING =
      RemoteAccessPhase._(
          5, _omitEnumNames ? '' : 'REMOTE_ACCESS_PHASE_CLOSING');
  static const RemoteAccessPhase REMOTE_ACCESS_PHASE_STOPPED =
      RemoteAccessPhase._(
          6, _omitEnumNames ? '' : 'REMOTE_ACCESS_PHASE_STOPPED');
  static const RemoteAccessPhase REMOTE_ACCESS_PHASE_DENIED =
      RemoteAccessPhase._(
          7, _omitEnumNames ? '' : 'REMOTE_ACCESS_PHASE_DENIED');
  static const RemoteAccessPhase REMOTE_ACCESS_PHASE_AWAITING_CONSENT =
      RemoteAccessPhase._(
          8, _omitEnumNames ? '' : 'REMOTE_ACCESS_PHASE_AWAITING_CONSENT');

  /// Explicit account policy decision. Activate is still required. No code
  /// may be submitted in this phase and target consent is unchanged.
  static const RemoteAccessPhase REMOTE_ACCESS_PHASE_AWAITING_START =
      RemoteAccessPhase._(
          9, _omitEnumNames ? '' : 'REMOTE_ACCESS_PHASE_AWAITING_START');

  static const $core.List<RemoteAccessPhase> values = <RemoteAccessPhase>[
    REMOTE_ACCESS_PHASE_UNSPECIFIED,
    REMOTE_ACCESS_PHASE_AWAITING_STEP_UP,
    REMOTE_ACCESS_PHASE_AUTHORIZED,
    REMOTE_ACCESS_PHASE_TARGET_LOGIN,
    REMOTE_ACCESS_PHASE_ACTIVE,
    REMOTE_ACCESS_PHASE_CLOSING,
    REMOTE_ACCESS_PHASE_STOPPED,
    REMOTE_ACCESS_PHASE_DENIED,
    REMOTE_ACCESS_PHASE_AWAITING_CONSENT,
    REMOTE_ACCESS_PHASE_AWAITING_START,
  ];

  static final $core.List<RemoteAccessPhase?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 9);
  static RemoteAccessPhase? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const RemoteAccessPhase._(super.value, super.name);
}

class RemoteAccessReason extends $pb.ProtobufEnum {
  static const RemoteAccessReason REMOTE_ACCESS_REASON_UNSPECIFIED =
      RemoteAccessReason._(
          0, _omitEnumNames ? '' : 'REMOTE_ACCESS_REASON_UNSPECIFIED');
  static const RemoteAccessReason REMOTE_ACCESS_REASON_OPERATOR_CLOSED =
      RemoteAccessReason._(
          1, _omitEnumNames ? '' : 'REMOTE_ACCESS_REASON_OPERATOR_CLOSED');
  static const RemoteAccessReason REMOTE_ACCESS_REASON_EXPIRED =
      RemoteAccessReason._(
          2, _omitEnumNames ? '' : 'REMOTE_ACCESS_REASON_EXPIRED');
  static const RemoteAccessReason REMOTE_ACCESS_REASON_ACCESS_REVOKED =
      RemoteAccessReason._(
          3, _omitEnumNames ? '' : 'REMOTE_ACCESS_REASON_ACCESS_REVOKED');
  static const RemoteAccessReason REMOTE_ACCESS_REASON_STEP_UP_FAILED =
      RemoteAccessReason._(
          4, _omitEnumNames ? '' : 'REMOTE_ACCESS_REASON_STEP_UP_FAILED');
  static const RemoteAccessReason REMOTE_ACCESS_REASON_SERVICE_UNAVAILABLE =
      RemoteAccessReason._(
          5, _omitEnumNames ? '' : 'REMOTE_ACCESS_REASON_SERVICE_UNAVAILABLE');
  static const RemoteAccessReason REMOTE_ACCESS_REASON_TARGET_AUTH_FAILED =
      RemoteAccessReason._(
          6, _omitEnumNames ? '' : 'REMOTE_ACCESS_REASON_TARGET_AUTH_FAILED');
  static const RemoteAccessReason
      REMOTE_ACCESS_REASON_TARGET_IDENTITY_REJECTED = RemoteAccessReason._(
          7,
          _omitEnumNames
              ? ''
              : 'REMOTE_ACCESS_REASON_TARGET_IDENTITY_REJECTED');
  static const RemoteAccessReason REMOTE_ACCESS_REASON_UI_LOST =
      RemoteAccessReason._(
          8, _omitEnumNames ? '' : 'REMOTE_ACCESS_REASON_UI_LOST');
  static const RemoteAccessReason REMOTE_ACCESS_REASON_AUTHORITY_UNAVAILABLE =
      RemoteAccessReason._(9,
          _omitEnumNames ? '' : 'REMOTE_ACCESS_REASON_AUTHORITY_UNAVAILABLE');
  static const RemoteAccessReason REMOTE_ACCESS_REASON_SIGNED_OUT =
      RemoteAccessReason._(
          10, _omitEnumNames ? '' : 'REMOTE_ACCESS_REASON_SIGNED_OUT');
  static const RemoteAccessReason REMOTE_ACCESS_REASON_CANCELLED =
      RemoteAccessReason._(
          11, _omitEnumNames ? '' : 'REMOTE_ACCESS_REASON_CANCELLED');
  static const RemoteAccessReason REMOTE_ACCESS_REASON_ACCESS_DENIED =
      RemoteAccessReason._(
          12, _omitEnumNames ? '' : 'REMOTE_ACCESS_REASON_ACCESS_DENIED');

  static const $core.List<RemoteAccessReason> values = <RemoteAccessReason>[
    REMOTE_ACCESS_REASON_UNSPECIFIED,
    REMOTE_ACCESS_REASON_OPERATOR_CLOSED,
    REMOTE_ACCESS_REASON_EXPIRED,
    REMOTE_ACCESS_REASON_ACCESS_REVOKED,
    REMOTE_ACCESS_REASON_STEP_UP_FAILED,
    REMOTE_ACCESS_REASON_SERVICE_UNAVAILABLE,
    REMOTE_ACCESS_REASON_TARGET_AUTH_FAILED,
    REMOTE_ACCESS_REASON_TARGET_IDENTITY_REJECTED,
    REMOTE_ACCESS_REASON_UI_LOST,
    REMOTE_ACCESS_REASON_AUTHORITY_UNAVAILABLE,
    REMOTE_ACCESS_REASON_SIGNED_OUT,
    REMOTE_ACCESS_REASON_CANCELLED,
    REMOTE_ACCESS_REASON_ACCESS_DENIED,
  ];

  static final $core.List<RemoteAccessReason?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 12);
  static RemoteAccessReason? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const RemoteAccessReason._(super.value, super.name);
}

class RemoteAccessLoginResult extends $pb.ProtobufEnum {
  static const RemoteAccessLoginResult REMOTE_ACCESS_LOGIN_RESULT_UNSPECIFIED =
      RemoteAccessLoginResult._(
          0, _omitEnumNames ? '' : 'REMOTE_ACCESS_LOGIN_RESULT_UNSPECIFIED');
  static const RemoteAccessLoginResult
      REMOTE_ACCESS_LOGIN_RESULT_AUTHENTICATED = RemoteAccessLoginResult._(
          1, _omitEnumNames ? '' : 'REMOTE_ACCESS_LOGIN_RESULT_AUTHENTICATED');
  static const RemoteAccessLoginResult
      REMOTE_ACCESS_LOGIN_RESULT_TARGET_AUTH_FAILED = RemoteAccessLoginResult._(
          2,
          _omitEnumNames
              ? ''
              : 'REMOTE_ACCESS_LOGIN_RESULT_TARGET_AUTH_FAILED');
  static const RemoteAccessLoginResult
      REMOTE_ACCESS_LOGIN_RESULT_TARGET_IDENTITY_REJECTED =
      RemoteAccessLoginResult._(
          3,
          _omitEnumNames
              ? ''
              : 'REMOTE_ACCESS_LOGIN_RESULT_TARGET_IDENTITY_REJECTED');
  static const RemoteAccessLoginResult
      REMOTE_ACCESS_LOGIN_RESULT_SERVICE_UNAVAILABLE =
      RemoteAccessLoginResult._(
          4,
          _omitEnumNames
              ? ''
              : 'REMOTE_ACCESS_LOGIN_RESULT_SERVICE_UNAVAILABLE');

  static const $core.List<RemoteAccessLoginResult> values =
      <RemoteAccessLoginResult>[
    REMOTE_ACCESS_LOGIN_RESULT_UNSPECIFIED,
    REMOTE_ACCESS_LOGIN_RESULT_AUTHENTICATED,
    REMOTE_ACCESS_LOGIN_RESULT_TARGET_AUTH_FAILED,
    REMOTE_ACCESS_LOGIN_RESULT_TARGET_IDENTITY_REJECTED,
    REMOTE_ACCESS_LOGIN_RESULT_SERVICE_UNAVAILABLE,
  ];

  static final $core.List<RemoteAccessLoginResult?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static RemoteAccessLoginResult? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const RemoteAccessLoginResult._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');

// This is a generated file - do not edit.
//
// Generated from client/v0/core.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

/// The authenticated OS owner is necessary but insufficient. Verify the
/// method's caller class and bound process on every RPC. Unknown roles deny.
class LaunchCaller extends $pb.ProtobufEnum {
  static const LaunchCaller LAUNCH_CALLER_UNSPECIFIED =
      LaunchCaller._(0, _omitEnumNames ? '' : 'LAUNCH_CALLER_UNSPECIFIED');
  static const LaunchCaller LAUNCH_CALLER_SHELL =
      LaunchCaller._(1, _omitEnumNames ? '' : 'LAUNCH_CALLER_SHELL');
  static const LaunchCaller LAUNCH_CALLER_APPLICATION =
      LaunchCaller._(2, _omitEnumNames ? '' : 'LAUNCH_CALLER_APPLICATION');
  static const LaunchCaller LAUNCH_CALLER_PARTICIPANT =
      LaunchCaller._(3, _omitEnumNames ? '' : 'LAUNCH_CALLER_PARTICIPANT');
  static const LaunchCaller LAUNCH_CALLER_HANDLER =
      LaunchCaller._(4, _omitEnumNames ? '' : 'LAUNCH_CALLER_HANDLER');

  static const $core.List<LaunchCaller> values = <LaunchCaller>[
    LAUNCH_CALLER_UNSPECIFIED,
    LAUNCH_CALLER_SHELL,
    LAUNCH_CALLER_APPLICATION,
    LAUNCH_CALLER_PARTICIPANT,
    LAUNCH_CALLER_HANDLER,
  ];

  static final $core.List<LaunchCaller?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static LaunchCaller? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const LaunchCaller._(super.value, super.name);
}

class AccessPhase extends $pb.ProtobufEnum {
  static const AccessPhase ACCESS_PHASE_UNSPECIFIED =
      AccessPhase._(0, _omitEnumNames ? '' : 'ACCESS_PHASE_UNSPECIFIED');
  static const AccessPhase ACCESS_PHASE_BOUND =
      AccessPhase._(1, _omitEnumNames ? '' : 'ACCESS_PHASE_BOUND');
  static const AccessPhase ACCESS_PHASE_AWAITING_STEP_UP =
      AccessPhase._(2, _omitEnumNames ? '' : 'ACCESS_PHASE_AWAITING_STEP_UP');
  static const AccessPhase ACCESS_PHASE_AWAITING_START =
      AccessPhase._(3, _omitEnumNames ? '' : 'ACCESS_PHASE_AWAITING_START');
  static const AccessPhase ACCESS_PHASE_AUTHORIZED =
      AccessPhase._(4, _omitEnumNames ? '' : 'ACCESS_PHASE_AUTHORIZED');
  static const AccessPhase ACCESS_PHASE_CONNECTING =
      AccessPhase._(5, _omitEnumNames ? '' : 'ACCESS_PHASE_CONNECTING');
  static const AccessPhase ACCESS_PHASE_OPEN =
      AccessPhase._(6, _omitEnumNames ? '' : 'ACCESS_PHASE_OPEN');
  static const AccessPhase ACCESS_PHASE_CLOSING =
      AccessPhase._(7, _omitEnumNames ? '' : 'ACCESS_PHASE_CLOSING');
  static const AccessPhase ACCESS_PHASE_CLOSED =
      AccessPhase._(8, _omitEnumNames ? '' : 'ACCESS_PHASE_CLOSED');

  static const $core.List<AccessPhase> values = <AccessPhase>[
    ACCESS_PHASE_UNSPECIFIED,
    ACCESS_PHASE_BOUND,
    ACCESS_PHASE_AWAITING_STEP_UP,
    ACCESS_PHASE_AWAITING_START,
    ACCESS_PHASE_AUTHORIZED,
    ACCESS_PHASE_CONNECTING,
    ACCESS_PHASE_OPEN,
    ACCESS_PHASE_CLOSING,
    ACCESS_PHASE_CLOSED,
  ];

  static final $core.List<AccessPhase?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 8);
  static AccessPhase? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const AccessPhase._(super.value, super.name);
}

class AccessReason extends $pb.ProtobufEnum {
  static const AccessReason ACCESS_REASON_UNSPECIFIED =
      AccessReason._(0, _omitEnumNames ? '' : 'ACCESS_REASON_UNSPECIFIED');
  static const AccessReason ACCESS_REASON_DENIED =
      AccessReason._(1, _omitEnumNames ? '' : 'ACCESS_REASON_DENIED');
  static const AccessReason ACCESS_REASON_STALE_CONTEXT =
      AccessReason._(2, _omitEnumNames ? '' : 'ACCESS_REASON_STALE_CONTEXT');
  static const AccessReason ACCESS_REASON_EXPIRED =
      AccessReason._(3, _omitEnumNames ? '' : 'ACCESS_REASON_EXPIRED');
  static const AccessReason ACCESS_REASON_REVOKED =
      AccessReason._(4, _omitEnumNames ? '' : 'ACCESS_REASON_REVOKED');
  static const AccessReason ACCESS_REASON_UNAVAILABLE =
      AccessReason._(5, _omitEnumNames ? '' : 'ACCESS_REASON_UNAVAILABLE');
  static const AccessReason ACCESS_REASON_ALREADY_ATTACHED =
      AccessReason._(6, _omitEnumNames ? '' : 'ACCESS_REASON_ALREADY_ATTACHED');
  static const AccessReason ACCESS_REASON_CONFLICT =
      AccessReason._(7, _omitEnumNames ? '' : 'ACCESS_REASON_CONFLICT');
  static const AccessReason ACCESS_REASON_CANCELLED =
      AccessReason._(8, _omitEnumNames ? '' : 'ACCESS_REASON_CANCELLED');
  static const AccessReason ACCESS_REASON_OWNER_LOST =
      AccessReason._(9, _omitEnumNames ? '' : 'ACCESS_REASON_OWNER_LOST');

  static const $core.List<AccessReason> values = <AccessReason>[
    ACCESS_REASON_UNSPECIFIED,
    ACCESS_REASON_DENIED,
    ACCESS_REASON_STALE_CONTEXT,
    ACCESS_REASON_EXPIRED,
    ACCESS_REASON_REVOKED,
    ACCESS_REASON_UNAVAILABLE,
    ACCESS_REASON_ALREADY_ATTACHED,
    ACCESS_REASON_CONFLICT,
    ACCESS_REASON_CANCELLED,
    ACCESS_REASON_OWNER_LOST,
  ];

  static final $core.List<AccessReason?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 9);
  static AccessReason? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const AccessReason._(super.value, super.name);
}

class ApplicationOutcome extends $pb.ProtobufEnum {
  static const ApplicationOutcome APPLICATION_OUTCOME_UNSPECIFIED =
      ApplicationOutcome._(
          0, _omitEnumNames ? '' : 'APPLICATION_OUTCOME_UNSPECIFIED');
  static const ApplicationOutcome APPLICATION_OUTCOME_READY =
      ApplicationOutcome._(
          1, _omitEnumNames ? '' : 'APPLICATION_OUTCOME_READY');
  static const ApplicationOutcome APPLICATION_OUTCOME_AUTH_FAILED =
      ApplicationOutcome._(
          2, _omitEnumNames ? '' : 'APPLICATION_OUTCOME_AUTH_FAILED');
  static const ApplicationOutcome APPLICATION_OUTCOME_IDENTITY_REJECTED =
      ApplicationOutcome._(
          3, _omitEnumNames ? '' : 'APPLICATION_OUTCOME_IDENTITY_REJECTED');
  static const ApplicationOutcome APPLICATION_OUTCOME_UNAVAILABLE =
      ApplicationOutcome._(
          4, _omitEnumNames ? '' : 'APPLICATION_OUTCOME_UNAVAILABLE');

  static const $core.List<ApplicationOutcome> values = <ApplicationOutcome>[
    APPLICATION_OUTCOME_UNSPECIFIED,
    APPLICATION_OUTCOME_READY,
    APPLICATION_OUTCOME_AUTH_FAILED,
    APPLICATION_OUTCOME_IDENTITY_REJECTED,
    APPLICATION_OUTCOME_UNAVAILABLE,
  ];

  static final $core.List<ApplicationOutcome?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static ApplicationOutcome? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ApplicationOutcome._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');

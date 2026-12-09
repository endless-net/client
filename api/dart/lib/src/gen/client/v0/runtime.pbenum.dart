// This is a generated file - do not edit.
//
// Generated from client/v0/runtime.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

class ServiceState extends $pb.ProtobufEnum {
  static const ServiceState SERVICE_STATE_UNSPECIFIED =
      ServiceState._(0, _omitEnumNames ? '' : 'SERVICE_STATE_UNSPECIFIED');
  static const ServiceState SERVICE_STATE_CONNECTED =
      ServiceState._(1, _omitEnumNames ? '' : 'SERVICE_STATE_CONNECTED');
  static const ServiceState SERVICE_STATE_DISCONNECTED =
      ServiceState._(2, _omitEnumNames ? '' : 'SERVICE_STATE_DISCONNECTED');
  static const ServiceState SERVICE_STATE_DEGRADED =
      ServiceState._(3, _omitEnumNames ? '' : 'SERVICE_STATE_DEGRADED');
  static const ServiceState SERVICE_STATE_ERROR =
      ServiceState._(4, _omitEnumNames ? '' : 'SERVICE_STATE_ERROR');
  static const ServiceState SERVICE_STATE_NEEDS_ENROLLMENT =
      ServiceState._(5, _omitEnumNames ? '' : 'SERVICE_STATE_NEEDS_ENROLLMENT');
  static const ServiceState SERVICE_STATE_NEEDS_APPROVAL =
      ServiceState._(6, _omitEnumNames ? '' : 'SERVICE_STATE_NEEDS_APPROVAL');
  static const ServiceState SERVICE_STATE_SERVER_IDENTITY_CHANGED =
      ServiceState._(
          7, _omitEnumNames ? '' : 'SERVICE_STATE_SERVER_IDENTITY_CHANGED');
  static const ServiceState SERVICE_STATE_RECOVERING =
      ServiceState._(8, _omitEnumNames ? '' : 'SERVICE_STATE_RECOVERING');
  static const ServiceState SERVICE_STATE_RECOVERY_BLOCKED =
      ServiceState._(9, _omitEnumNames ? '' : 'SERVICE_STATE_RECOVERY_BLOCKED');
  static const ServiceState SERVICE_STATE_POLICY_BLOCKED =
      ServiceState._(10, _omitEnumNames ? '' : 'SERVICE_STATE_POLICY_BLOCKED');
  static const ServiceState SERVICE_STATE_NEEDS_LOGIN =
      ServiceState._(11, _omitEnumNames ? '' : 'SERVICE_STATE_NEEDS_LOGIN');

  /// Fresh server authority and the native tunnel are ready, with zero peers in
  /// the verified map. No peer path or peer traffic has been demonstrated.
  static const ServiceState SERVICE_STATE_LOCAL_READY =
      ServiceState._(12, _omitEnumNames ? '' : 'SERVICE_STATE_LOCAL_READY');

  static const $core.List<ServiceState> values = <ServiceState>[
    SERVICE_STATE_UNSPECIFIED,
    SERVICE_STATE_CONNECTED,
    SERVICE_STATE_DISCONNECTED,
    SERVICE_STATE_DEGRADED,
    SERVICE_STATE_ERROR,
    SERVICE_STATE_NEEDS_ENROLLMENT,
    SERVICE_STATE_NEEDS_APPROVAL,
    SERVICE_STATE_SERVER_IDENTITY_CHANGED,
    SERVICE_STATE_RECOVERING,
    SERVICE_STATE_RECOVERY_BLOCKED,
    SERVICE_STATE_POLICY_BLOCKED,
    SERVICE_STATE_NEEDS_LOGIN,
    SERVICE_STATE_LOCAL_READY,
  ];

  static final $core.List<ServiceState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 12);
  static ServiceState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ServiceState._(super.value, super.name);
}

class ControlState extends $pb.ProtobufEnum {
  static const ControlState CONTROL_STATE_UNSPECIFIED =
      ControlState._(0, _omitEnumNames ? '' : 'CONTROL_STATE_UNSPECIFIED');
  static const ControlState CONTROL_STATE_PENDING_APPROVAL =
      ControlState._(1, _omitEnumNames ? '' : 'CONTROL_STATE_PENDING_APPROVAL');
  static const ControlState CONTROL_STATE_DEGRADED =
      ControlState._(2, _omitEnumNames ? '' : 'CONTROL_STATE_DEGRADED');
  static const ControlState CONTROL_STATE_OFFLINE_CACHE =
      ControlState._(3, _omitEnumNames ? '' : 'CONTROL_STATE_OFFLINE_CACHE');
  static const ControlState CONTROL_STATE_READY =
      ControlState._(4, _omitEnumNames ? '' : 'CONTROL_STATE_READY');
  static const ControlState CONTROL_STATE_REGISTERED =
      ControlState._(5, _omitEnumNames ? '' : 'CONTROL_STATE_REGISTERED');
  static const ControlState CONTROL_STATE_CACHE_INVALID =
      ControlState._(6, _omitEnumNames ? '' : 'CONTROL_STATE_CACHE_INVALID');
  static const ControlState CONTROL_STATE_ERROR =
      ControlState._(7, _omitEnumNames ? '' : 'CONTROL_STATE_ERROR');
  static const ControlState CONTROL_STATE_NOT_REGISTERED =
      ControlState._(8, _omitEnumNames ? '' : 'CONTROL_STATE_NOT_REGISTERED');
  static const ControlState CONTROL_STATE_DISCONNECTED =
      ControlState._(9, _omitEnumNames ? '' : 'CONTROL_STATE_DISCONNECTED');
  static const ControlState CONTROL_STATE_SERVER_IDENTITY_CHANGED =
      ControlState._(
          10, _omitEnumNames ? '' : 'CONTROL_STATE_SERVER_IDENTITY_CHANGED');
  static const ControlState CONTROL_STATE_RECOVERING =
      ControlState._(11, _omitEnumNames ? '' : 'CONTROL_STATE_RECOVERING');
  static const ControlState CONTROL_STATE_RECOVERY_BLOCKED = ControlState._(
      12, _omitEnumNames ? '' : 'CONTROL_STATE_RECOVERY_BLOCKED');
  static const ControlState CONTROL_STATE_POLICY_BLOCKED =
      ControlState._(13, _omitEnumNames ? '' : 'CONTROL_STATE_POLICY_BLOCKED');
  static const ControlState CONTROL_STATE_NEEDS_LOGIN =
      ControlState._(14, _omitEnumNames ? '' : 'CONTROL_STATE_NEEDS_LOGIN');

  static const $core.List<ControlState> values = <ControlState>[
    CONTROL_STATE_UNSPECIFIED,
    CONTROL_STATE_PENDING_APPROVAL,
    CONTROL_STATE_DEGRADED,
    CONTROL_STATE_OFFLINE_CACHE,
    CONTROL_STATE_READY,
    CONTROL_STATE_REGISTERED,
    CONTROL_STATE_CACHE_INVALID,
    CONTROL_STATE_ERROR,
    CONTROL_STATE_NOT_REGISTERED,
    CONTROL_STATE_DISCONNECTED,
    CONTROL_STATE_SERVER_IDENTITY_CHANGED,
    CONTROL_STATE_RECOVERING,
    CONTROL_STATE_RECOVERY_BLOCKED,
    CONTROL_STATE_POLICY_BLOCKED,
    CONTROL_STATE_NEEDS_LOGIN,
  ];

  static final $core.List<ControlState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 14);
  static ControlState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ControlState._(super.value, super.name);
}

class DesiredState extends $pb.ProtobufEnum {
  static const DesiredState DESIRED_STATE_UNSPECIFIED =
      DesiredState._(0, _omitEnumNames ? '' : 'DESIRED_STATE_UNSPECIFIED');
  static const DesiredState DESIRED_STATE_CONNECTED =
      DesiredState._(1, _omitEnumNames ? '' : 'DESIRED_STATE_CONNECTED');
  static const DesiredState DESIRED_STATE_DISCONNECTED =
      DesiredState._(2, _omitEnumNames ? '' : 'DESIRED_STATE_DISCONNECTED');

  static const $core.List<DesiredState> values = <DesiredState>[
    DESIRED_STATE_UNSPECIFIED,
    DESIRED_STATE_CONNECTED,
    DESIRED_STATE_DISCONNECTED,
  ];

  static final $core.List<DesiredState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static DesiredState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const DesiredState._(super.value, super.name);
}

class AgentSnapshotState extends $pb.ProtobufEnum {
  static const AgentSnapshotState AGENT_SNAPSHOT_STATE_UNSPECIFIED =
      AgentSnapshotState._(
          0, _omitEnumNames ? '' : 'AGENT_SNAPSHOT_STATE_UNSPECIFIED');
  static const AgentSnapshotState AGENT_SNAPSHOT_STATE_ABSENT =
      AgentSnapshotState._(
          1, _omitEnumNames ? '' : 'AGENT_SNAPSHOT_STATE_ABSENT');
  static const AgentSnapshotState AGENT_SNAPSHOT_STATE_CURRENT =
      AgentSnapshotState._(
          2, _omitEnumNames ? '' : 'AGENT_SNAPSHOT_STATE_CURRENT');
  static const AgentSnapshotState AGENT_SNAPSHOT_STATE_PREVIOUS =
      AgentSnapshotState._(
          3, _omitEnumNames ? '' : 'AGENT_SNAPSHOT_STATE_PREVIOUS');

  static const $core.List<AgentSnapshotState> values = <AgentSnapshotState>[
    AGENT_SNAPSHOT_STATE_UNSPECIFIED,
    AGENT_SNAPSHOT_STATE_ABSENT,
    AGENT_SNAPSHOT_STATE_CURRENT,
    AGENT_SNAPSHOT_STATE_PREVIOUS,
  ];

  static final $core.List<AgentSnapshotState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static AgentSnapshotState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const AgentSnapshotState._(super.value, super.name);
}

class PathKind extends $pb.ProtobufEnum {
  static const PathKind PATH_KIND_UNSPECIFIED =
      PathKind._(0, _omitEnumNames ? '' : 'PATH_KIND_UNSPECIFIED');
  static const PathKind PATH_KIND_DIRECT =
      PathKind._(1, _omitEnumNames ? '' : 'PATH_KIND_DIRECT');
  static const PathKind PATH_KIND_RELAY =
      PathKind._(2, _omitEnumNames ? '' : 'PATH_KIND_RELAY');

  static const $core.List<PathKind> values = <PathKind>[
    PATH_KIND_UNSPECIFIED,
    PATH_KIND_DIRECT,
    PATH_KIND_RELAY,
  ];

  static final $core.List<PathKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static PathKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const PathKind._(super.value, super.name);
}

class PathHealth extends $pb.ProtobufEnum {
  static const PathHealth PATH_HEALTH_UNSPECIFIED =
      PathHealth._(0, _omitEnumNames ? '' : 'PATH_HEALTH_UNSPECIFIED');
  static const PathHealth PATH_HEALTH_UNKNOWN =
      PathHealth._(1, _omitEnumNames ? '' : 'PATH_HEALTH_UNKNOWN');
  static const PathHealth PATH_HEALTH_CHECKING =
      PathHealth._(2, _omitEnumNames ? '' : 'PATH_HEALTH_CHECKING');
  static const PathHealth PATH_HEALTH_REACHABLE =
      PathHealth._(3, _omitEnumNames ? '' : 'PATH_HEALTH_REACHABLE');
  static const PathHealth PATH_HEALTH_UNREACHABLE =
      PathHealth._(4, _omitEnumNames ? '' : 'PATH_HEALTH_UNREACHABLE');

  static const $core.List<PathHealth> values = <PathHealth>[
    PATH_HEALTH_UNSPECIFIED,
    PATH_HEALTH_UNKNOWN,
    PATH_HEALTH_CHECKING,
    PATH_HEALTH_REACHABLE,
    PATH_HEALTH_UNREACHABLE,
  ];

  static final $core.List<PathHealth?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static PathHealth? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const PathHealth._(super.value, super.name);
}

class SessionState extends $pb.ProtobufEnum {
  static const SessionState SESSION_STATE_UNSPECIFIED =
      SessionState._(0, _omitEnumNames ? '' : 'SESSION_STATE_UNSPECIFIED');
  static const SessionState SESSION_STATE_NOT_AUTHENTICATED = SessionState._(
      1, _omitEnumNames ? '' : 'SESSION_STATE_NOT_AUTHENTICATED');
  static const SessionState SESSION_STATE_ACTIVE =
      SessionState._(2, _omitEnumNames ? '' : 'SESSION_STATE_ACTIVE');
  static const SessionState SESSION_STATE_EXPIRING =
      SessionState._(3, _omitEnumNames ? '' : 'SESSION_STATE_EXPIRING');
  static const SessionState SESSION_STATE_EXPIRED =
      SessionState._(4, _omitEnumNames ? '' : 'SESSION_STATE_EXPIRED');
  static const SessionState SESSION_STATE_RENEWING =
      SessionState._(5, _omitEnumNames ? '' : 'SESSION_STATE_RENEWING');

  static const $core.List<SessionState> values = <SessionState>[
    SESSION_STATE_UNSPECIFIED,
    SESSION_STATE_NOT_AUTHENTICATED,
    SESSION_STATE_ACTIVE,
    SESSION_STATE_EXPIRING,
    SESSION_STATE_EXPIRED,
    SESSION_STATE_RENEWING,
  ];

  static final $core.List<SessionState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static SessionState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const SessionState._(super.value, super.name);
}

class EnrollmentMode extends $pb.ProtobufEnum {
  static const EnrollmentMode ENROLLMENT_MODE_UNSPECIFIED =
      EnrollmentMode._(0, _omitEnumNames ? '' : 'ENROLLMENT_MODE_UNSPECIFIED');
  static const EnrollmentMode ENROLLMENT_MODE_WORKSTATION =
      EnrollmentMode._(1, _omitEnumNames ? '' : 'ENROLLMENT_MODE_WORKSTATION');
  static const EnrollmentMode ENROLLMENT_MODE_SERVER =
      EnrollmentMode._(2, _omitEnumNames ? '' : 'ENROLLMENT_MODE_SERVER');
  static const EnrollmentMode ENROLLMENT_MODE_SUBNET_ROUTER = EnrollmentMode._(
      3, _omitEnumNames ? '' : 'ENROLLMENT_MODE_SUBNET_ROUTER');
  static const EnrollmentMode ENROLLMENT_MODE_INTERACTIVE =
      EnrollmentMode._(4, _omitEnumNames ? '' : 'ENROLLMENT_MODE_INTERACTIVE');

  static const $core.List<EnrollmentMode> values = <EnrollmentMode>[
    ENROLLMENT_MODE_UNSPECIFIED,
    ENROLLMENT_MODE_WORKSTATION,
    ENROLLMENT_MODE_SERVER,
    ENROLLMENT_MODE_SUBNET_ROUTER,
    ENROLLMENT_MODE_INTERACTIVE,
  ];

  static final $core.List<EnrollmentMode?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static EnrollmentMode? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const EnrollmentMode._(super.value, super.name);
}

class ProfileState extends $pb.ProtobufEnum {
  static const ProfileState PROFILE_STATE_UNSPECIFIED =
      ProfileState._(0, _omitEnumNames ? '' : 'PROFILE_STATE_UNSPECIFIED');
  static const ProfileState PROFILE_STATE_EMPTY =
      ProfileState._(1, _omitEnumNames ? '' : 'PROFILE_STATE_EMPTY');
  static const ProfileState PROFILE_STATE_REGISTERED =
      ProfileState._(2, _omitEnumNames ? '' : 'PROFILE_STATE_REGISTERED');
  static const ProfileState PROFILE_STATE_NEEDS_LOGIN =
      ProfileState._(3, _omitEnumNames ? '' : 'PROFILE_STATE_NEEDS_LOGIN');
  static const ProfileState PROFILE_STATE_NEEDS_APPROVAL =
      ProfileState._(4, _omitEnumNames ? '' : 'PROFILE_STATE_NEEDS_APPROVAL');
  static const ProfileState PROFILE_STATE_BLOCKED =
      ProfileState._(5, _omitEnumNames ? '' : 'PROFILE_STATE_BLOCKED');

  static const $core.List<ProfileState> values = <ProfileState>[
    PROFILE_STATE_UNSPECIFIED,
    PROFILE_STATE_EMPTY,
    PROFILE_STATE_REGISTERED,
    PROFILE_STATE_NEEDS_LOGIN,
    PROFILE_STATE_NEEDS_APPROVAL,
    PROFILE_STATE_BLOCKED,
  ];

  static final $core.List<ProfileState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static ProfileState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ProfileState._(super.value, super.name);
}

/// 003 enrollment projection: never exports native request/poll/access/renewal
/// credentials, PKCE verifier, provider user code or device private material.
class EnrollmentPhase extends $pb.ProtobufEnum {
  static const EnrollmentPhase ENROLLMENT_PHASE_UNSPECIFIED = EnrollmentPhase._(
      0, _omitEnumNames ? '' : 'ENROLLMENT_PHASE_UNSPECIFIED');
  static const EnrollmentPhase ENROLLMENT_PHASE_AWAITING_LOGIN =
      EnrollmentPhase._(
          1, _omitEnumNames ? '' : 'ENROLLMENT_PHASE_AWAITING_LOGIN');
  static const EnrollmentPhase ENROLLMENT_PHASE_CHOOSING_CONTEXT =
      EnrollmentPhase._(
          2, _omitEnumNames ? '' : 'ENROLLMENT_PHASE_CHOOSING_CONTEXT');
  static const EnrollmentPhase ENROLLMENT_PHASE_REGISTERING = EnrollmentPhase._(
      3, _omitEnumNames ? '' : 'ENROLLMENT_PHASE_REGISTERING');
  static const EnrollmentPhase ENROLLMENT_PHASE_PENDING_APPROVAL =
      EnrollmentPhase._(
          4, _omitEnumNames ? '' : 'ENROLLMENT_PHASE_PENDING_APPROVAL');
  static const EnrollmentPhase ENROLLMENT_PHASE_COMPLETING =
      EnrollmentPhase._(5, _omitEnumNames ? '' : 'ENROLLMENT_PHASE_COMPLETING');
  static const EnrollmentPhase ENROLLMENT_PHASE_REGISTERED =
      EnrollmentPhase._(6, _omitEnumNames ? '' : 'ENROLLMENT_PHASE_REGISTERED');
  static const EnrollmentPhase ENROLLMENT_PHASE_DENIED =
      EnrollmentPhase._(7, _omitEnumNames ? '' : 'ENROLLMENT_PHASE_DENIED');
  static const EnrollmentPhase ENROLLMENT_PHASE_CANCELLED =
      EnrollmentPhase._(8, _omitEnumNames ? '' : 'ENROLLMENT_PHASE_CANCELLED');
  static const EnrollmentPhase ENROLLMENT_PHASE_EXPIRED =
      EnrollmentPhase._(9, _omitEnumNames ? '' : 'ENROLLMENT_PHASE_EXPIRED');

  static const $core.List<EnrollmentPhase> values = <EnrollmentPhase>[
    ENROLLMENT_PHASE_UNSPECIFIED,
    ENROLLMENT_PHASE_AWAITING_LOGIN,
    ENROLLMENT_PHASE_CHOOSING_CONTEXT,
    ENROLLMENT_PHASE_REGISTERING,
    ENROLLMENT_PHASE_PENDING_APPROVAL,
    ENROLLMENT_PHASE_COMPLETING,
    ENROLLMENT_PHASE_REGISTERED,
    ENROLLMENT_PHASE_DENIED,
    ENROLLMENT_PHASE_CANCELLED,
    ENROLLMENT_PHASE_EXPIRED,
  ];

  static final $core.List<EnrollmentPhase?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 9);
  static EnrollmentPhase? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const EnrollmentPhase._(super.value, super.name);
}

class EnrollmentCertainty extends $pb.ProtobufEnum {
  static const EnrollmentCertainty ENROLLMENT_CERTAINTY_UNSPECIFIED =
      EnrollmentCertainty._(
          0, _omitEnumNames ? '' : 'ENROLLMENT_CERTAINTY_UNSPECIFIED');
  static const EnrollmentCertainty ENROLLMENT_CERTAINTY_KNOWN =
      EnrollmentCertainty._(
          1, _omitEnumNames ? '' : 'ENROLLMENT_CERTAINTY_KNOWN');
  static const EnrollmentCertainty ENROLLMENT_CERTAINTY_UNCERTAIN =
      EnrollmentCertainty._(
          2, _omitEnumNames ? '' : 'ENROLLMENT_CERTAINTY_UNCERTAIN');

  static const $core.List<EnrollmentCertainty> values = <EnrollmentCertainty>[
    ENROLLMENT_CERTAINTY_UNSPECIFIED,
    ENROLLMENT_CERTAINTY_KNOWN,
    ENROLLMENT_CERTAINTY_UNCERTAIN,
  ];

  static final $core.List<EnrollmentCertainty?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static EnrollmentCertainty? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const EnrollmentCertainty._(super.value, super.name);
}

class ConnectionPhase extends $pb.ProtobufEnum {
  static const ConnectionPhase CONNECTION_PHASE_UNSPECIFIED = ConnectionPhase._(
      0, _omitEnumNames ? '' : 'CONNECTION_PHASE_UNSPECIFIED');
  static const ConnectionPhase CONNECTION_PHASE_DISCONNECTED =
      ConnectionPhase._(
          1, _omitEnumNames ? '' : 'CONNECTION_PHASE_DISCONNECTED');
  static const ConnectionPhase CONNECTION_PHASE_CONNECTING =
      ConnectionPhase._(2, _omitEnumNames ? '' : 'CONNECTION_PHASE_CONNECTING');
  static const ConnectionPhase CONNECTION_PHASE_CONNECTED =
      ConnectionPhase._(3, _omitEnumNames ? '' : 'CONNECTION_PHASE_CONNECTED');
  static const ConnectionPhase CONNECTION_PHASE_DISCONNECTING =
      ConnectionPhase._(
          4, _omitEnumNames ? '' : 'CONNECTION_PHASE_DISCONNECTING');

  /// A sole-node tunnel is applied under current authority. Status.peer_count
  /// must be zero. This is not CONNECTED evidence for an authenticated peer path.
  static const ConnectionPhase CONNECTION_PHASE_LOCAL_READY = ConnectionPhase._(
      5, _omitEnumNames ? '' : 'CONNECTION_PHASE_LOCAL_READY');

  static const $core.List<ConnectionPhase> values = <ConnectionPhase>[
    CONNECTION_PHASE_UNSPECIFIED,
    CONNECTION_PHASE_DISCONNECTED,
    CONNECTION_PHASE_CONNECTING,
    CONNECTION_PHASE_CONNECTED,
    CONNECTION_PHASE_DISCONNECTING,
    CONNECTION_PHASE_LOCAL_READY,
  ];

  static final $core.List<ConnectionPhase?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static ConnectionPhase? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ConnectionPhase._(super.value, super.name);
}

/// The purpose is immutable for a persisted login request. Recovery consent is
/// temporary authority for an existing protected identity-migration capsule; it
/// neither registers a Node nor makes its actor the profile's original user.
class SessionLoginPurpose extends $pb.ProtobufEnum {
  static const SessionLoginPurpose SESSION_LOGIN_PURPOSE_UNSPECIFIED =
      SessionLoginPurpose._(
          0, _omitEnumNames ? '' : 'SESSION_LOGIN_PURPOSE_UNSPECIFIED');
  static const SessionLoginPurpose SESSION_LOGIN_PURPOSE_USER_SESSION =
      SessionLoginPurpose._(
          1, _omitEnumNames ? '' : 'SESSION_LOGIN_PURPOSE_USER_SESSION');
  static const SessionLoginPurpose SESSION_LOGIN_PURPOSE_IDENTITY_RECOVERY =
      SessionLoginPurpose._(
          2, _omitEnumNames ? '' : 'SESSION_LOGIN_PURPOSE_IDENTITY_RECOVERY');

  static const $core.List<SessionLoginPurpose> values = <SessionLoginPurpose>[
    SESSION_LOGIN_PURPOSE_UNSPECIFIED,
    SESSION_LOGIN_PURPOSE_USER_SESSION,
    SESSION_LOGIN_PURPOSE_IDENTITY_RECOVERY,
  ];

  static final $core.List<SessionLoginPurpose?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static SessionLoginPurpose? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const SessionLoginPurpose._(super.value, super.name);
}

/// Explicit native login. Neither purpose creates a Node, replaces enrollment
/// identity, applies a map or implies successful Node credential renewal.
class SessionLoginPhase extends $pb.ProtobufEnum {
  static const SessionLoginPhase SESSION_LOGIN_PHASE_UNSPECIFIED =
      SessionLoginPhase._(
          0, _omitEnumNames ? '' : 'SESSION_LOGIN_PHASE_UNSPECIFIED');
  static const SessionLoginPhase SESSION_LOGIN_PHASE_PREPARING =
      SessionLoginPhase._(
          1, _omitEnumNames ? '' : 'SESSION_LOGIN_PHASE_PREPARING');
  static const SessionLoginPhase SESSION_LOGIN_PHASE_AWAITING_CONFIRMATION =
      SessionLoginPhase._(
          2, _omitEnumNames ? '' : 'SESSION_LOGIN_PHASE_AWAITING_CONFIRMATION');
  static const SessionLoginPhase SESSION_LOGIN_PHASE_SUCCEEDED =
      SessionLoginPhase._(
          3, _omitEnumNames ? '' : 'SESSION_LOGIN_PHASE_SUCCEEDED');
  static const SessionLoginPhase SESSION_LOGIN_PHASE_DENIED =
      SessionLoginPhase._(
          4, _omitEnumNames ? '' : 'SESSION_LOGIN_PHASE_DENIED');
  static const SessionLoginPhase SESSION_LOGIN_PHASE_EXPIRED =
      SessionLoginPhase._(
          5, _omitEnumNames ? '' : 'SESSION_LOGIN_PHASE_EXPIRED');
  static const SessionLoginPhase SESSION_LOGIN_PHASE_FAILED =
      SessionLoginPhase._(
          6, _omitEnumNames ? '' : 'SESSION_LOGIN_PHASE_FAILED');
  static const SessionLoginPhase SESSION_LOGIN_PHASE_UNCERTAIN =
      SessionLoginPhase._(
          7, _omitEnumNames ? '' : 'SESSION_LOGIN_PHASE_UNCERTAIN');

  static const $core.List<SessionLoginPhase> values = <SessionLoginPhase>[
    SESSION_LOGIN_PHASE_UNSPECIFIED,
    SESSION_LOGIN_PHASE_PREPARING,
    SESSION_LOGIN_PHASE_AWAITING_CONFIRMATION,
    SESSION_LOGIN_PHASE_SUCCEEDED,
    SESSION_LOGIN_PHASE_DENIED,
    SESSION_LOGIN_PHASE_EXPIRED,
    SESSION_LOGIN_PHASE_FAILED,
    SESSION_LOGIN_PHASE_UNCERTAIN,
  ];

  static final $core.List<SessionLoginPhase?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 7);
  static SessionLoginPhase? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const SessionLoginPhase._(super.value, super.name);
}

/// Public observation only: no raw profile, obfuscation key, nonce or network
/// fingerprint. A selected transport is not evidence of application availability.
class TransportSearchState extends $pb.ProtobufEnum {
  static const TransportSearchState TRANSPORT_SEARCH_STATE_UNSPECIFIED =
      TransportSearchState._(
          0, _omitEnumNames ? '' : 'TRANSPORT_SEARCH_STATE_UNSPECIFIED');
  static const TransportSearchState TRANSPORT_SEARCH_STATE_IDLE =
      TransportSearchState._(
          1, _omitEnumNames ? '' : 'TRANSPORT_SEARCH_STATE_IDLE');
  static const TransportSearchState TRANSPORT_SEARCH_STATE_SEARCHING =
      TransportSearchState._(
          2, _omitEnumNames ? '' : 'TRANSPORT_SEARCH_STATE_SEARCHING');
  static const TransportSearchState TRANSPORT_SEARCH_STATE_BACKOFF =
      TransportSearchState._(
          3, _omitEnumNames ? '' : 'TRANSPORT_SEARCH_STATE_BACKOFF');
  static const TransportSearchState TRANSPORT_SEARCH_STATE_UNSUPPORTED =
      TransportSearchState._(
          4, _omitEnumNames ? '' : 'TRANSPORT_SEARCH_STATE_UNSUPPORTED');
  static const TransportSearchState TRANSPORT_SEARCH_STATE_EXHAUSTED =
      TransportSearchState._(
          5, _omitEnumNames ? '' : 'TRANSPORT_SEARCH_STATE_EXHAUSTED');

  static const $core.List<TransportSearchState> values = <TransportSearchState>[
    TRANSPORT_SEARCH_STATE_UNSPECIFIED,
    TRANSPORT_SEARCH_STATE_IDLE,
    TRANSPORT_SEARCH_STATE_SEARCHING,
    TRANSPORT_SEARCH_STATE_BACKOFF,
    TRANSPORT_SEARCH_STATE_UNSUPPORTED,
    TRANSPORT_SEARCH_STATE_EXHAUSTED,
  ];

  static final $core.List<TransportSearchState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static TransportSearchState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const TransportSearchState._(super.value, super.name);
}

class DirectExchangeState extends $pb.ProtobufEnum {
  static const DirectExchangeState DIRECT_EXCHANGE_STATE_UNSPECIFIED =
      DirectExchangeState._(
          0, _omitEnumNames ? '' : 'DIRECT_EXCHANGE_STATE_UNSPECIFIED');
  static const DirectExchangeState DIRECT_EXCHANGE_STATE_AWAITING_REPLY =
      DirectExchangeState._(
          1, _omitEnumNames ? '' : 'DIRECT_EXCHANGE_STATE_AWAITING_REPLY');
  static const DirectExchangeState DIRECT_EXCHANGE_STATE_CONFIRMED =
      DirectExchangeState._(
          2, _omitEnumNames ? '' : 'DIRECT_EXCHANGE_STATE_CONFIRMED');

  static const $core.List<DirectExchangeState> values = <DirectExchangeState>[
    DIRECT_EXCHANGE_STATE_UNSPECIFIED,
    DIRECT_EXCHANGE_STATE_AWAITING_REPLY,
    DIRECT_EXCHANGE_STATE_CONFIRMED,
  ];

  static final $core.List<DirectExchangeState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static DirectExchangeState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const DirectExchangeState._(super.value, super.name);
}

class LinkState extends $pb.ProtobufEnum {
  static const LinkState LINK_STATE_UNSPECIFIED =
      LinkState._(0, _omitEnumNames ? '' : 'LINK_STATE_UNSPECIFIED');
  static const LinkState LINK_STATE_DISCONNECTED =
      LinkState._(1, _omitEnumNames ? '' : 'LINK_STATE_DISCONNECTED');
  static const LinkState LINK_STATE_CONNECTING =
      LinkState._(2, _omitEnumNames ? '' : 'LINK_STATE_CONNECTING');
  static const LinkState LINK_STATE_CHECKING =
      LinkState._(3, _omitEnumNames ? '' : 'LINK_STATE_CHECKING');
  static const LinkState LINK_STATE_CONNECTED =
      LinkState._(4, _omitEnumNames ? '' : 'LINK_STATE_CONNECTED');
  static const LinkState LINK_STATE_RECONNECTING =
      LinkState._(5, _omitEnumNames ? '' : 'LINK_STATE_RECONNECTING');

  static const $core.List<LinkState> values = <LinkState>[
    LINK_STATE_UNSPECIFIED,
    LINK_STATE_DISCONNECTED,
    LINK_STATE_CONNECTING,
    LINK_STATE_CHECKING,
    LINK_STATE_CONNECTED,
    LINK_STATE_RECONNECTING,
  ];

  static final $core.List<LinkState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static LinkState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const LinkState._(super.value, super.name);
}

class DnsApplyState extends $pb.ProtobufEnum {
  static const DnsApplyState DNS_APPLY_STATE_UNSPECIFIED =
      DnsApplyState._(0, _omitEnumNames ? '' : 'DNS_APPLY_STATE_UNSPECIFIED');
  static const DnsApplyState DNS_APPLY_STATE_PENDING =
      DnsApplyState._(1, _omitEnumNames ? '' : 'DNS_APPLY_STATE_PENDING');
  static const DnsApplyState DNS_APPLY_STATE_APPLIED =
      DnsApplyState._(2, _omitEnumNames ? '' : 'DNS_APPLY_STATE_APPLIED');
  static const DnsApplyState DNS_APPLY_STATE_FAILED =
      DnsApplyState._(3, _omitEnumNames ? '' : 'DNS_APPLY_STATE_FAILED');
  static const DnsApplyState DNS_APPLY_STATE_WITHDRAWN =
      DnsApplyState._(4, _omitEnumNames ? '' : 'DNS_APPLY_STATE_WITHDRAWN');

  static const $core.List<DnsApplyState> values = <DnsApplyState>[
    DNS_APPLY_STATE_UNSPECIFIED,
    DNS_APPLY_STATE_PENDING,
    DNS_APPLY_STATE_APPLIED,
    DNS_APPLY_STATE_FAILED,
    DNS_APPLY_STATE_WITHDRAWN,
  ];

  static final $core.List<DnsApplyState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static DnsApplyState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const DnsApplyState._(super.value, super.name);
}

class DnsApplyFailure extends $pb.ProtobufEnum {
  static const DnsApplyFailure DNS_APPLY_FAILURE_UNSPECIFIED =
      DnsApplyFailure._(
          0, _omitEnumNames ? '' : 'DNS_APPLY_FAILURE_UNSPECIFIED');
  static const DnsApplyFailure DNS_APPLY_FAILURE_UNSUPPORTED =
      DnsApplyFailure._(
          1, _omitEnumNames ? '' : 'DNS_APPLY_FAILURE_UNSUPPORTED');
  static const DnsApplyFailure DNS_APPLY_FAILURE_INVALID_ASSIGNMENT =
      DnsApplyFailure._(
          2, _omitEnumNames ? '' : 'DNS_APPLY_FAILURE_INVALID_ASSIGNMENT');
  static const DnsApplyFailure DNS_APPLY_FAILURE_OS_APPLY =
      DnsApplyFailure._(3, _omitEnumNames ? '' : 'DNS_APPLY_FAILURE_OS_APPLY');
  static const DnsApplyFailure DNS_APPLY_FAILURE_OS_CLEANUP = DnsApplyFailure._(
      4, _omitEnumNames ? '' : 'DNS_APPLY_FAILURE_OS_CLEANUP');

  static const $core.List<DnsApplyFailure> values = <DnsApplyFailure>[
    DNS_APPLY_FAILURE_UNSPECIFIED,
    DNS_APPLY_FAILURE_UNSUPPORTED,
    DNS_APPLY_FAILURE_INVALID_ASSIGNMENT,
    DNS_APPLY_FAILURE_OS_APPLY,
    DNS_APPLY_FAILURE_OS_CLEANUP,
  ];

  static final $core.List<DnsApplyFailure?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static DnsApplyFailure? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const DnsApplyFailure._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');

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
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as $1;

import 'common.pb.dart' as $0;
import 'remote_access.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'remote_access.pbenum.dart';

class RemoteAccessTarget extends $pb.GeneratedMessage {
  factory RemoteAccessTarget({
    $core.String? accountId,
    $core.String? networkId,
    $core.String? nodeId,
    RemoteAccessProtocol? protocol,
    $core.int? port,
  }) {
    final result = create();
    if (accountId != null) result.accountId = accountId;
    if (networkId != null) result.networkId = networkId;
    if (nodeId != null) result.nodeId = nodeId;
    if (protocol != null) result.protocol = protocol;
    if (port != null) result.port = port;
    return result;
  }

  RemoteAccessTarget._();

  factory RemoteAccessTarget.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory RemoteAccessTarget.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RemoteAccessTarget',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'accountId')
    ..aOS(2, _omitFieldNames ? '' : 'networkId')
    ..aOS(3, _omitFieldNames ? '' : 'nodeId')
    ..aE<RemoteAccessProtocol>(4, _omitFieldNames ? '' : 'protocol',
        enumValues: RemoteAccessProtocol.values)
    ..aI(5, _omitFieldNames ? '' : 'port', fieldType: $pb.PbFieldType.OU3)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoteAccessTarget clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoteAccessTarget copyWith(void Function(RemoteAccessTarget) updates) =>
      super.copyWith((message) => updates(message as RemoteAccessTarget))
          as RemoteAccessTarget;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static RemoteAccessTarget create() => RemoteAccessTarget._();
  @$core.override
  RemoteAccessTarget createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static RemoteAccessTarget getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RemoteAccessTarget>(create);
  static RemoteAccessTarget? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get accountId => $_getSZ(0);
  @$pb.TagNumber(1)
  set accountId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAccountId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAccountId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get networkId => $_getSZ(1);
  @$pb.TagNumber(2)
  set networkId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasNetworkId() => $_has(1);
  @$pb.TagNumber(2)
  void clearNetworkId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get nodeId => $_getSZ(2);
  @$pb.TagNumber(3)
  set nodeId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasNodeId() => $_has(2);
  @$pb.TagNumber(3)
  void clearNodeId() => $_clearField(3);

  @$pb.TagNumber(4)
  RemoteAccessProtocol get protocol => $_getN(3);
  @$pb.TagNumber(4)
  set protocol(RemoteAccessProtocol value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasProtocol() => $_has(3);
  @$pb.TagNumber(4)
  void clearProtocol() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.int get port => $_getIZ(4);
  @$pb.TagNumber(5)
  set port($core.int value) => $_setUnsignedInt32(4, value);
  @$pb.TagNumber(5)
  $core.bool hasPort() => $_has(4);
  @$pb.TagNumber(5)
  void clearPort() => $_clearField(5);
}

/// The widget chooses the attempt ID and a separate random 32-byte secret before
/// Prepare. Neither can substitute for the authenticated OS profile owner.
class RemoteAccessView extends $pb.GeneratedMessage {
  factory RemoteAccessView({
    $0.ProfileRef? profile,
    $core.String? attemptId,
    $core.List<$core.int>? viewSecret,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (attemptId != null) result.attemptId = attemptId;
    if (viewSecret != null) result.viewSecret = viewSecret;
    return result;
  }

  RemoteAccessView._();

  factory RemoteAccessView.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory RemoteAccessView.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RemoteAccessView',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$0.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $0.ProfileRef.create)
    ..aOS(2, _omitFieldNames ? '' : 'attemptId')
    ..a<$core.List<$core.int>>(
        3, _omitFieldNames ? '' : 'viewSecret', $pb.PbFieldType.OY)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoteAccessView clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoteAccessView copyWith(void Function(RemoteAccessView) updates) =>
      super.copyWith((message) => updates(message as RemoteAccessView))
          as RemoteAccessView;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static RemoteAccessView create() => RemoteAccessView._();
  @$core.override
  RemoteAccessView createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static RemoteAccessView getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RemoteAccessView>(create);
  static RemoteAccessView? _defaultInstance;

  @$pb.TagNumber(1)
  $0.ProfileRef get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile($0.ProfileRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  $0.ProfileRef ensureProfile() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.String get attemptId => $_getSZ(1);
  @$pb.TagNumber(2)
  set attemptId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAttemptId() => $_has(1);
  @$pb.TagNumber(2)
  void clearAttemptId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.List<$core.int> get viewSecret => $_getN(2);
  @$pb.TagNumber(3)
  set viewSecret($core.List<$core.int> value) => $_setBytes(2, value);
  @$pb.TagNumber(3)
  $core.bool hasViewSecret() => $_has(2);
  @$pb.TagNumber(3)
  void clearViewSecret() => $_clearField(3);
}

class RemoteAccessSnapshot extends $pb.GeneratedMessage {
  factory RemoteAccessSnapshot({
    $core.String? attemptId,
    $core.String? sessionId,
    RemoteAccessTarget? target,
    $core.String? targetServerName,
    RemoteAccessPhase? phase,
    RemoteAccessReason? reason,
    $1.Timestamp? challengeExpiresAt,
    $1.Timestamp? accessUntil,
    $1.Timestamp? closeAcceptedAt,
    $1.Timestamp? stopConfirmedAt,
  }) {
    final result = create();
    if (attemptId != null) result.attemptId = attemptId;
    if (sessionId != null) result.sessionId = sessionId;
    if (target != null) result.target = target;
    if (targetServerName != null) result.targetServerName = targetServerName;
    if (phase != null) result.phase = phase;
    if (reason != null) result.reason = reason;
    if (challengeExpiresAt != null)
      result.challengeExpiresAt = challengeExpiresAt;
    if (accessUntil != null) result.accessUntil = accessUntil;
    if (closeAcceptedAt != null) result.closeAcceptedAt = closeAcceptedAt;
    if (stopConfirmedAt != null) result.stopConfirmedAt = stopConfirmedAt;
    return result;
  }

  RemoteAccessSnapshot._();

  factory RemoteAccessSnapshot.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory RemoteAccessSnapshot.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RemoteAccessSnapshot',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'attemptId')
    ..aOS(2, _omitFieldNames ? '' : 'sessionId')
    ..aOM<RemoteAccessTarget>(3, _omitFieldNames ? '' : 'target',
        subBuilder: RemoteAccessTarget.create)
    ..aOS(4, _omitFieldNames ? '' : 'targetServerName')
    ..aE<RemoteAccessPhase>(5, _omitFieldNames ? '' : 'phase',
        enumValues: RemoteAccessPhase.values)
    ..aE<RemoteAccessReason>(6, _omitFieldNames ? '' : 'reason',
        enumValues: RemoteAccessReason.values)
    ..aOM<$1.Timestamp>(7, _omitFieldNames ? '' : 'challengeExpiresAt',
        subBuilder: $1.Timestamp.create)
    ..aOM<$1.Timestamp>(8, _omitFieldNames ? '' : 'accessUntil',
        subBuilder: $1.Timestamp.create)
    ..aOM<$1.Timestamp>(9, _omitFieldNames ? '' : 'closeAcceptedAt',
        subBuilder: $1.Timestamp.create)
    ..aOM<$1.Timestamp>(10, _omitFieldNames ? '' : 'stopConfirmedAt',
        subBuilder: $1.Timestamp.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoteAccessSnapshot clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoteAccessSnapshot copyWith(void Function(RemoteAccessSnapshot) updates) =>
      super.copyWith((message) => updates(message as RemoteAccessSnapshot))
          as RemoteAccessSnapshot;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static RemoteAccessSnapshot create() => RemoteAccessSnapshot._();
  @$core.override
  RemoteAccessSnapshot createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static RemoteAccessSnapshot getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RemoteAccessSnapshot>(create);
  static RemoteAccessSnapshot? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get attemptId => $_getSZ(0);
  @$pb.TagNumber(1)
  set attemptId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAttemptId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAttemptId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get sessionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set sessionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSessionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearSessionId() => $_clearField(2);

  @$pb.TagNumber(3)
  RemoteAccessTarget get target => $_getN(2);
  @$pb.TagNumber(3)
  set target(RemoteAccessTarget value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasTarget() => $_has(2);
  @$pb.TagNumber(3)
  void clearTarget() => $_clearField(3);
  @$pb.TagNumber(3)
  RemoteAccessTarget ensureTarget() => $_ensure(2);

  @$pb.TagNumber(4)
  $core.String get targetServerName => $_getSZ(3);
  @$pb.TagNumber(4)
  set targetServerName($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasTargetServerName() => $_has(3);
  @$pb.TagNumber(4)
  void clearTargetServerName() => $_clearField(4);

  @$pb.TagNumber(5)
  RemoteAccessPhase get phase => $_getN(4);
  @$pb.TagNumber(5)
  set phase(RemoteAccessPhase value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasPhase() => $_has(4);
  @$pb.TagNumber(5)
  void clearPhase() => $_clearField(5);

  @$pb.TagNumber(6)
  RemoteAccessReason get reason => $_getN(5);
  @$pb.TagNumber(6)
  set reason(RemoteAccessReason value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasReason() => $_has(5);
  @$pb.TagNumber(6)
  void clearReason() => $_clearField(6);

  /// Preparation deadline for AWAITING_STEP_UP and AWAITING_START.
  @$pb.TagNumber(7)
  $1.Timestamp get challengeExpiresAt => $_getN(6);
  @$pb.TagNumber(7)
  set challengeExpiresAt($1.Timestamp value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasChallengeExpiresAt() => $_has(6);
  @$pb.TagNumber(7)
  void clearChallengeExpiresAt() => $_clearField(7);
  @$pb.TagNumber(7)
  $1.Timestamp ensureChallengeExpiresAt() => $_ensure(6);

  @$pb.TagNumber(8)
  $1.Timestamp get accessUntil => $_getN(7);
  @$pb.TagNumber(8)
  set accessUntil($1.Timestamp value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasAccessUntil() => $_has(7);
  @$pb.TagNumber(8)
  void clearAccessUntil() => $_clearField(8);
  @$pb.TagNumber(8)
  $1.Timestamp ensureAccessUntil() => $_ensure(7);

  @$pb.TagNumber(9)
  $1.Timestamp get closeAcceptedAt => $_getN(8);
  @$pb.TagNumber(9)
  set closeAcceptedAt($1.Timestamp value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasCloseAcceptedAt() => $_has(8);
  @$pb.TagNumber(9)
  void clearCloseAcceptedAt() => $_clearField(9);
  @$pb.TagNumber(9)
  $1.Timestamp ensureCloseAcceptedAt() => $_ensure(8);

  @$pb.TagNumber(10)
  $1.Timestamp get stopConfirmedAt => $_getN(9);
  @$pb.TagNumber(10)
  set stopConfirmedAt($1.Timestamp value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasStopConfirmedAt() => $_has(9);
  @$pb.TagNumber(10)
  void clearStopConfirmedAt() => $_clearField(10);
  @$pb.TagNumber(10)
  $1.Timestamp ensureStopConfirmedAt() => $_ensure(9);
}

class ListRemoteAccessOptionsRequest extends $pb.GeneratedMessage {
  factory ListRemoteAccessOptionsRequest({
    $0.ProfileRef? profile,
    $core.String? targetNodeId,
    $core.String? pageToken,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (targetNodeId != null) result.targetNodeId = targetNodeId;
    if (pageToken != null) result.pageToken = pageToken;
    return result;
  }

  ListRemoteAccessOptionsRequest._();

  factory ListRemoteAccessOptionsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListRemoteAccessOptionsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListRemoteAccessOptionsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$0.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $0.ProfileRef.create)
    ..aOS(2, _omitFieldNames ? '' : 'targetNodeId')
    ..aOS(3, _omitFieldNames ? '' : 'pageToken')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListRemoteAccessOptionsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListRemoteAccessOptionsRequest copyWith(
          void Function(ListRemoteAccessOptionsRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ListRemoteAccessOptionsRequest))
          as ListRemoteAccessOptionsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListRemoteAccessOptionsRequest create() =>
      ListRemoteAccessOptionsRequest._();
  @$core.override
  ListRemoteAccessOptionsRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListRemoteAccessOptionsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListRemoteAccessOptionsRequest>(create);
  static ListRemoteAccessOptionsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $0.ProfileRef get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile($0.ProfileRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  $0.ProfileRef ensureProfile() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.String get targetNodeId => $_getSZ(1);
  @$pb.TagNumber(2)
  set targetNodeId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTargetNodeId() => $_has(1);
  @$pb.TagNumber(2)
  void clearTargetNodeId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get pageToken => $_getSZ(2);
  @$pb.TagNumber(3)
  set pageToken($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPageToken() => $_has(2);
  @$pb.TagNumber(3)
  void clearPageToken() => $_clearField(3);
}

class ListRemoteAccessOptionsResponse extends $pb.GeneratedMessage {
  factory ListRemoteAccessOptionsResponse({
    $core.Iterable<RemoteAccessTarget>? options,
    $core.String? nextPageToken,
  }) {
    final result = create();
    if (options != null) result.options.addAll(options);
    if (nextPageToken != null) result.nextPageToken = nextPageToken;
    return result;
  }

  ListRemoteAccessOptionsResponse._();

  factory ListRemoteAccessOptionsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListRemoteAccessOptionsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListRemoteAccessOptionsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..pPM<RemoteAccessTarget>(1, _omitFieldNames ? '' : 'options',
        subBuilder: RemoteAccessTarget.create)
    ..aOS(2, _omitFieldNames ? '' : 'nextPageToken')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListRemoteAccessOptionsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListRemoteAccessOptionsResponse copyWith(
          void Function(ListRemoteAccessOptionsResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListRemoteAccessOptionsResponse))
          as ListRemoteAccessOptionsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListRemoteAccessOptionsResponse create() =>
      ListRemoteAccessOptionsResponse._();
  @$core.override
  ListRemoteAccessOptionsResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListRemoteAccessOptionsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListRemoteAccessOptionsResponse>(
          create);
  static ListRemoteAccessOptionsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<RemoteAccessTarget> get options => $_getList(0);

  @$pb.TagNumber(2)
  $core.String get nextPageToken => $_getSZ(1);
  @$pb.TagNumber(2)
  set nextPageToken($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasNextPageToken() => $_has(1);
  @$pb.TagNumber(2)
  void clearNextPageToken() => $_clearField(2);
}

class PrepareRemoteAccessRequest extends $pb.GeneratedMessage {
  factory PrepareRemoteAccessRequest({
    RemoteAccessView? view,
    $0.MutationContext? mutation,
    RemoteAccessTarget? target,
    $1.Timestamp? requestedAccessUntil,
  }) {
    final result = create();
    if (view != null) result.view = view;
    if (mutation != null) result.mutation = mutation;
    if (target != null) result.target = target;
    if (requestedAccessUntil != null)
      result.requestedAccessUntil = requestedAccessUntil;
    return result;
  }

  PrepareRemoteAccessRequest._();

  factory PrepareRemoteAccessRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory PrepareRemoteAccessRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PrepareRemoteAccessRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<RemoteAccessView>(1, _omitFieldNames ? '' : 'view',
        subBuilder: RemoteAccessView.create)
    ..aOM<$0.MutationContext>(2, _omitFieldNames ? '' : 'mutation',
        subBuilder: $0.MutationContext.create)
    ..aOM<RemoteAccessTarget>(3, _omitFieldNames ? '' : 'target',
        subBuilder: RemoteAccessTarget.create)
    ..aOM<$1.Timestamp>(4, _omitFieldNames ? '' : 'requestedAccessUntil',
        subBuilder: $1.Timestamp.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PrepareRemoteAccessRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PrepareRemoteAccessRequest copyWith(
          void Function(PrepareRemoteAccessRequest) updates) =>
      super.copyWith(
              (message) => updates(message as PrepareRemoteAccessRequest))
          as PrepareRemoteAccessRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static PrepareRemoteAccessRequest create() => PrepareRemoteAccessRequest._();
  @$core.override
  PrepareRemoteAccessRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static PrepareRemoteAccessRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PrepareRemoteAccessRequest>(create);
  static PrepareRemoteAccessRequest? _defaultInstance;

  @$pb.TagNumber(1)
  RemoteAccessView get view => $_getN(0);
  @$pb.TagNumber(1)
  set view(RemoteAccessView value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasView() => $_has(0);
  @$pb.TagNumber(1)
  void clearView() => $_clearField(1);
  @$pb.TagNumber(1)
  RemoteAccessView ensureView() => $_ensure(0);

  @$pb.TagNumber(2)
  $0.MutationContext get mutation => $_getN(1);
  @$pb.TagNumber(2)
  set mutation($0.MutationContext value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasMutation() => $_has(1);
  @$pb.TagNumber(2)
  void clearMutation() => $_clearField(2);
  @$pb.TagNumber(2)
  $0.MutationContext ensureMutation() => $_ensure(1);

  @$pb.TagNumber(3)
  RemoteAccessTarget get target => $_getN(2);
  @$pb.TagNumber(3)
  set target(RemoteAccessTarget value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasTarget() => $_has(2);
  @$pb.TagNumber(3)
  void clearTarget() => $_clearField(3);
  @$pb.TagNumber(3)
  RemoteAccessTarget ensureTarget() => $_ensure(2);

  @$pb.TagNumber(4)
  $1.Timestamp get requestedAccessUntil => $_getN(3);
  @$pb.TagNumber(4)
  set requestedAccessUntil($1.Timestamp value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasRequestedAccessUntil() => $_has(3);
  @$pb.TagNumber(4)
  void clearRequestedAccessUntil() => $_clearField(4);
  @$pb.TagNumber(4)
  $1.Timestamp ensureRequestedAccessUntil() => $_ensure(3);
}

class PrepareRemoteAccessResponse extends $pb.GeneratedMessage {
  factory PrepareRemoteAccessResponse({
    RemoteAccessSnapshot? attempt,
  }) {
    final result = create();
    if (attempt != null) result.attempt = attempt;
    return result;
  }

  PrepareRemoteAccessResponse._();

  factory PrepareRemoteAccessResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory PrepareRemoteAccessResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PrepareRemoteAccessResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<RemoteAccessSnapshot>(1, _omitFieldNames ? '' : 'attempt',
        subBuilder: RemoteAccessSnapshot.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PrepareRemoteAccessResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PrepareRemoteAccessResponse copyWith(
          void Function(PrepareRemoteAccessResponse) updates) =>
      super.copyWith(
              (message) => updates(message as PrepareRemoteAccessResponse))
          as PrepareRemoteAccessResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static PrepareRemoteAccessResponse create() =>
      PrepareRemoteAccessResponse._();
  @$core.override
  PrepareRemoteAccessResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static PrepareRemoteAccessResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PrepareRemoteAccessResponse>(create);
  static PrepareRemoteAccessResponse? _defaultInstance;

  @$pb.TagNumber(1)
  RemoteAccessSnapshot get attempt => $_getN(0);
  @$pb.TagNumber(1)
  set attempt(RemoteAccessSnapshot value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasAttempt() => $_has(0);
  @$pb.TagNumber(1)
  void clearAttempt() => $_clearField(1);
  @$pb.TagNumber(1)
  RemoteAccessSnapshot ensureAttempt() => $_ensure(0);
}

class SubmitRemoteAccessCodeRequest extends $pb.GeneratedMessage {
  factory SubmitRemoteAccessCodeRequest({
    RemoteAccessView? view,
    $core.String? totpCode,
  }) {
    final result = create();
    if (view != null) result.view = view;
    if (totpCode != null) result.totpCode = totpCode;
    return result;
  }

  SubmitRemoteAccessCodeRequest._();

  factory SubmitRemoteAccessCodeRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory SubmitRemoteAccessCodeRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SubmitRemoteAccessCodeRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<RemoteAccessView>(1, _omitFieldNames ? '' : 'view',
        subBuilder: RemoteAccessView.create)
    ..aOS(2, _omitFieldNames ? '' : 'totpCode')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubmitRemoteAccessCodeRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubmitRemoteAccessCodeRequest copyWith(
          void Function(SubmitRemoteAccessCodeRequest) updates) =>
      super.copyWith(
              (message) => updates(message as SubmitRemoteAccessCodeRequest))
          as SubmitRemoteAccessCodeRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static SubmitRemoteAccessCodeRequest create() =>
      SubmitRemoteAccessCodeRequest._();
  @$core.override
  SubmitRemoteAccessCodeRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static SubmitRemoteAccessCodeRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SubmitRemoteAccessCodeRequest>(create);
  static SubmitRemoteAccessCodeRequest? _defaultInstance;

  @$pb.TagNumber(1)
  RemoteAccessView get view => $_getN(0);
  @$pb.TagNumber(1)
  set view(RemoteAccessView value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasView() => $_has(0);
  @$pb.TagNumber(1)
  void clearView() => $_clearField(1);
  @$pb.TagNumber(1)
  RemoteAccessView ensureView() => $_ensure(0);

  /// Secret. Forward once to Identity under the initiating native session.
  /// The service obtains the challenge ID from the stored attempt binding.
  @$pb.TagNumber(2)
  $core.String get totpCode => $_getSZ(1);
  @$pb.TagNumber(2)
  set totpCode($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTotpCode() => $_has(1);
  @$pb.TagNumber(2)
  void clearTotpCode() => $_clearField(2);
}

class SubmitRemoteAccessCodeResponse extends $pb.GeneratedMessage {
  factory SubmitRemoteAccessCodeResponse() => create();

  SubmitRemoteAccessCodeResponse._();

  factory SubmitRemoteAccessCodeResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory SubmitRemoteAccessCodeResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SubmitRemoteAccessCodeResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubmitRemoteAccessCodeResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubmitRemoteAccessCodeResponse copyWith(
          void Function(SubmitRemoteAccessCodeResponse) updates) =>
      super.copyWith(
              (message) => updates(message as SubmitRemoteAccessCodeResponse))
          as SubmitRemoteAccessCodeResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static SubmitRemoteAccessCodeResponse create() =>
      SubmitRemoteAccessCodeResponse._();
  @$core.override
  SubmitRemoteAccessCodeResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static SubmitRemoteAccessCodeResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SubmitRemoteAccessCodeResponse>(create);
  static SubmitRemoteAccessCodeResponse? _defaultInstance;
}

class ActivateRemoteAccessRequest extends $pb.GeneratedMessage {
  factory ActivateRemoteAccessRequest({
    RemoteAccessView? view,
  }) {
    final result = create();
    if (view != null) result.view = view;
    return result;
  }

  ActivateRemoteAccessRequest._();

  factory ActivateRemoteAccessRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ActivateRemoteAccessRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ActivateRemoteAccessRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<RemoteAccessView>(1, _omitFieldNames ? '' : 'view',
        subBuilder: RemoteAccessView.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ActivateRemoteAccessRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ActivateRemoteAccessRequest copyWith(
          void Function(ActivateRemoteAccessRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ActivateRemoteAccessRequest))
          as ActivateRemoteAccessRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ActivateRemoteAccessRequest create() =>
      ActivateRemoteAccessRequest._();
  @$core.override
  ActivateRemoteAccessRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ActivateRemoteAccessRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ActivateRemoteAccessRequest>(create);
  static ActivateRemoteAccessRequest? _defaultInstance;

  @$pb.TagNumber(1)
  RemoteAccessView get view => $_getN(0);
  @$pb.TagNumber(1)
  set view(RemoteAccessView value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasView() => $_has(0);
  @$pb.TagNumber(1)
  void clearView() => $_clearField(1);
  @$pb.TagNumber(1)
  RemoteAccessView ensureView() => $_ensure(0);
}

class ActivateRemoteAccessResponse extends $pb.GeneratedMessage {
  factory ActivateRemoteAccessResponse({
    RemoteAccessSnapshot? attempt,
  }) {
    final result = create();
    if (attempt != null) result.attempt = attempt;
    return result;
  }

  ActivateRemoteAccessResponse._();

  factory ActivateRemoteAccessResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ActivateRemoteAccessResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ActivateRemoteAccessResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<RemoteAccessSnapshot>(1, _omitFieldNames ? '' : 'attempt',
        subBuilder: RemoteAccessSnapshot.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ActivateRemoteAccessResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ActivateRemoteAccessResponse copyWith(
          void Function(ActivateRemoteAccessResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ActivateRemoteAccessResponse))
          as ActivateRemoteAccessResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ActivateRemoteAccessResponse create() =>
      ActivateRemoteAccessResponse._();
  @$core.override
  ActivateRemoteAccessResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ActivateRemoteAccessResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ActivateRemoteAccessResponse>(create);
  static ActivateRemoteAccessResponse? _defaultInstance;

  @$pb.TagNumber(1)
  RemoteAccessSnapshot get attempt => $_getN(0);
  @$pb.TagNumber(1)
  set attempt(RemoteAccessSnapshot value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasAttempt() => $_has(0);
  @$pb.TagNumber(1)
  void clearAttempt() => $_clearField(1);
  @$pb.TagNumber(1)
  RemoteAccessSnapshot ensureAttempt() => $_ensure(0);
}

class GetRemoteAccessStateRequest extends $pb.GeneratedMessage {
  factory GetRemoteAccessStateRequest({
    RemoteAccessView? view,
  }) {
    final result = create();
    if (view != null) result.view = view;
    return result;
  }

  GetRemoteAccessStateRequest._();

  factory GetRemoteAccessStateRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetRemoteAccessStateRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetRemoteAccessStateRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<RemoteAccessView>(1, _omitFieldNames ? '' : 'view',
        subBuilder: RemoteAccessView.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetRemoteAccessStateRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetRemoteAccessStateRequest copyWith(
          void Function(GetRemoteAccessStateRequest) updates) =>
      super.copyWith(
              (message) => updates(message as GetRemoteAccessStateRequest))
          as GetRemoteAccessStateRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetRemoteAccessStateRequest create() =>
      GetRemoteAccessStateRequest._();
  @$core.override
  GetRemoteAccessStateRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetRemoteAccessStateRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetRemoteAccessStateRequest>(create);
  static GetRemoteAccessStateRequest? _defaultInstance;

  @$pb.TagNumber(1)
  RemoteAccessView get view => $_getN(0);
  @$pb.TagNumber(1)
  set view(RemoteAccessView value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasView() => $_has(0);
  @$pb.TagNumber(1)
  void clearView() => $_clearField(1);
  @$pb.TagNumber(1)
  RemoteAccessView ensureView() => $_ensure(0);
}

class GetRemoteAccessStateResponse extends $pb.GeneratedMessage {
  factory GetRemoteAccessStateResponse({
    RemoteAccessSnapshot? attempt,
  }) {
    final result = create();
    if (attempt != null) result.attempt = attempt;
    return result;
  }

  GetRemoteAccessStateResponse._();

  factory GetRemoteAccessStateResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetRemoteAccessStateResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetRemoteAccessStateResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<RemoteAccessSnapshot>(1, _omitFieldNames ? '' : 'attempt',
        subBuilder: RemoteAccessSnapshot.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetRemoteAccessStateResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetRemoteAccessStateResponse copyWith(
          void Function(GetRemoteAccessStateResponse) updates) =>
      super.copyWith(
              (message) => updates(message as GetRemoteAccessStateResponse))
          as GetRemoteAccessStateResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetRemoteAccessStateResponse create() =>
      GetRemoteAccessStateResponse._();
  @$core.override
  GetRemoteAccessStateResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetRemoteAccessStateResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetRemoteAccessStateResponse>(create);
  static GetRemoteAccessStateResponse? _defaultInstance;

  @$pb.TagNumber(1)
  RemoteAccessSnapshot get attempt => $_getN(0);
  @$pb.TagNumber(1)
  set attempt(RemoteAccessSnapshot value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasAttempt() => $_has(0);
  @$pb.TagNumber(1)
  void clearAttempt() => $_clearField(1);
  @$pb.TagNumber(1)
  RemoteAccessSnapshot ensureAttempt() => $_ensure(0);
}

class CloseRemoteAccessRequest extends $pb.GeneratedMessage {
  factory CloseRemoteAccessRequest({
    RemoteAccessView? view,
  }) {
    final result = create();
    if (view != null) result.view = view;
    return result;
  }

  CloseRemoteAccessRequest._();

  factory CloseRemoteAccessRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory CloseRemoteAccessRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CloseRemoteAccessRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<RemoteAccessView>(1, _omitFieldNames ? '' : 'view',
        subBuilder: RemoteAccessView.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CloseRemoteAccessRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CloseRemoteAccessRequest copyWith(
          void Function(CloseRemoteAccessRequest) updates) =>
      super.copyWith((message) => updates(message as CloseRemoteAccessRequest))
          as CloseRemoteAccessRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static CloseRemoteAccessRequest create() => CloseRemoteAccessRequest._();
  @$core.override
  CloseRemoteAccessRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static CloseRemoteAccessRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CloseRemoteAccessRequest>(create);
  static CloseRemoteAccessRequest? _defaultInstance;

  @$pb.TagNumber(1)
  RemoteAccessView get view => $_getN(0);
  @$pb.TagNumber(1)
  set view(RemoteAccessView value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasView() => $_has(0);
  @$pb.TagNumber(1)
  void clearView() => $_clearField(1);
  @$pb.TagNumber(1)
  RemoteAccessView ensureView() => $_ensure(0);
}

class CloseRemoteAccessResponse extends $pb.GeneratedMessage {
  factory CloseRemoteAccessResponse({
    RemoteAccessSnapshot? attempt,
  }) {
    final result = create();
    if (attempt != null) result.attempt = attempt;
    return result;
  }

  CloseRemoteAccessResponse._();

  factory CloseRemoteAccessResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory CloseRemoteAccessResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CloseRemoteAccessResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<RemoteAccessSnapshot>(1, _omitFieldNames ? '' : 'attempt',
        subBuilder: RemoteAccessSnapshot.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CloseRemoteAccessResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CloseRemoteAccessResponse copyWith(
          void Function(CloseRemoteAccessResponse) updates) =>
      super.copyWith((message) => updates(message as CloseRemoteAccessResponse))
          as CloseRemoteAccessResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static CloseRemoteAccessResponse create() => CloseRemoteAccessResponse._();
  @$core.override
  CloseRemoteAccessResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static CloseRemoteAccessResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CloseRemoteAccessResponse>(create);
  static CloseRemoteAccessResponse? _defaultInstance;

  @$pb.TagNumber(1)
  RemoteAccessSnapshot get attempt => $_getN(0);
  @$pb.TagNumber(1)
  set attempt(RemoteAccessSnapshot value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasAttempt() => $_has(0);
  @$pb.TagNumber(1)
  void clearAttempt() => $_clearField(1);
  @$pb.TagNumber(1)
  RemoteAccessSnapshot ensureAttempt() => $_ensure(0);
}

enum OpenRemoteAccessStreamRequest_Frame {
  attach,
  data,
  presenceReply,
  loginResult,
  notSet
}

class OpenRemoteAccessStreamRequest extends $pb.GeneratedMessage {
  factory OpenRemoteAccessStreamRequest({
    RemoteAccessView? attach,
    $core.List<$core.int>? data,
    $core.List<$core.int>? presenceReply,
    RemoteAccessLoginResult? loginResult,
  }) {
    final result = create();
    if (attach != null) result.attach = attach;
    if (data != null) result.data = data;
    if (presenceReply != null) result.presenceReply = presenceReply;
    if (loginResult != null) result.loginResult = loginResult;
    return result;
  }

  OpenRemoteAccessStreamRequest._();

  factory OpenRemoteAccessStreamRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory OpenRemoteAccessStreamRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, OpenRemoteAccessStreamRequest_Frame>
      _OpenRemoteAccessStreamRequest_FrameByTag = {
    1: OpenRemoteAccessStreamRequest_Frame.attach,
    2: OpenRemoteAccessStreamRequest_Frame.data,
    3: OpenRemoteAccessStreamRequest_Frame.presenceReply,
    4: OpenRemoteAccessStreamRequest_Frame.loginResult,
    0: OpenRemoteAccessStreamRequest_Frame.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'OpenRemoteAccessStreamRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..oo(0, [1, 2, 3, 4])
    ..aOM<RemoteAccessView>(1, _omitFieldNames ? '' : 'attach',
        subBuilder: RemoteAccessView.create)
    ..a<$core.List<$core.int>>(
        2, _omitFieldNames ? '' : 'data', $pb.PbFieldType.OY)
    ..a<$core.List<$core.int>>(
        3, _omitFieldNames ? '' : 'presenceReply', $pb.PbFieldType.OY)
    ..aE<RemoteAccessLoginResult>(4, _omitFieldNames ? '' : 'loginResult',
        enumValues: RemoteAccessLoginResult.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  OpenRemoteAccessStreamRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  OpenRemoteAccessStreamRequest copyWith(
          void Function(OpenRemoteAccessStreamRequest) updates) =>
      super.copyWith(
              (message) => updates(message as OpenRemoteAccessStreamRequest))
          as OpenRemoteAccessStreamRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static OpenRemoteAccessStreamRequest create() =>
      OpenRemoteAccessStreamRequest._();
  @$core.override
  OpenRemoteAccessStreamRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static OpenRemoteAccessStreamRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<OpenRemoteAccessStreamRequest>(create);
  static OpenRemoteAccessStreamRequest? _defaultInstance;

  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  @$pb.TagNumber(4)
  OpenRemoteAccessStreamRequest_Frame whichFrame() =>
      _OpenRemoteAccessStreamRequest_FrameByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  @$pb.TagNumber(4)
  void clearFrame() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(1)
  RemoteAccessView get attach => $_getN(0);
  @$pb.TagNumber(1)
  set attach(RemoteAccessView value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasAttach() => $_has(0);
  @$pb.TagNumber(1)
  void clearAttach() => $_clearField(1);
  @$pb.TagNumber(1)
  RemoteAccessView ensureAttach() => $_ensure(0);

  /// Ordered bytes from the SSH/RDP/RFB engine. Each frame is 1..65536 bytes.
  @$pb.TagNumber(2)
  $core.List<$core.int> get data => $_getN(1);
  @$pb.TagNumber(2)
  set data($core.List<$core.int> value) => $_setBytes(1, value);
  @$pb.TagNumber(2)
  $core.bool hasData() => $_has(1);
  @$pb.TagNumber(2)
  void clearData() => $_clearField(2);

  /// Echo the outstanding probe on a new heartbeat of this live widget.
  @$pb.TagNumber(3)
  $core.List<$core.int> get presenceReply => $_getN(2);
  @$pb.TagNumber(3)
  set presenceReply($core.List<$core.int> value) => $_setBytes(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPresenceReply() => $_has(2);
  @$pb.TagNumber(3)
  void clearPresenceReply() => $_clearField(3);

  /// Local protocol engine reports completion of target authentication.
  @$pb.TagNumber(4)
  RemoteAccessLoginResult get loginResult => $_getN(3);
  @$pb.TagNumber(4)
  set loginResult(RemoteAccessLoginResult value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasLoginResult() => $_has(3);
  @$pb.TagNumber(4)
  void clearLoginResult() => $_clearField(4);
}

enum OpenRemoteAccessStreamResponse_Frame { state, data, presenceProbe, notSet }

class OpenRemoteAccessStreamResponse extends $pb.GeneratedMessage {
  factory OpenRemoteAccessStreamResponse({
    RemoteAccessSnapshot? state,
    $core.List<$core.int>? data,
    $core.List<$core.int>? presenceProbe,
  }) {
    final result = create();
    if (state != null) result.state = state;
    if (data != null) result.data = data;
    if (presenceProbe != null) result.presenceProbe = presenceProbe;
    return result;
  }

  OpenRemoteAccessStreamResponse._();

  factory OpenRemoteAccessStreamResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory OpenRemoteAccessStreamResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, OpenRemoteAccessStreamResponse_Frame>
      _OpenRemoteAccessStreamResponse_FrameByTag = {
    1: OpenRemoteAccessStreamResponse_Frame.state,
    2: OpenRemoteAccessStreamResponse_Frame.data,
    3: OpenRemoteAccessStreamResponse_Frame.presenceProbe,
    0: OpenRemoteAccessStreamResponse_Frame.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'OpenRemoteAccessStreamResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..oo(0, [1, 2, 3])
    ..aOM<RemoteAccessSnapshot>(1, _omitFieldNames ? '' : 'state',
        subBuilder: RemoteAccessSnapshot.create)
    ..a<$core.List<$core.int>>(
        2, _omitFieldNames ? '' : 'data', $pb.PbFieldType.OY)
    ..a<$core.List<$core.int>>(
        3, _omitFieldNames ? '' : 'presenceProbe', $pb.PbFieldType.OY)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  OpenRemoteAccessStreamResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  OpenRemoteAccessStreamResponse copyWith(
          void Function(OpenRemoteAccessStreamResponse) updates) =>
      super.copyWith(
              (message) => updates(message as OpenRemoteAccessStreamResponse))
          as OpenRemoteAccessStreamResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static OpenRemoteAccessStreamResponse create() =>
      OpenRemoteAccessStreamResponse._();
  @$core.override
  OpenRemoteAccessStreamResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static OpenRemoteAccessStreamResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<OpenRemoteAccessStreamResponse>(create);
  static OpenRemoteAccessStreamResponse? _defaultInstance;

  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  OpenRemoteAccessStreamResponse_Frame whichFrame() =>
      _OpenRemoteAccessStreamResponse_FrameByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  void clearFrame() => $_clearField($_whichOneof(0));

  /// TARGET_LOGIN signals that the scoped target channel is ready. ACTIVE
  /// additionally requires successful authentication by the target service.
  @$pb.TagNumber(1)
  RemoteAccessSnapshot get state => $_getN(0);
  @$pb.TagNumber(1)
  set state(RemoteAccessSnapshot value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasState() => $_has(0);
  @$pb.TagNumber(1)
  void clearState() => $_clearField(1);
  @$pb.TagNumber(1)
  RemoteAccessSnapshot ensureState() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.List<$core.int> get data => $_getN(1);
  @$pb.TagNumber(2)
  set data($core.List<$core.int> value) => $_setBytes(1, value);
  @$pb.TagNumber(2)
  $core.bool hasData() => $_has(1);
  @$pb.TagNumber(2)
  void clearData() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.List<$core.int> get presenceProbe => $_getN(2);
  @$pb.TagNumber(3)
  set presenceProbe($core.List<$core.int> value) => $_setBytes(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPresenceProbe() => $_has(2);
  @$pb.TagNumber(3)
  void clearPresenceProbe() => $_clearField(3);
}

enum WatchRemoteAssistanceRequest_Frame {
  attach,
  decision,
  stop,
  data,
  presenceReply,
  notSet
}

/// One target-side IPC stream per invitation. Bind to the unlocked console SID.
/// Loss of this stream terminates assistance. Never log frames or challenge.
class WatchRemoteAssistanceRequest extends $pb.GeneratedMessage {
  factory WatchRemoteAssistanceRequest({
    $0.ProfileRef? attach,
    RemoteAssistanceDecision? decision,
    $core.bool? stop,
    $core.List<$core.int>? data,
    $core.List<$core.int>? presenceReply,
  }) {
    final result = create();
    if (attach != null) result.attach = attach;
    if (decision != null) result.decision = decision;
    if (stop != null) result.stop = stop;
    if (data != null) result.data = data;
    if (presenceReply != null) result.presenceReply = presenceReply;
    return result;
  }

  WatchRemoteAssistanceRequest._();

  factory WatchRemoteAssistanceRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory WatchRemoteAssistanceRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, WatchRemoteAssistanceRequest_Frame>
      _WatchRemoteAssistanceRequest_FrameByTag = {
    1: WatchRemoteAssistanceRequest_Frame.attach,
    2: WatchRemoteAssistanceRequest_Frame.decision,
    3: WatchRemoteAssistanceRequest_Frame.stop,
    4: WatchRemoteAssistanceRequest_Frame.data,
    5: WatchRemoteAssistanceRequest_Frame.presenceReply,
    0: WatchRemoteAssistanceRequest_Frame.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'WatchRemoteAssistanceRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..oo(0, [1, 2, 3, 4, 5])
    ..aOM<$0.ProfileRef>(1, _omitFieldNames ? '' : 'attach',
        subBuilder: $0.ProfileRef.create)
    ..aOM<RemoteAssistanceDecision>(2, _omitFieldNames ? '' : 'decision',
        subBuilder: RemoteAssistanceDecision.create)
    ..aOB(3, _omitFieldNames ? '' : 'stop')
    ..a<$core.List<$core.int>>(
        4, _omitFieldNames ? '' : 'data', $pb.PbFieldType.OY)
    ..a<$core.List<$core.int>>(
        5, _omitFieldNames ? '' : 'presenceReply', $pb.PbFieldType.OY)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchRemoteAssistanceRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchRemoteAssistanceRequest copyWith(
          void Function(WatchRemoteAssistanceRequest) updates) =>
      super.copyWith(
              (message) => updates(message as WatchRemoteAssistanceRequest))
          as WatchRemoteAssistanceRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static WatchRemoteAssistanceRequest create() =>
      WatchRemoteAssistanceRequest._();
  @$core.override
  WatchRemoteAssistanceRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static WatchRemoteAssistanceRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<WatchRemoteAssistanceRequest>(create);
  static WatchRemoteAssistanceRequest? _defaultInstance;

  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  @$pb.TagNumber(4)
  @$pb.TagNumber(5)
  WatchRemoteAssistanceRequest_Frame whichFrame() =>
      _WatchRemoteAssistanceRequest_FrameByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  @$pb.TagNumber(4)
  @$pb.TagNumber(5)
  void clearFrame() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(1)
  $0.ProfileRef get attach => $_getN(0);
  @$pb.TagNumber(1)
  set attach($0.ProfileRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasAttach() => $_has(0);
  @$pb.TagNumber(1)
  void clearAttach() => $_clearField(1);
  @$pb.TagNumber(1)
  $0.ProfileRef ensureAttach() => $_ensure(0);

  @$pb.TagNumber(2)
  RemoteAssistanceDecision get decision => $_getN(1);
  @$pb.TagNumber(2)
  set decision(RemoteAssistanceDecision value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasDecision() => $_has(1);
  @$pb.TagNumber(2)
  void clearDecision() => $_clearField(2);
  @$pb.TagNumber(2)
  RemoteAssistanceDecision ensureDecision() => $_ensure(1);

  @$pb.TagNumber(3)
  $core.bool get stop => $_getBF(2);
  @$pb.TagNumber(3)
  set stop($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasStop() => $_has(2);
  @$pb.TagNumber(3)
  void clearStop() => $_clearField(3);

  /// RFB server bytes from the interactive desktop, 1..65536 bytes.
  @$pb.TagNumber(4)
  $core.List<$core.int> get data => $_getN(3);
  @$pb.TagNumber(4)
  set data($core.List<$core.int> value) => $_setBytes(3, value);
  @$pb.TagNumber(4)
  $core.bool hasData() => $_has(3);
  @$pb.TagNumber(4)
  void clearData() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.List<$core.int> get presenceReply => $_getN(4);
  @$pb.TagNumber(5)
  set presenceReply($core.List<$core.int> value) => $_setBytes(4, value);
  @$pb.TagNumber(5)
  $core.bool hasPresenceReply() => $_has(4);
  @$pb.TagNumber(5)
  void clearPresenceReply() => $_clearField(5);
}

class RemoteAssistanceInvitation extends $pb.GeneratedMessage {
  factory RemoteAssistanceInvitation({
    $core.String? sessionId,
    $core.String? operatorUserId,
    $core.String? sourceNodeId,
    RemoteAccessProtocol? protocol,
    $1.Timestamp? accessUntil,
    $core.List<$core.int>? challenge,
  }) {
    final result = create();
    if (sessionId != null) result.sessionId = sessionId;
    if (operatorUserId != null) result.operatorUserId = operatorUserId;
    if (sourceNodeId != null) result.sourceNodeId = sourceNodeId;
    if (protocol != null) result.protocol = protocol;
    if (accessUntil != null) result.accessUntil = accessUntil;
    if (challenge != null) result.challenge = challenge;
    return result;
  }

  RemoteAssistanceInvitation._();

  factory RemoteAssistanceInvitation.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory RemoteAssistanceInvitation.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RemoteAssistanceInvitation',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'operatorUserId')
    ..aOS(3, _omitFieldNames ? '' : 'sourceNodeId')
    ..aE<RemoteAccessProtocol>(4, _omitFieldNames ? '' : 'protocol',
        enumValues: RemoteAccessProtocol.values)
    ..aOM<$1.Timestamp>(5, _omitFieldNames ? '' : 'accessUntil',
        subBuilder: $1.Timestamp.create)
    ..a<$core.List<$core.int>>(
        6, _omitFieldNames ? '' : 'challenge', $pb.PbFieldType.OY)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoteAssistanceInvitation clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoteAssistanceInvitation copyWith(
          void Function(RemoteAssistanceInvitation) updates) =>
      super.copyWith(
              (message) => updates(message as RemoteAssistanceInvitation))
          as RemoteAssistanceInvitation;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static RemoteAssistanceInvitation create() => RemoteAssistanceInvitation._();
  @$core.override
  RemoteAssistanceInvitation createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static RemoteAssistanceInvitation getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RemoteAssistanceInvitation>(create);
  static RemoteAssistanceInvitation? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get operatorUserId => $_getSZ(1);
  @$pb.TagNumber(2)
  set operatorUserId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasOperatorUserId() => $_has(1);
  @$pb.TagNumber(2)
  void clearOperatorUserId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get sourceNodeId => $_getSZ(2);
  @$pb.TagNumber(3)
  set sourceNodeId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSourceNodeId() => $_has(2);
  @$pb.TagNumber(3)
  void clearSourceNodeId() => $_clearField(3);

  @$pb.TagNumber(4)
  RemoteAccessProtocol get protocol => $_getN(3);
  @$pb.TagNumber(4)
  set protocol(RemoteAccessProtocol value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasProtocol() => $_has(3);
  @$pb.TagNumber(4)
  void clearProtocol() => $_clearField(4);

  @$pb.TagNumber(5)
  $1.Timestamp get accessUntil => $_getN(4);
  @$pb.TagNumber(5)
  set accessUntil($1.Timestamp value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasAccessUntil() => $_has(4);
  @$pb.TagNumber(5)
  void clearAccessUntil() => $_clearField(5);
  @$pb.TagNumber(5)
  $1.Timestamp ensureAccessUntil() => $_ensure(4);

  @$pb.TagNumber(6)
  $core.List<$core.int> get challenge => $_getN(5);
  @$pb.TagNumber(6)
  set challenge($core.List<$core.int> value) => $_setBytes(5, value);
  @$pb.TagNumber(6)
  $core.bool hasChallenge() => $_has(5);
  @$pb.TagNumber(6)
  void clearChallenge() => $_clearField(6);
}

class RemoteAssistanceDecision extends $pb.GeneratedMessage {
  factory RemoteAssistanceDecision({
    $core.String? sessionId,
    $core.List<$core.int>? challenge,
    RemoteAccessProtocol? acceptedProtocol,
  }) {
    final result = create();
    if (sessionId != null) result.sessionId = sessionId;
    if (challenge != null) result.challenge = challenge;
    if (acceptedProtocol != null) result.acceptedProtocol = acceptedProtocol;
    return result;
  }

  RemoteAssistanceDecision._();

  factory RemoteAssistanceDecision.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory RemoteAssistanceDecision.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RemoteAssistanceDecision',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..a<$core.List<$core.int>>(
        2, _omitFieldNames ? '' : 'challenge', $pb.PbFieldType.OY)
    ..aE<RemoteAccessProtocol>(3, _omitFieldNames ? '' : 'acceptedProtocol',
        enumValues: RemoteAccessProtocol.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoteAssistanceDecision clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoteAssistanceDecision copyWith(
          void Function(RemoteAssistanceDecision) updates) =>
      super.copyWith((message) => updates(message as RemoteAssistanceDecision))
          as RemoteAssistanceDecision;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static RemoteAssistanceDecision create() => RemoteAssistanceDecision._();
  @$core.override
  RemoteAssistanceDecision createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static RemoteAssistanceDecision getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RemoteAssistanceDecision>(create);
  static RemoteAssistanceDecision? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.List<$core.int> get challenge => $_getN(1);
  @$pb.TagNumber(2)
  set challenge($core.List<$core.int> value) => $_setBytes(1, value);
  @$pb.TagNumber(2)
  $core.bool hasChallenge() => $_has(1);
  @$pb.TagNumber(2)
  void clearChallenge() => $_clearField(2);

  /// Must match the invitation exactly. Unspecified means deny.
  @$pb.TagNumber(3)
  RemoteAccessProtocol get acceptedProtocol => $_getN(2);
  @$pb.TagNumber(3)
  set acceptedProtocol(RemoteAccessProtocol value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasAcceptedProtocol() => $_has(2);
  @$pb.TagNumber(3)
  void clearAcceptedProtocol() => $_clearField(3);
}

enum WatchRemoteAssistanceResponse_Frame {
  invitation,
  active,
  data,
  presenceProbe,
  notSet
}

class WatchRemoteAssistanceResponse extends $pb.GeneratedMessage {
  factory WatchRemoteAssistanceResponse({
    RemoteAssistanceInvitation? invitation,
    $core.bool? active,
    $core.List<$core.int>? data,
    $core.List<$core.int>? presenceProbe,
  }) {
    final result = create();
    if (invitation != null) result.invitation = invitation;
    if (active != null) result.active = active;
    if (data != null) result.data = data;
    if (presenceProbe != null) result.presenceProbe = presenceProbe;
    return result;
  }

  WatchRemoteAssistanceResponse._();

  factory WatchRemoteAssistanceResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory WatchRemoteAssistanceResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, WatchRemoteAssistanceResponse_Frame>
      _WatchRemoteAssistanceResponse_FrameByTag = {
    1: WatchRemoteAssistanceResponse_Frame.invitation,
    2: WatchRemoteAssistanceResponse_Frame.active,
    3: WatchRemoteAssistanceResponse_Frame.data,
    4: WatchRemoteAssistanceResponse_Frame.presenceProbe,
    0: WatchRemoteAssistanceResponse_Frame.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'WatchRemoteAssistanceResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..oo(0, [1, 2, 3, 4])
    ..aOM<RemoteAssistanceInvitation>(1, _omitFieldNames ? '' : 'invitation',
        subBuilder: RemoteAssistanceInvitation.create)
    ..aOB(2, _omitFieldNames ? '' : 'active')
    ..a<$core.List<$core.int>>(
        3, _omitFieldNames ? '' : 'data', $pb.PbFieldType.OY)
    ..a<$core.List<$core.int>>(
        4, _omitFieldNames ? '' : 'presenceProbe', $pb.PbFieldType.OY)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchRemoteAssistanceResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchRemoteAssistanceResponse copyWith(
          void Function(WatchRemoteAssistanceResponse) updates) =>
      super.copyWith(
              (message) => updates(message as WatchRemoteAssistanceResponse))
          as WatchRemoteAssistanceResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static WatchRemoteAssistanceResponse create() =>
      WatchRemoteAssistanceResponse._();
  @$core.override
  WatchRemoteAssistanceResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static WatchRemoteAssistanceResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<WatchRemoteAssistanceResponse>(create);
  static WatchRemoteAssistanceResponse? _defaultInstance;

  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  @$pb.TagNumber(4)
  WatchRemoteAssistanceResponse_Frame whichFrame() =>
      _WatchRemoteAssistanceResponse_FrameByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  @$pb.TagNumber(4)
  void clearFrame() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(1)
  RemoteAssistanceInvitation get invitation => $_getN(0);
  @$pb.TagNumber(1)
  set invitation(RemoteAssistanceInvitation value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasInvitation() => $_has(0);
  @$pb.TagNumber(1)
  void clearInvitation() => $_clearField(1);
  @$pb.TagNumber(1)
  RemoteAssistanceInvitation ensureInvitation() => $_ensure(0);

  /// First true starts the visible indicator and permits RFB. False ends it.
  @$pb.TagNumber(2)
  $core.bool get active => $_getBF(1);
  @$pb.TagNumber(2)
  set active($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasActive() => $_has(1);
  @$pb.TagNumber(2)
  void clearActive() => $_clearField(2);

  /// RFB client bytes, 1..65536 bytes. Enforce input rights at the target.
  @$pb.TagNumber(3)
  $core.List<$core.int> get data => $_getN(2);
  @$pb.TagNumber(3)
  set data($core.List<$core.int> value) => $_setBytes(2, value);
  @$pb.TagNumber(3)
  $core.bool hasData() => $_has(2);
  @$pb.TagNumber(3)
  void clearData() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.List<$core.int> get presenceProbe => $_getN(3);
  @$pb.TagNumber(4)
  set presenceProbe($core.List<$core.int> value) => $_setBytes(3, value);
  @$pb.TagNumber(4)
  $core.bool hasPresenceProbe() => $_has(3);
  @$pb.TagNumber(4)
  void clearPresenceProbe() => $_clearField(4);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');

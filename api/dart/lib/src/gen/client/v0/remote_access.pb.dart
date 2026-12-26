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

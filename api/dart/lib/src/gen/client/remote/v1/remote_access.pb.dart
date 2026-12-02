// This is a generated file - do not edit.
//
// Generated from client/remote/v1/remote_access.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

class RemoteAccessAttachment extends $pb.GeneratedMessage {
  factory RemoteAccessAttachment({
    $core.String? sessionId,
    $core.String? streamId,
  }) {
    final result = create();
    if (sessionId != null) result.sessionId = sessionId;
    if (streamId != null) result.streamId = streamId;
    return result;
  }

  RemoteAccessAttachment._();

  factory RemoteAccessAttachment.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory RemoteAccessAttachment.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RemoteAccessAttachment',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'client.remote.v1'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'streamId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoteAccessAttachment clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoteAccessAttachment copyWith(
          void Function(RemoteAccessAttachment) updates) =>
      super.copyWith((message) => updates(message as RemoteAccessAttachment))
          as RemoteAccessAttachment;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static RemoteAccessAttachment create() => RemoteAccessAttachment._();
  @$core.override
  RemoteAccessAttachment createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static RemoteAccessAttachment getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RemoteAccessAttachment>(create);
  static RemoteAccessAttachment? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get streamId => $_getSZ(1);
  @$pb.TagNumber(2)
  set streamId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasStreamId() => $_has(1);
  @$pb.TagNumber(2)
  void clearStreamId() => $_clearField(2);
}

enum ExchangeRemoteAccessRequest_Frame { attach, data, notSet }

class ExchangeRemoteAccessRequest extends $pb.GeneratedMessage {
  factory ExchangeRemoteAccessRequest({
    RemoteAccessAttachment? attach,
    $core.List<$core.int>? data,
  }) {
    final result = create();
    if (attach != null) result.attach = attach;
    if (data != null) result.data = data;
    return result;
  }

  ExchangeRemoteAccessRequest._();

  factory ExchangeRemoteAccessRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ExchangeRemoteAccessRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, ExchangeRemoteAccessRequest_Frame>
      _ExchangeRemoteAccessRequest_FrameByTag = {
    1: ExchangeRemoteAccessRequest_Frame.attach,
    2: ExchangeRemoteAccessRequest_Frame.data,
    0: ExchangeRemoteAccessRequest_Frame.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ExchangeRemoteAccessRequest',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'client.remote.v1'),
      createEmptyInstance: create)
    ..oo(0, [1, 2])
    ..aOM<RemoteAccessAttachment>(1, _omitFieldNames ? '' : 'attach',
        subBuilder: RemoteAccessAttachment.create)
    ..a<$core.List<$core.int>>(
        2, _omitFieldNames ? '' : 'data', $pb.PbFieldType.OY)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ExchangeRemoteAccessRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ExchangeRemoteAccessRequest copyWith(
          void Function(ExchangeRemoteAccessRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ExchangeRemoteAccessRequest))
          as ExchangeRemoteAccessRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ExchangeRemoteAccessRequest create() =>
      ExchangeRemoteAccessRequest._();
  @$core.override
  ExchangeRemoteAccessRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ExchangeRemoteAccessRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ExchangeRemoteAccessRequest>(create);
  static ExchangeRemoteAccessRequest? _defaultInstance;

  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  ExchangeRemoteAccessRequest_Frame whichFrame() =>
      _ExchangeRemoteAccessRequest_FrameByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  void clearFrame() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(1)
  RemoteAccessAttachment get attach => $_getN(0);
  @$pb.TagNumber(1)
  set attach(RemoteAccessAttachment value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasAttach() => $_has(0);
  @$pb.TagNumber(1)
  void clearAttach() => $_clearField(1);
  @$pb.TagNumber(1)
  RemoteAccessAttachment ensureAttach() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.List<$core.int> get data => $_getN(1);
  @$pb.TagNumber(2)
  set data($core.List<$core.int> value) => $_setBytes(1, value);
  @$pb.TagNumber(2)
  $core.bool hasData() => $_has(1);
  @$pb.TagNumber(2)
  void clearData() => $_clearField(2);
}

enum ExchangeRemoteAccessResponse_Frame { ready, data, notSet }

class ExchangeRemoteAccessResponse extends $pb.GeneratedMessage {
  factory ExchangeRemoteAccessResponse({
    RemoteAccessAttachment? ready,
    $core.List<$core.int>? data,
  }) {
    final result = create();
    if (ready != null) result.ready = ready;
    if (data != null) result.data = data;
    return result;
  }

  ExchangeRemoteAccessResponse._();

  factory ExchangeRemoteAccessResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ExchangeRemoteAccessResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, ExchangeRemoteAccessResponse_Frame>
      _ExchangeRemoteAccessResponse_FrameByTag = {
    1: ExchangeRemoteAccessResponse_Frame.ready,
    2: ExchangeRemoteAccessResponse_Frame.data,
    0: ExchangeRemoteAccessResponse_Frame.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ExchangeRemoteAccessResponse',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'client.remote.v1'),
      createEmptyInstance: create)
    ..oo(0, [1, 2])
    ..aOM<RemoteAccessAttachment>(1, _omitFieldNames ? '' : 'ready',
        subBuilder: RemoteAccessAttachment.create)
    ..a<$core.List<$core.int>>(
        2, _omitFieldNames ? '' : 'data', $pb.PbFieldType.OY)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ExchangeRemoteAccessResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ExchangeRemoteAccessResponse copyWith(
          void Function(ExchangeRemoteAccessResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ExchangeRemoteAccessResponse))
          as ExchangeRemoteAccessResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ExchangeRemoteAccessResponse create() =>
      ExchangeRemoteAccessResponse._();
  @$core.override
  ExchangeRemoteAccessResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ExchangeRemoteAccessResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ExchangeRemoteAccessResponse>(create);
  static ExchangeRemoteAccessResponse? _defaultInstance;

  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  ExchangeRemoteAccessResponse_Frame whichFrame() =>
      _ExchangeRemoteAccessResponse_FrameByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  void clearFrame() => $_clearField($_whichOneof(0));

  /// Emitted once, after both registrations have a matching authority
  /// decision and the approved local service socket has opened.
  @$pb.TagNumber(1)
  RemoteAccessAttachment get ready => $_getN(0);
  @$pb.TagNumber(1)
  set ready(RemoteAccessAttachment value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasReady() => $_has(0);
  @$pb.TagNumber(1)
  void clearReady() => $_clearField(1);
  @$pb.TagNumber(1)
  RemoteAccessAttachment ensureReady() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.List<$core.int> get data => $_getN(1);
  @$pb.TagNumber(2)
  set data($core.List<$core.int> value) => $_setBytes(1, value);
  @$pb.TagNumber(2)
  $core.bool hasData() => $_has(1);
  @$pb.TagNumber(2)
  void clearData() => $_clearField(2);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');

// This is a generated file - do not edit.
//
// Generated from client/v0/files.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as $1;

import 'common.pb.dart' as $0;
import 'files.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'files.pbenum.dart';

/// Protected local IPC only. Select paths under the authenticated OS user's
/// rights. Never pass local paths to control services, diagnostics or audit.
class FileRecipient extends $pb.GeneratedMessage {
  factory FileRecipient({
    $core.String? userId,
    $core.String? nodeId,
  }) {
    final result = create();
    if (userId != null) result.userId = userId;
    if (nodeId != null) result.nodeId = nodeId;
    return result;
  }

  FileRecipient._();

  factory FileRecipient.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory FileRecipient.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'FileRecipient',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'userId')
    ..aOS(2, _omitFieldNames ? '' : 'nodeId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FileRecipient clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FileRecipient copyWith(void Function(FileRecipient) updates) =>
      super.copyWith((message) => updates(message as FileRecipient))
          as FileRecipient;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static FileRecipient create() => FileRecipient._();
  @$core.override
  FileRecipient createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static FileRecipient getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<FileRecipient>(create);
  static FileRecipient? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get userId => $_getSZ(0);
  @$pb.TagNumber(1)
  set userId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasUserId() => $_has(0);
  @$pb.TagNumber(1)
  void clearUserId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get nodeId => $_getSZ(1);
  @$pb.TagNumber(2)
  set nodeId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasNodeId() => $_has(1);
  @$pb.TagNumber(2)
  void clearNodeId() => $_clearField(2);
}

class FileDelivery extends $pb.GeneratedMessage {
  factory FileDelivery({
    $core.String? operationId,
    FileDeliveryState? state,
    FileRecipient? sender,
    FileRecipient? recipient,
    $core.String? displayName,
    $fixnum.Int64? sizeBytes,
    $core.String? receivedLocalPath,
    $0.ErrorCode? errorCode,
  }) {
    final result = create();
    if (operationId != null) result.operationId = operationId;
    if (state != null) result.state = state;
    if (sender != null) result.sender = sender;
    if (recipient != null) result.recipient = recipient;
    if (displayName != null) result.displayName = displayName;
    if (sizeBytes != null) result.sizeBytes = sizeBytes;
    if (receivedLocalPath != null) result.receivedLocalPath = receivedLocalPath;
    if (errorCode != null) result.errorCode = errorCode;
    return result;
  }

  FileDelivery._();

  factory FileDelivery.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory FileDelivery.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'FileDelivery',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'operationId')
    ..aE<FileDeliveryState>(2, _omitFieldNames ? '' : 'state',
        enumValues: FileDeliveryState.values)
    ..aOM<FileRecipient>(3, _omitFieldNames ? '' : 'sender',
        subBuilder: FileRecipient.create)
    ..aOM<FileRecipient>(4, _omitFieldNames ? '' : 'recipient',
        subBuilder: FileRecipient.create)
    ..aOS(5, _omitFieldNames ? '' : 'displayName')
    ..a<$fixnum.Int64>(
        6, _omitFieldNames ? '' : 'sizeBytes', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOS(7, _omitFieldNames ? '' : 'receivedLocalPath')
    ..aE<$0.ErrorCode>(8, _omitFieldNames ? '' : 'errorCode',
        enumValues: $0.ErrorCode.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FileDelivery clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FileDelivery copyWith(void Function(FileDelivery) updates) =>
      super.copyWith((message) => updates(message as FileDelivery))
          as FileDelivery;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static FileDelivery create() => FileDelivery._();
  @$core.override
  FileDelivery createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static FileDelivery getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<FileDelivery>(create);
  static FileDelivery? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get operationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set operationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasOperationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearOperationId() => $_clearField(1);

  @$pb.TagNumber(2)
  FileDeliveryState get state => $_getN(1);
  @$pb.TagNumber(2)
  set state(FileDeliveryState value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasState() => $_has(1);
  @$pb.TagNumber(2)
  void clearState() => $_clearField(2);

  @$pb.TagNumber(3)
  FileRecipient get sender => $_getN(2);
  @$pb.TagNumber(3)
  set sender(FileRecipient value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasSender() => $_has(2);
  @$pb.TagNumber(3)
  void clearSender() => $_clearField(3);
  @$pb.TagNumber(3)
  FileRecipient ensureSender() => $_ensure(2);

  @$pb.TagNumber(4)
  FileRecipient get recipient => $_getN(3);
  @$pb.TagNumber(4)
  set recipient(FileRecipient value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasRecipient() => $_has(3);
  @$pb.TagNumber(4)
  void clearRecipient() => $_clearField(4);
  @$pb.TagNumber(4)
  FileRecipient ensureRecipient() => $_ensure(3);

  /// Untrusted display name, never a destination path.
  @$pb.TagNumber(5)
  $core.String get displayName => $_getSZ(4);
  @$pb.TagNumber(5)
  set displayName($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasDisplayName() => $_has(4);
  @$pb.TagNumber(5)
  void clearDisplayName() => $_clearField(5);

  @$pb.TagNumber(6)
  $fixnum.Int64 get sizeBytes => $_getI64(5);
  @$pb.TagNumber(6)
  set sizeBytes($fixnum.Int64 value) => $_setInt64(5, value);
  @$pb.TagNumber(6)
  $core.bool hasSizeBytes() => $_has(5);
  @$pb.TagNumber(6)
  void clearSizeBytes() => $_clearField(6);

  /// Available only to the receiving local owner after complete publication.
  @$pb.TagNumber(7)
  $core.String get receivedLocalPath => $_getSZ(6);
  @$pb.TagNumber(7)
  set receivedLocalPath($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasReceivedLocalPath() => $_has(6);
  @$pb.TagNumber(7)
  void clearReceivedLocalPath() => $_clearField(7);

  @$pb.TagNumber(8)
  $0.ErrorCode get errorCode => $_getN(7);
  @$pb.TagNumber(8)
  set errorCode($0.ErrorCode value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasErrorCode() => $_has(7);
  @$pb.TagNumber(8)
  void clearErrorCode() => $_clearField(8);
}

class StartFileTransferRequest extends $pb.GeneratedMessage {
  factory StartFileTransferRequest({
    $0.ProfileRef? profile,
    $0.MutationContext? mutation,
    $core.String? operationId,
    FileRecipient? recipient,
    $core.String? localSource,
    $1.Timestamp? expiresAt,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (mutation != null) result.mutation = mutation;
    if (operationId != null) result.operationId = operationId;
    if (recipient != null) result.recipient = recipient;
    if (localSource != null) result.localSource = localSource;
    if (expiresAt != null) result.expiresAt = expiresAt;
    return result;
  }

  StartFileTransferRequest._();

  factory StartFileTransferRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory StartFileTransferRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StartFileTransferRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$0.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $0.ProfileRef.create)
    ..aOM<$0.MutationContext>(2, _omitFieldNames ? '' : 'mutation',
        subBuilder: $0.MutationContext.create)
    ..aOS(3, _omitFieldNames ? '' : 'operationId')
    ..aOM<FileRecipient>(4, _omitFieldNames ? '' : 'recipient',
        subBuilder: FileRecipient.create)
    ..aOS(5, _omitFieldNames ? '' : 'localSource')
    ..aOM<$1.Timestamp>(6, _omitFieldNames ? '' : 'expiresAt',
        subBuilder: $1.Timestamp.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartFileTransferRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartFileTransferRequest copyWith(
          void Function(StartFileTransferRequest) updates) =>
      super.copyWith((message) => updates(message as StartFileTransferRequest))
          as StartFileTransferRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static StartFileTransferRequest create() => StartFileTransferRequest._();
  @$core.override
  StartFileTransferRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static StartFileTransferRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<StartFileTransferRequest>(create);
  static StartFileTransferRequest? _defaultInstance;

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
  $0.MutationContext get mutation => $_getN(1);
  @$pb.TagNumber(2)
  set mutation($0.MutationContext value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasMutation() => $_has(1);
  @$pb.TagNumber(2)
  void clearMutation() => $_clearField(2);
  @$pb.TagNumber(2)
  $0.MutationContext ensureMutation() => $_ensure(1);

  /// Canonical UUID preserved before dispatch; changed arguments conflict.
  @$pb.TagNumber(3)
  $core.String get operationId => $_getSZ(2);
  @$pb.TagNumber(3)
  set operationId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasOperationId() => $_has(2);
  @$pb.TagNumber(3)
  void clearOperationId() => $_clearField(3);

  @$pb.TagNumber(4)
  FileRecipient get recipient => $_getN(3);
  @$pb.TagNumber(4)
  set recipient(FileRecipient value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasRecipient() => $_has(3);
  @$pb.TagNumber(4)
  void clearRecipient() => $_clearField(4);
  @$pb.TagNumber(4)
  FileRecipient ensureRecipient() => $_ensure(3);

  @$pb.TagNumber(5)
  $core.String get localSource => $_getSZ(4);
  @$pb.TagNumber(5)
  set localSource($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasLocalSource() => $_has(4);
  @$pb.TagNumber(5)
  void clearLocalSource() => $_clearField(5);

  @$pb.TagNumber(6)
  $1.Timestamp get expiresAt => $_getN(5);
  @$pb.TagNumber(6)
  set expiresAt($1.Timestamp value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasExpiresAt() => $_has(5);
  @$pb.TagNumber(6)
  void clearExpiresAt() => $_clearField(6);
  @$pb.TagNumber(6)
  $1.Timestamp ensureExpiresAt() => $_ensure(5);
}

class StartFileTransferResponse extends $pb.GeneratedMessage {
  factory StartFileTransferResponse({
    FileDelivery? transfer,
  }) {
    final result = create();
    if (transfer != null) result.transfer = transfer;
    return result;
  }

  StartFileTransferResponse._();

  factory StartFileTransferResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory StartFileTransferResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StartFileTransferResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<FileDelivery>(1, _omitFieldNames ? '' : 'transfer',
        subBuilder: FileDelivery.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartFileTransferResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartFileTransferResponse copyWith(
          void Function(StartFileTransferResponse) updates) =>
      super.copyWith((message) => updates(message as StartFileTransferResponse))
          as StartFileTransferResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static StartFileTransferResponse create() => StartFileTransferResponse._();
  @$core.override
  StartFileTransferResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static StartFileTransferResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<StartFileTransferResponse>(create);
  static StartFileTransferResponse? _defaultInstance;

  @$pb.TagNumber(1)
  FileDelivery get transfer => $_getN(0);
  @$pb.TagNumber(1)
  set transfer(FileDelivery value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasTransfer() => $_has(0);
  @$pb.TagNumber(1)
  void clearTransfer() => $_clearField(1);
  @$pb.TagNumber(1)
  FileDelivery ensureTransfer() => $_ensure(0);
}

/// Only the receiving profile's OS owner can accept an offered operation.
/// Bind the destination before returning ACCEPTED. Never overwrite an existing
/// file. Retrying the same command and destination must preserve the decision.
class AcceptFileTransferRequest extends $pb.GeneratedMessage {
  factory AcceptFileTransferRequest({
    $0.ProfileRef? profile,
    $0.MutationContext? mutation,
    $core.String? operationId,
    $core.String? commandId,
    $core.String? localDestination,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (mutation != null) result.mutation = mutation;
    if (operationId != null) result.operationId = operationId;
    if (commandId != null) result.commandId = commandId;
    if (localDestination != null) result.localDestination = localDestination;
    return result;
  }

  AcceptFileTransferRequest._();

  factory AcceptFileTransferRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory AcceptFileTransferRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AcceptFileTransferRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$0.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $0.ProfileRef.create)
    ..aOM<$0.MutationContext>(2, _omitFieldNames ? '' : 'mutation',
        subBuilder: $0.MutationContext.create)
    ..aOS(3, _omitFieldNames ? '' : 'operationId')
    ..aOS(4, _omitFieldNames ? '' : 'commandId')
    ..aOS(5, _omitFieldNames ? '' : 'localDestination')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AcceptFileTransferRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AcceptFileTransferRequest copyWith(
          void Function(AcceptFileTransferRequest) updates) =>
      super.copyWith((message) => updates(message as AcceptFileTransferRequest))
          as AcceptFileTransferRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static AcceptFileTransferRequest create() => AcceptFileTransferRequest._();
  @$core.override
  AcceptFileTransferRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static AcceptFileTransferRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AcceptFileTransferRequest>(create);
  static AcceptFileTransferRequest? _defaultInstance;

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
  $core.String get operationId => $_getSZ(2);
  @$pb.TagNumber(3)
  set operationId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasOperationId() => $_has(2);
  @$pb.TagNumber(3)
  void clearOperationId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get commandId => $_getSZ(3);
  @$pb.TagNumber(4)
  set commandId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasCommandId() => $_has(3);
  @$pb.TagNumber(4)
  void clearCommandId() => $_clearField(4);

  /// Selected under the caller's OS rights; never sent to a peer or server.
  @$pb.TagNumber(5)
  $core.String get localDestination => $_getSZ(4);
  @$pb.TagNumber(5)
  set localDestination($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasLocalDestination() => $_has(4);
  @$pb.TagNumber(5)
  void clearLocalDestination() => $_clearField(5);
}

class AcceptFileTransferResponse extends $pb.GeneratedMessage {
  factory AcceptFileTransferResponse({
    FileDelivery? transfer,
  }) {
    final result = create();
    if (transfer != null) result.transfer = transfer;
    return result;
  }

  AcceptFileTransferResponse._();

  factory AcceptFileTransferResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory AcceptFileTransferResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AcceptFileTransferResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<FileDelivery>(1, _omitFieldNames ? '' : 'transfer',
        subBuilder: FileDelivery.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AcceptFileTransferResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AcceptFileTransferResponse copyWith(
          void Function(AcceptFileTransferResponse) updates) =>
      super.copyWith(
              (message) => updates(message as AcceptFileTransferResponse))
          as AcceptFileTransferResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static AcceptFileTransferResponse create() => AcceptFileTransferResponse._();
  @$core.override
  AcceptFileTransferResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static AcceptFileTransferResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AcceptFileTransferResponse>(create);
  static AcceptFileTransferResponse? _defaultInstance;

  @$pb.TagNumber(1)
  FileDelivery get transfer => $_getN(0);
  @$pb.TagNumber(1)
  set transfer(FileDelivery value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasTransfer() => $_has(0);
  @$pb.TagNumber(1)
  void clearTransfer() => $_clearField(1);
  @$pb.TagNumber(1)
  FileDelivery ensureTransfer() => $_ensure(0);
}

class GetFileTransferRequest extends $pb.GeneratedMessage {
  factory GetFileTransferRequest({
    $0.ProfileRef? profile,
    $core.String? operationId,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (operationId != null) result.operationId = operationId;
    return result;
  }

  GetFileTransferRequest._();

  factory GetFileTransferRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetFileTransferRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetFileTransferRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$0.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $0.ProfileRef.create)
    ..aOS(2, _omitFieldNames ? '' : 'operationId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetFileTransferRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetFileTransferRequest copyWith(
          void Function(GetFileTransferRequest) updates) =>
      super.copyWith((message) => updates(message as GetFileTransferRequest))
          as GetFileTransferRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetFileTransferRequest create() => GetFileTransferRequest._();
  @$core.override
  GetFileTransferRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetFileTransferRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetFileTransferRequest>(create);
  static GetFileTransferRequest? _defaultInstance;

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
  $core.String get operationId => $_getSZ(1);
  @$pb.TagNumber(2)
  set operationId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasOperationId() => $_has(1);
  @$pb.TagNumber(2)
  void clearOperationId() => $_clearField(2);
}

class GetFileTransferResponse extends $pb.GeneratedMessage {
  factory GetFileTransferResponse({
    FileDelivery? transfer,
  }) {
    final result = create();
    if (transfer != null) result.transfer = transfer;
    return result;
  }

  GetFileTransferResponse._();

  factory GetFileTransferResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetFileTransferResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetFileTransferResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<FileDelivery>(1, _omitFieldNames ? '' : 'transfer',
        subBuilder: FileDelivery.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetFileTransferResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetFileTransferResponse copyWith(
          void Function(GetFileTransferResponse) updates) =>
      super.copyWith((message) => updates(message as GetFileTransferResponse))
          as GetFileTransferResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetFileTransferResponse create() => GetFileTransferResponse._();
  @$core.override
  GetFileTransferResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetFileTransferResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetFileTransferResponse>(create);
  static GetFileTransferResponse? _defaultInstance;

  @$pb.TagNumber(1)
  FileDelivery get transfer => $_getN(0);
  @$pb.TagNumber(1)
  set transfer(FileDelivery value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasTransfer() => $_has(0);
  @$pb.TagNumber(1)
  void clearTransfer() => $_clearField(1);
  @$pb.TagNumber(1)
  FileDelivery ensureTransfer() => $_ensure(0);
}

class ListFileTransfersRequest extends $pb.GeneratedMessage {
  factory ListFileTransfersRequest({
    $0.ProfileRef? profile,
    $core.int? pageSize,
    $core.String? pageToken,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (pageSize != null) result.pageSize = pageSize;
    if (pageToken != null) result.pageToken = pageToken;
    return result;
  }

  ListFileTransfersRequest._();

  factory ListFileTransfersRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListFileTransfersRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListFileTransfersRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$0.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $0.ProfileRef.create)
    ..aI(2, _omitFieldNames ? '' : 'pageSize', fieldType: $pb.PbFieldType.OU3)
    ..aOS(3, _omitFieldNames ? '' : 'pageToken')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListFileTransfersRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListFileTransfersRequest copyWith(
          void Function(ListFileTransfersRequest) updates) =>
      super.copyWith((message) => updates(message as ListFileTransfersRequest))
          as ListFileTransfersRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListFileTransfersRequest create() => ListFileTransfersRequest._();
  @$core.override
  ListFileTransfersRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListFileTransfersRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListFileTransfersRequest>(create);
  static ListFileTransfersRequest? _defaultInstance;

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
  $core.int get pageSize => $_getIZ(1);
  @$pb.TagNumber(2)
  set pageSize($core.int value) => $_setUnsignedInt32(1, value);
  @$pb.TagNumber(2)
  $core.bool hasPageSize() => $_has(1);
  @$pb.TagNumber(2)
  void clearPageSize() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get pageToken => $_getSZ(2);
  @$pb.TagNumber(3)
  set pageToken($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPageToken() => $_has(2);
  @$pb.TagNumber(3)
  void clearPageToken() => $_clearField(3);
}

class ListFileTransfersResponse extends $pb.GeneratedMessage {
  factory ListFileTransfersResponse({
    $core.Iterable<FileDelivery>? transfers,
    $core.String? nextPageToken,
  }) {
    final result = create();
    if (transfers != null) result.transfers.addAll(transfers);
    if (nextPageToken != null) result.nextPageToken = nextPageToken;
    return result;
  }

  ListFileTransfersResponse._();

  factory ListFileTransfersResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListFileTransfersResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListFileTransfersResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..pPM<FileDelivery>(1, _omitFieldNames ? '' : 'transfers',
        subBuilder: FileDelivery.create)
    ..aOS(2, _omitFieldNames ? '' : 'nextPageToken')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListFileTransfersResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListFileTransfersResponse copyWith(
          void Function(ListFileTransfersResponse) updates) =>
      super.copyWith((message) => updates(message as ListFileTransfersResponse))
          as ListFileTransfersResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListFileTransfersResponse create() => ListFileTransfersResponse._();
  @$core.override
  ListFileTransfersResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListFileTransfersResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListFileTransfersResponse>(create);
  static ListFileTransfersResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<FileDelivery> get transfers => $_getList(0);

  @$pb.TagNumber(2)
  $core.String get nextPageToken => $_getSZ(1);
  @$pb.TagNumber(2)
  set nextPageToken($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasNextPageToken() => $_has(1);
  @$pb.TagNumber(2)
  void clearNextPageToken() => $_clearField(2);
}

class CancelFileTransferRequest extends $pb.GeneratedMessage {
  factory CancelFileTransferRequest({
    $0.ProfileRef? profile,
    $0.MutationContext? mutation,
    $core.String? operationId,
    $core.String? commandId,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (mutation != null) result.mutation = mutation;
    if (operationId != null) result.operationId = operationId;
    if (commandId != null) result.commandId = commandId;
    return result;
  }

  CancelFileTransferRequest._();

  factory CancelFileTransferRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory CancelFileTransferRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CancelFileTransferRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$0.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $0.ProfileRef.create)
    ..aOM<$0.MutationContext>(2, _omitFieldNames ? '' : 'mutation',
        subBuilder: $0.MutationContext.create)
    ..aOS(3, _omitFieldNames ? '' : 'operationId')
    ..aOS(4, _omitFieldNames ? '' : 'commandId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelFileTransferRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelFileTransferRequest copyWith(
          void Function(CancelFileTransferRequest) updates) =>
      super.copyWith((message) => updates(message as CancelFileTransferRequest))
          as CancelFileTransferRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static CancelFileTransferRequest create() => CancelFileTransferRequest._();
  @$core.override
  CancelFileTransferRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static CancelFileTransferRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CancelFileTransferRequest>(create);
  static CancelFileTransferRequest? _defaultInstance;

  /// The recipient may also decline a pending offer with this command.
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
  $core.String get operationId => $_getSZ(2);
  @$pb.TagNumber(3)
  set operationId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasOperationId() => $_has(2);
  @$pb.TagNumber(3)
  void clearOperationId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get commandId => $_getSZ(3);
  @$pb.TagNumber(4)
  set commandId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasCommandId() => $_has(3);
  @$pb.TagNumber(4)
  void clearCommandId() => $_clearField(4);
}

class CancelFileTransferResponse extends $pb.GeneratedMessage {
  factory CancelFileTransferResponse({
    FileDelivery? transfer,
  }) {
    final result = create();
    if (transfer != null) result.transfer = transfer;
    return result;
  }

  CancelFileTransferResponse._();

  factory CancelFileTransferResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory CancelFileTransferResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CancelFileTransferResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<FileDelivery>(1, _omitFieldNames ? '' : 'transfer',
        subBuilder: FileDelivery.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelFileTransferResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelFileTransferResponse copyWith(
          void Function(CancelFileTransferResponse) updates) =>
      super.copyWith(
              (message) => updates(message as CancelFileTransferResponse))
          as CancelFileTransferResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static CancelFileTransferResponse create() => CancelFileTransferResponse._();
  @$core.override
  CancelFileTransferResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static CancelFileTransferResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CancelFileTransferResponse>(create);
  static CancelFileTransferResponse? _defaultInstance;

  @$pb.TagNumber(1)
  FileDelivery get transfer => $_getN(0);
  @$pb.TagNumber(1)
  set transfer(FileDelivery value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasTransfer() => $_has(0);
  @$pb.TagNumber(1)
  void clearTransfer() => $_clearField(1);
  @$pb.TagNumber(1)
  FileDelivery ensureTransfer() => $_ensure(0);
}

class SharedFolderGrant extends $pb.GeneratedMessage {
  factory SharedFolderGrant({
    $core.String? grantId,
    $core.String? folderId,
    FileRecipient? owner,
    FileRecipient? recipient,
    FolderAccessMode? mode,
    $1.Timestamp? expiresAt,
    $fixnum.Int64? revision,
    $1.Timestamp? revokedAt,
    $fixnum.Int64? appliedRevision,
    $core.String? displayName,
  }) {
    final result = create();
    if (grantId != null) result.grantId = grantId;
    if (folderId != null) result.folderId = folderId;
    if (owner != null) result.owner = owner;
    if (recipient != null) result.recipient = recipient;
    if (mode != null) result.mode = mode;
    if (expiresAt != null) result.expiresAt = expiresAt;
    if (revision != null) result.revision = revision;
    if (revokedAt != null) result.revokedAt = revokedAt;
    if (appliedRevision != null) result.appliedRevision = appliedRevision;
    if (displayName != null) result.displayName = displayName;
    return result;
  }

  SharedFolderGrant._();

  factory SharedFolderGrant.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory SharedFolderGrant.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SharedFolderGrant',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'grantId')
    ..aOS(2, _omitFieldNames ? '' : 'folderId')
    ..aOM<FileRecipient>(3, _omitFieldNames ? '' : 'owner',
        subBuilder: FileRecipient.create)
    ..aOM<FileRecipient>(4, _omitFieldNames ? '' : 'recipient',
        subBuilder: FileRecipient.create)
    ..aE<FolderAccessMode>(5, _omitFieldNames ? '' : 'mode',
        enumValues: FolderAccessMode.values)
    ..aOM<$1.Timestamp>(6, _omitFieldNames ? '' : 'expiresAt',
        subBuilder: $1.Timestamp.create)
    ..a<$fixnum.Int64>(
        7, _omitFieldNames ? '' : 'revision', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOM<$1.Timestamp>(8, _omitFieldNames ? '' : 'revokedAt',
        subBuilder: $1.Timestamp.create)
    ..a<$fixnum.Int64>(
        9, _omitFieldNames ? '' : 'appliedRevision', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOS(10, _omitFieldNames ? '' : 'displayName')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SharedFolderGrant clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SharedFolderGrant copyWith(void Function(SharedFolderGrant) updates) =>
      super.copyWith((message) => updates(message as SharedFolderGrant))
          as SharedFolderGrant;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static SharedFolderGrant create() => SharedFolderGrant._();
  @$core.override
  SharedFolderGrant createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static SharedFolderGrant getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SharedFolderGrant>(create);
  static SharedFolderGrant? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get grantId => $_getSZ(0);
  @$pb.TagNumber(1)
  set grantId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasGrantId() => $_has(0);
  @$pb.TagNumber(1)
  void clearGrantId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get folderId => $_getSZ(1);
  @$pb.TagNumber(2)
  set folderId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasFolderId() => $_has(1);
  @$pb.TagNumber(2)
  void clearFolderId() => $_clearField(2);

  @$pb.TagNumber(3)
  FileRecipient get owner => $_getN(2);
  @$pb.TagNumber(3)
  set owner(FileRecipient value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasOwner() => $_has(2);
  @$pb.TagNumber(3)
  void clearOwner() => $_clearField(3);
  @$pb.TagNumber(3)
  FileRecipient ensureOwner() => $_ensure(2);

  @$pb.TagNumber(4)
  FileRecipient get recipient => $_getN(3);
  @$pb.TagNumber(4)
  set recipient(FileRecipient value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasRecipient() => $_has(3);
  @$pb.TagNumber(4)
  void clearRecipient() => $_clearField(4);
  @$pb.TagNumber(4)
  FileRecipient ensureRecipient() => $_ensure(3);

  @$pb.TagNumber(5)
  FolderAccessMode get mode => $_getN(4);
  @$pb.TagNumber(5)
  set mode(FolderAccessMode value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasMode() => $_has(4);
  @$pb.TagNumber(5)
  void clearMode() => $_clearField(5);

  @$pb.TagNumber(6)
  $1.Timestamp get expiresAt => $_getN(5);
  @$pb.TagNumber(6)
  set expiresAt($1.Timestamp value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasExpiresAt() => $_has(5);
  @$pb.TagNumber(6)
  void clearExpiresAt() => $_clearField(6);
  @$pb.TagNumber(6)
  $1.Timestamp ensureExpiresAt() => $_ensure(5);

  @$pb.TagNumber(7)
  $fixnum.Int64 get revision => $_getI64(6);
  @$pb.TagNumber(7)
  set revision($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasRevision() => $_has(6);
  @$pb.TagNumber(7)
  void clearRevision() => $_clearField(7);

  @$pb.TagNumber(8)
  $1.Timestamp get revokedAt => $_getN(7);
  @$pb.TagNumber(8)
  set revokedAt($1.Timestamp value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasRevokedAt() => $_has(7);
  @$pb.TagNumber(8)
  void clearRevokedAt() => $_clearField(8);
  @$pb.TagNumber(8)
  $1.Timestamp ensureRevokedAt() => $_ensure(7);

  @$pb.TagNumber(9)
  $fixnum.Int64 get appliedRevision => $_getI64(8);
  @$pb.TagNumber(9)
  set appliedRevision($fixnum.Int64 value) => $_setInt64(8, value);
  @$pb.TagNumber(9)
  $core.bool hasAppliedRevision() => $_has(8);
  @$pb.TagNumber(9)
  void clearAppliedRevision() => $_clearField(9);

  /// Local display only. Never a server-side identifier or authorization input.
  @$pb.TagNumber(10)
  $core.String get displayName => $_getSZ(9);
  @$pb.TagNumber(10)
  set displayName($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasDisplayName() => $_has(9);
  @$pb.TagNumber(10)
  void clearDisplayName() => $_clearField(10);
}

class SetSharedFolderGrantRequest extends $pb.GeneratedMessage {
  factory SetSharedFolderGrantRequest({
    $0.ProfileRef? profile,
    $0.MutationContext? mutation,
    $core.String? commandId,
    $core.String? grantId,
    $core.String? folderId,
    FileRecipient? recipient,
    FolderAccessMode? mode,
    $1.Timestamp? expiresAt,
    $fixnum.Int64? expectedRevision,
    $core.String? localFolder,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (mutation != null) result.mutation = mutation;
    if (commandId != null) result.commandId = commandId;
    if (grantId != null) result.grantId = grantId;
    if (folderId != null) result.folderId = folderId;
    if (recipient != null) result.recipient = recipient;
    if (mode != null) result.mode = mode;
    if (expiresAt != null) result.expiresAt = expiresAt;
    if (expectedRevision != null) result.expectedRevision = expectedRevision;
    if (localFolder != null) result.localFolder = localFolder;
    return result;
  }

  SetSharedFolderGrantRequest._();

  factory SetSharedFolderGrantRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory SetSharedFolderGrantRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetSharedFolderGrantRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$0.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $0.ProfileRef.create)
    ..aOM<$0.MutationContext>(2, _omitFieldNames ? '' : 'mutation',
        subBuilder: $0.MutationContext.create)
    ..aOS(3, _omitFieldNames ? '' : 'commandId')
    ..aOS(4, _omitFieldNames ? '' : 'grantId')
    ..aOS(5, _omitFieldNames ? '' : 'folderId')
    ..aOM<FileRecipient>(6, _omitFieldNames ? '' : 'recipient',
        subBuilder: FileRecipient.create)
    ..aE<FolderAccessMode>(7, _omitFieldNames ? '' : 'mode',
        enumValues: FolderAccessMode.values)
    ..aOM<$1.Timestamp>(8, _omitFieldNames ? '' : 'expiresAt',
        subBuilder: $1.Timestamp.create)
    ..a<$fixnum.Int64>(
        9, _omitFieldNames ? '' : 'expectedRevision', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOS(10, _omitFieldNames ? '' : 'localFolder')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetSharedFolderGrantRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetSharedFolderGrantRequest copyWith(
          void Function(SetSharedFolderGrantRequest) updates) =>
      super.copyWith(
              (message) => updates(message as SetSharedFolderGrantRequest))
          as SetSharedFolderGrantRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static SetSharedFolderGrantRequest create() =>
      SetSharedFolderGrantRequest._();
  @$core.override
  SetSharedFolderGrantRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static SetSharedFolderGrantRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetSharedFolderGrantRequest>(create);
  static SetSharedFolderGrantRequest? _defaultInstance;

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
  $core.String get commandId => $_getSZ(2);
  @$pb.TagNumber(3)
  set commandId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasCommandId() => $_has(2);
  @$pb.TagNumber(3)
  void clearCommandId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get grantId => $_getSZ(3);
  @$pb.TagNumber(4)
  set grantId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasGrantId() => $_has(3);
  @$pb.TagNumber(4)
  void clearGrantId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get folderId => $_getSZ(4);
  @$pb.TagNumber(5)
  set folderId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasFolderId() => $_has(4);
  @$pb.TagNumber(5)
  void clearFolderId() => $_clearField(5);

  @$pb.TagNumber(6)
  FileRecipient get recipient => $_getN(5);
  @$pb.TagNumber(6)
  set recipient(FileRecipient value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasRecipient() => $_has(5);
  @$pb.TagNumber(6)
  void clearRecipient() => $_clearField(6);
  @$pb.TagNumber(6)
  FileRecipient ensureRecipient() => $_ensure(5);

  @$pb.TagNumber(7)
  FolderAccessMode get mode => $_getN(6);
  @$pb.TagNumber(7)
  set mode(FolderAccessMode value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasMode() => $_has(6);
  @$pb.TagNumber(7)
  void clearMode() => $_clearField(7);

  @$pb.TagNumber(8)
  $1.Timestamp get expiresAt => $_getN(7);
  @$pb.TagNumber(8)
  set expiresAt($1.Timestamp value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasExpiresAt() => $_has(7);
  @$pb.TagNumber(8)
  void clearExpiresAt() => $_clearField(8);
  @$pb.TagNumber(8)
  $1.Timestamp ensureExpiresAt() => $_ensure(7);

  @$pb.TagNumber(9)
  $fixnum.Int64 get expectedRevision => $_getI64(8);
  @$pb.TagNumber(9)
  set expectedRevision($fixnum.Int64 value) => $_setInt64(8, value);
  @$pb.TagNumber(9)
  $core.bool hasExpectedRevision() => $_has(8);
  @$pb.TagNumber(9)
  void clearExpectedRevision() => $_clearField(9);

  /// Only when publishing a previously unbound folder_id. Cannot rebind a root.
  @$pb.TagNumber(10)
  $core.String get localFolder => $_getSZ(9);
  @$pb.TagNumber(10)
  set localFolder($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasLocalFolder() => $_has(9);
  @$pb.TagNumber(10)
  void clearLocalFolder() => $_clearField(10);
}

class SetSharedFolderGrantResponse extends $pb.GeneratedMessage {
  factory SetSharedFolderGrantResponse({
    SharedFolderGrant? grant,
  }) {
    final result = create();
    if (grant != null) result.grant = grant;
    return result;
  }

  SetSharedFolderGrantResponse._();

  factory SetSharedFolderGrantResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory SetSharedFolderGrantResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetSharedFolderGrantResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<SharedFolderGrant>(1, _omitFieldNames ? '' : 'grant',
        subBuilder: SharedFolderGrant.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetSharedFolderGrantResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetSharedFolderGrantResponse copyWith(
          void Function(SetSharedFolderGrantResponse) updates) =>
      super.copyWith(
              (message) => updates(message as SetSharedFolderGrantResponse))
          as SetSharedFolderGrantResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static SetSharedFolderGrantResponse create() =>
      SetSharedFolderGrantResponse._();
  @$core.override
  SetSharedFolderGrantResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static SetSharedFolderGrantResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetSharedFolderGrantResponse>(create);
  static SetSharedFolderGrantResponse? _defaultInstance;

  @$pb.TagNumber(1)
  SharedFolderGrant get grant => $_getN(0);
  @$pb.TagNumber(1)
  set grant(SharedFolderGrant value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasGrant() => $_has(0);
  @$pb.TagNumber(1)
  void clearGrant() => $_clearField(1);
  @$pb.TagNumber(1)
  SharedFolderGrant ensureGrant() => $_ensure(0);
}

class RevokeSharedFolderGrantRequest extends $pb.GeneratedMessage {
  factory RevokeSharedFolderGrantRequest({
    $0.ProfileRef? profile,
    $0.MutationContext? mutation,
    $core.String? commandId,
    $core.String? grantId,
    $fixnum.Int64? expectedRevision,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (mutation != null) result.mutation = mutation;
    if (commandId != null) result.commandId = commandId;
    if (grantId != null) result.grantId = grantId;
    if (expectedRevision != null) result.expectedRevision = expectedRevision;
    return result;
  }

  RevokeSharedFolderGrantRequest._();

  factory RevokeSharedFolderGrantRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory RevokeSharedFolderGrantRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RevokeSharedFolderGrantRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$0.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $0.ProfileRef.create)
    ..aOM<$0.MutationContext>(2, _omitFieldNames ? '' : 'mutation',
        subBuilder: $0.MutationContext.create)
    ..aOS(3, _omitFieldNames ? '' : 'commandId')
    ..aOS(4, _omitFieldNames ? '' : 'grantId')
    ..a<$fixnum.Int64>(
        5, _omitFieldNames ? '' : 'expectedRevision', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeSharedFolderGrantRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeSharedFolderGrantRequest copyWith(
          void Function(RevokeSharedFolderGrantRequest) updates) =>
      super.copyWith(
              (message) => updates(message as RevokeSharedFolderGrantRequest))
          as RevokeSharedFolderGrantRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static RevokeSharedFolderGrantRequest create() =>
      RevokeSharedFolderGrantRequest._();
  @$core.override
  RevokeSharedFolderGrantRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static RevokeSharedFolderGrantRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RevokeSharedFolderGrantRequest>(create);
  static RevokeSharedFolderGrantRequest? _defaultInstance;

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
  $core.String get commandId => $_getSZ(2);
  @$pb.TagNumber(3)
  set commandId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasCommandId() => $_has(2);
  @$pb.TagNumber(3)
  void clearCommandId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get grantId => $_getSZ(3);
  @$pb.TagNumber(4)
  set grantId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasGrantId() => $_has(3);
  @$pb.TagNumber(4)
  void clearGrantId() => $_clearField(4);

  @$pb.TagNumber(5)
  $fixnum.Int64 get expectedRevision => $_getI64(4);
  @$pb.TagNumber(5)
  set expectedRevision($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasExpectedRevision() => $_has(4);
  @$pb.TagNumber(5)
  void clearExpectedRevision() => $_clearField(5);
}

class RevokeSharedFolderGrantResponse extends $pb.GeneratedMessage {
  factory RevokeSharedFolderGrantResponse({
    SharedFolderGrant? grant,
  }) {
    final result = create();
    if (grant != null) result.grant = grant;
    return result;
  }

  RevokeSharedFolderGrantResponse._();

  factory RevokeSharedFolderGrantResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory RevokeSharedFolderGrantResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RevokeSharedFolderGrantResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<SharedFolderGrant>(1, _omitFieldNames ? '' : 'grant',
        subBuilder: SharedFolderGrant.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeSharedFolderGrantResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeSharedFolderGrantResponse copyWith(
          void Function(RevokeSharedFolderGrantResponse) updates) =>
      super.copyWith(
              (message) => updates(message as RevokeSharedFolderGrantResponse))
          as RevokeSharedFolderGrantResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static RevokeSharedFolderGrantResponse create() =>
      RevokeSharedFolderGrantResponse._();
  @$core.override
  RevokeSharedFolderGrantResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static RevokeSharedFolderGrantResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RevokeSharedFolderGrantResponse>(
          create);
  static RevokeSharedFolderGrantResponse? _defaultInstance;

  @$pb.TagNumber(1)
  SharedFolderGrant get grant => $_getN(0);
  @$pb.TagNumber(1)
  set grant(SharedFolderGrant value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasGrant() => $_has(0);
  @$pb.TagNumber(1)
  void clearGrant() => $_clearField(1);
  @$pb.TagNumber(1)
  SharedFolderGrant ensureGrant() => $_ensure(0);
}

class ListSharedFolderGrantsRequest extends $pb.GeneratedMessage {
  factory ListSharedFolderGrantsRequest({
    $0.ProfileRef? profile,
    SharedFolderView? view,
    $core.int? pageSize,
    $core.String? pageToken,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (view != null) result.view = view;
    if (pageSize != null) result.pageSize = pageSize;
    if (pageToken != null) result.pageToken = pageToken;
    return result;
  }

  ListSharedFolderGrantsRequest._();

  factory ListSharedFolderGrantsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListSharedFolderGrantsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListSharedFolderGrantsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$0.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $0.ProfileRef.create)
    ..aE<SharedFolderView>(2, _omitFieldNames ? '' : 'view',
        enumValues: SharedFolderView.values)
    ..aI(3, _omitFieldNames ? '' : 'pageSize', fieldType: $pb.PbFieldType.OU3)
    ..aOS(4, _omitFieldNames ? '' : 'pageToken')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSharedFolderGrantsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSharedFolderGrantsRequest copyWith(
          void Function(ListSharedFolderGrantsRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ListSharedFolderGrantsRequest))
          as ListSharedFolderGrantsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListSharedFolderGrantsRequest create() =>
      ListSharedFolderGrantsRequest._();
  @$core.override
  ListSharedFolderGrantsRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListSharedFolderGrantsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListSharedFolderGrantsRequest>(create);
  static ListSharedFolderGrantsRequest? _defaultInstance;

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
  SharedFolderView get view => $_getN(1);
  @$pb.TagNumber(2)
  set view(SharedFolderView value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasView() => $_has(1);
  @$pb.TagNumber(2)
  void clearView() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get pageSize => $_getIZ(2);
  @$pb.TagNumber(3)
  set pageSize($core.int value) => $_setUnsignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPageSize() => $_has(2);
  @$pb.TagNumber(3)
  void clearPageSize() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get pageToken => $_getSZ(3);
  @$pb.TagNumber(4)
  set pageToken($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasPageToken() => $_has(3);
  @$pb.TagNumber(4)
  void clearPageToken() => $_clearField(4);
}

class ListSharedFolderGrantsResponse extends $pb.GeneratedMessage {
  factory ListSharedFolderGrantsResponse({
    $core.Iterable<SharedFolderGrant>? grants,
    $core.String? nextPageToken,
  }) {
    final result = create();
    if (grants != null) result.grants.addAll(grants);
    if (nextPageToken != null) result.nextPageToken = nextPageToken;
    return result;
  }

  ListSharedFolderGrantsResponse._();

  factory ListSharedFolderGrantsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListSharedFolderGrantsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListSharedFolderGrantsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..pPM<SharedFolderGrant>(1, _omitFieldNames ? '' : 'grants',
        subBuilder: SharedFolderGrant.create)
    ..aOS(2, _omitFieldNames ? '' : 'nextPageToken')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSharedFolderGrantsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSharedFolderGrantsResponse copyWith(
          void Function(ListSharedFolderGrantsResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListSharedFolderGrantsResponse))
          as ListSharedFolderGrantsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListSharedFolderGrantsResponse create() =>
      ListSharedFolderGrantsResponse._();
  @$core.override
  ListSharedFolderGrantsResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListSharedFolderGrantsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListSharedFolderGrantsResponse>(create);
  static ListSharedFolderGrantsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<SharedFolderGrant> get grants => $_getList(0);

  @$pb.TagNumber(2)
  $core.String get nextPageToken => $_getSZ(1);
  @$pb.TagNumber(2)
  set nextPageToken($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasNextPageToken() => $_has(1);
  @$pb.TagNumber(2)
  void clearNextPageToken() => $_clearField(2);
}

/// Components, relative to the published directory. Empty means its root.
/// Reject dot, parent, separators, device names, ADS and absolute components.
/// Validate the actual opened OS object remains in the published tree.
class SharedFolderPath extends $pb.GeneratedMessage {
  factory SharedFolderPath({
    $core.Iterable<$core.String>? components,
  }) {
    final result = create();
    if (components != null) result.components.addAll(components);
    return result;
  }

  SharedFolderPath._();

  factory SharedFolderPath.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory SharedFolderPath.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SharedFolderPath',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..pPS(1, _omitFieldNames ? '' : 'components')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SharedFolderPath clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SharedFolderPath copyWith(void Function(SharedFolderPath) updates) =>
      super.copyWith((message) => updates(message as SharedFolderPath))
          as SharedFolderPath;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static SharedFolderPath create() => SharedFolderPath._();
  @$core.override
  SharedFolderPath createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static SharedFolderPath getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SharedFolderPath>(create);
  static SharedFolderPath? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$core.String> get components => $_getList(0);
}

class SharedFolderEntry extends $pb.GeneratedMessage {
  factory SharedFolderEntry({
    $core.String? name,
    $core.bool? directory,
    $fixnum.Int64? sizeBytes,
  }) {
    final result = create();
    if (name != null) result.name = name;
    if (directory != null) result.directory = directory;
    if (sizeBytes != null) result.sizeBytes = sizeBytes;
    return result;
  }

  SharedFolderEntry._();

  factory SharedFolderEntry.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory SharedFolderEntry.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SharedFolderEntry',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'name')
    ..aOB(2, _omitFieldNames ? '' : 'directory')
    ..a<$fixnum.Int64>(
        3, _omitFieldNames ? '' : 'sizeBytes', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SharedFolderEntry clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SharedFolderEntry copyWith(void Function(SharedFolderEntry) updates) =>
      super.copyWith((message) => updates(message as SharedFolderEntry))
          as SharedFolderEntry;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static SharedFolderEntry create() => SharedFolderEntry._();
  @$core.override
  SharedFolderEntry createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static SharedFolderEntry getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SharedFolderEntry>(create);
  static SharedFolderEntry? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get name => $_getSZ(0);
  @$pb.TagNumber(1)
  set name($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasName() => $_has(0);
  @$pb.TagNumber(1)
  void clearName() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get directory => $_getBF(1);
  @$pb.TagNumber(2)
  set directory($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDirectory() => $_has(1);
  @$pb.TagNumber(2)
  void clearDirectory() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get sizeBytes => $_getI64(2);
  @$pb.TagNumber(3)
  set sizeBytes($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSizeBytes() => $_has(2);
  @$pb.TagNumber(3)
  void clearSizeBytes() => $_clearField(3);
}

class ListSharedFolderEntriesRequest extends $pb.GeneratedMessage {
  factory ListSharedFolderEntriesRequest({
    $0.ProfileRef? profile,
    $core.String? grantId,
    $fixnum.Int64? grantRevision,
    SharedFolderPath? directory,
    $core.int? pageSize,
    $core.String? pageToken,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (grantId != null) result.grantId = grantId;
    if (grantRevision != null) result.grantRevision = grantRevision;
    if (directory != null) result.directory = directory;
    if (pageSize != null) result.pageSize = pageSize;
    if (pageToken != null) result.pageToken = pageToken;
    return result;
  }

  ListSharedFolderEntriesRequest._();

  factory ListSharedFolderEntriesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListSharedFolderEntriesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListSharedFolderEntriesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$0.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $0.ProfileRef.create)
    ..aOS(2, _omitFieldNames ? '' : 'grantId')
    ..a<$fixnum.Int64>(
        3, _omitFieldNames ? '' : 'grantRevision', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOM<SharedFolderPath>(4, _omitFieldNames ? '' : 'directory',
        subBuilder: SharedFolderPath.create)
    ..aI(5, _omitFieldNames ? '' : 'pageSize', fieldType: $pb.PbFieldType.OU3)
    ..aOS(6, _omitFieldNames ? '' : 'pageToken')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSharedFolderEntriesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSharedFolderEntriesRequest copyWith(
          void Function(ListSharedFolderEntriesRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ListSharedFolderEntriesRequest))
          as ListSharedFolderEntriesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListSharedFolderEntriesRequest create() =>
      ListSharedFolderEntriesRequest._();
  @$core.override
  ListSharedFolderEntriesRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListSharedFolderEntriesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListSharedFolderEntriesRequest>(create);
  static ListSharedFolderEntriesRequest? _defaultInstance;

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
  $core.String get grantId => $_getSZ(1);
  @$pb.TagNumber(2)
  set grantId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasGrantId() => $_has(1);
  @$pb.TagNumber(2)
  void clearGrantId() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get grantRevision => $_getI64(2);
  @$pb.TagNumber(3)
  set grantRevision($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasGrantRevision() => $_has(2);
  @$pb.TagNumber(3)
  void clearGrantRevision() => $_clearField(3);

  @$pb.TagNumber(4)
  SharedFolderPath get directory => $_getN(3);
  @$pb.TagNumber(4)
  set directory(SharedFolderPath value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasDirectory() => $_has(3);
  @$pb.TagNumber(4)
  void clearDirectory() => $_clearField(4);
  @$pb.TagNumber(4)
  SharedFolderPath ensureDirectory() => $_ensure(3);

  @$pb.TagNumber(5)
  $core.int get pageSize => $_getIZ(4);
  @$pb.TagNumber(5)
  set pageSize($core.int value) => $_setUnsignedInt32(4, value);
  @$pb.TagNumber(5)
  $core.bool hasPageSize() => $_has(4);
  @$pb.TagNumber(5)
  void clearPageSize() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get pageToken => $_getSZ(5);
  @$pb.TagNumber(6)
  set pageToken($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasPageToken() => $_has(5);
  @$pb.TagNumber(6)
  void clearPageToken() => $_clearField(6);
}

class ListSharedFolderEntriesResponse extends $pb.GeneratedMessage {
  factory ListSharedFolderEntriesResponse({
    $core.Iterable<SharedFolderEntry>? entries,
    $core.String? nextPageToken,
  }) {
    final result = create();
    if (entries != null) result.entries.addAll(entries);
    if (nextPageToken != null) result.nextPageToken = nextPageToken;
    return result;
  }

  ListSharedFolderEntriesResponse._();

  factory ListSharedFolderEntriesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListSharedFolderEntriesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListSharedFolderEntriesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..pPM<SharedFolderEntry>(1, _omitFieldNames ? '' : 'entries',
        subBuilder: SharedFolderEntry.create)
    ..aOS(2, _omitFieldNames ? '' : 'nextPageToken')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSharedFolderEntriesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSharedFolderEntriesResponse copyWith(
          void Function(ListSharedFolderEntriesResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListSharedFolderEntriesResponse))
          as ListSharedFolderEntriesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListSharedFolderEntriesResponse create() =>
      ListSharedFolderEntriesResponse._();
  @$core.override
  ListSharedFolderEntriesResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListSharedFolderEntriesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListSharedFolderEntriesResponse>(
          create);
  static ListSharedFolderEntriesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<SharedFolderEntry> get entries => $_getList(0);

  @$pb.TagNumber(2)
  $core.String get nextPageToken => $_getSZ(1);
  @$pb.TagNumber(2)
  set nextPageToken($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasNextPageToken() => $_has(1);
  @$pb.TagNumber(2)
  void clearNextPageToken() => $_clearField(2);
}

class ReadSharedFile extends $pb.GeneratedMessage {
  factory ReadSharedFile({
    $core.String? localDestination,
  }) {
    final result = create();
    if (localDestination != null) result.localDestination = localDestination;
    return result;
  }

  ReadSharedFile._();

  factory ReadSharedFile.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ReadSharedFile.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ReadSharedFile',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'localDestination')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReadSharedFile clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReadSharedFile copyWith(void Function(ReadSharedFile) updates) =>
      super.copyWith((message) => updates(message as ReadSharedFile))
          as ReadSharedFile;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ReadSharedFile create() => ReadSharedFile._();
  @$core.override
  ReadSharedFile createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ReadSharedFile getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ReadSharedFile>(create);
  static ReadSharedFile? _defaultInstance;

  /// New local file selected by the recipient; preserve any existing file.
  @$pb.TagNumber(1)
  $core.String get localDestination => $_getSZ(0);
  @$pb.TagNumber(1)
  set localDestination($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasLocalDestination() => $_has(0);
  @$pb.TagNumber(1)
  void clearLocalDestination() => $_clearField(1);
}

class WriteSharedFile extends $pb.GeneratedMessage {
  factory WriteSharedFile({
    $core.String? localSource,
    $core.bool? replace,
  }) {
    final result = create();
    if (localSource != null) result.localSource = localSource;
    if (replace != null) result.replace = replace;
    return result;
  }

  WriteSharedFile._();

  factory WriteSharedFile.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory WriteSharedFile.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'WriteSharedFile',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'localSource')
    ..aOB(2, _omitFieldNames ? '' : 'replace')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WriteSharedFile clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WriteSharedFile copyWith(void Function(WriteSharedFile) updates) =>
      super.copyWith((message) => updates(message as WriteSharedFile))
          as WriteSharedFile;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static WriteSharedFile create() => WriteSharedFile._();
  @$core.override
  WriteSharedFile createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static WriteSharedFile getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<WriteSharedFile>(create);
  static WriteSharedFile? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get localSource => $_getSZ(0);
  @$pb.TagNumber(1)
  set localSource($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasLocalSource() => $_has(0);
  @$pb.TagNumber(1)
  void clearLocalSource() => $_clearField(1);

  /// False creates exclusively. True replaces an existing regular file.
  @$pb.TagNumber(2)
  $core.bool get replace => $_getBF(1);
  @$pb.TagNumber(2)
  set replace($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasReplace() => $_has(1);
  @$pb.TagNumber(2)
  void clearReplace() => $_clearField(2);
}

class RenameSharedFile extends $pb.GeneratedMessage {
  factory RenameSharedFile({
    SharedFolderPath? destination,
  }) {
    final result = create();
    if (destination != null) result.destination = destination;
    return result;
  }

  RenameSharedFile._();

  factory RenameSharedFile.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory RenameSharedFile.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RenameSharedFile',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<SharedFolderPath>(1, _omitFieldNames ? '' : 'destination',
        subBuilder: SharedFolderPath.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RenameSharedFile clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RenameSharedFile copyWith(void Function(RenameSharedFile) updates) =>
      super.copyWith((message) => updates(message as RenameSharedFile))
          as RenameSharedFile;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static RenameSharedFile create() => RenameSharedFile._();
  @$core.override
  RenameSharedFile createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static RenameSharedFile getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RenameSharedFile>(create);
  static RenameSharedFile? _defaultInstance;

  @$pb.TagNumber(1)
  SharedFolderPath get destination => $_getN(0);
  @$pb.TagNumber(1)
  set destination(SharedFolderPath value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDestination() => $_has(0);
  @$pb.TagNumber(1)
  void clearDestination() => $_clearField(1);
  @$pb.TagNumber(1)
  SharedFolderPath ensureDestination() => $_ensure(0);
}

class DeleteSharedFile extends $pb.GeneratedMessage {
  factory DeleteSharedFile() => create();

  DeleteSharedFile._();

  factory DeleteSharedFile.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory DeleteSharedFile.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteSharedFile',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteSharedFile clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteSharedFile copyWith(void Function(DeleteSharedFile) updates) =>
      super.copyWith((message) => updates(message as DeleteSharedFile))
          as DeleteSharedFile;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static DeleteSharedFile create() => DeleteSharedFile._();
  @$core.override
  DeleteSharedFile createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static DeleteSharedFile getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteSharedFile>(create);
  static DeleteSharedFile? _defaultInstance;
}

enum StartSharedFileOperationRequest_Action {
  read,
  write,
  rename,
  delete,
  notSet
}

class StartSharedFileOperationRequest extends $pb.GeneratedMessage {
  factory StartSharedFileOperationRequest({
    $0.ProfileRef? profile,
    $0.MutationContext? mutation,
    $core.String? operationId,
    $core.String? grantId,
    $fixnum.Int64? grantRevision,
    SharedFolderPath? path,
    ReadSharedFile? read,
    WriteSharedFile? write,
    RenameSharedFile? rename,
    DeleteSharedFile? delete,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (mutation != null) result.mutation = mutation;
    if (operationId != null) result.operationId = operationId;
    if (grantId != null) result.grantId = grantId;
    if (grantRevision != null) result.grantRevision = grantRevision;
    if (path != null) result.path = path;
    if (read != null) result.read = read;
    if (write != null) result.write = write;
    if (rename != null) result.rename = rename;
    if (delete != null) result.delete = delete;
    return result;
  }

  StartSharedFileOperationRequest._();

  factory StartSharedFileOperationRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory StartSharedFileOperationRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, StartSharedFileOperationRequest_Action>
      _StartSharedFileOperationRequest_ActionByTag = {
    7: StartSharedFileOperationRequest_Action.read,
    8: StartSharedFileOperationRequest_Action.write,
    9: StartSharedFileOperationRequest_Action.rename,
    10: StartSharedFileOperationRequest_Action.delete,
    0: StartSharedFileOperationRequest_Action.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StartSharedFileOperationRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..oo(0, [7, 8, 9, 10])
    ..aOM<$0.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $0.ProfileRef.create)
    ..aOM<$0.MutationContext>(2, _omitFieldNames ? '' : 'mutation',
        subBuilder: $0.MutationContext.create)
    ..aOS(3, _omitFieldNames ? '' : 'operationId')
    ..aOS(4, _omitFieldNames ? '' : 'grantId')
    ..a<$fixnum.Int64>(
        5, _omitFieldNames ? '' : 'grantRevision', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOM<SharedFolderPath>(6, _omitFieldNames ? '' : 'path',
        subBuilder: SharedFolderPath.create)
    ..aOM<ReadSharedFile>(7, _omitFieldNames ? '' : 'read',
        subBuilder: ReadSharedFile.create)
    ..aOM<WriteSharedFile>(8, _omitFieldNames ? '' : 'write',
        subBuilder: WriteSharedFile.create)
    ..aOM<RenameSharedFile>(9, _omitFieldNames ? '' : 'rename',
        subBuilder: RenameSharedFile.create)
    ..aOM<DeleteSharedFile>(10, _omitFieldNames ? '' : 'delete',
        subBuilder: DeleteSharedFile.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartSharedFileOperationRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartSharedFileOperationRequest copyWith(
          void Function(StartSharedFileOperationRequest) updates) =>
      super.copyWith(
              (message) => updates(message as StartSharedFileOperationRequest))
          as StartSharedFileOperationRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static StartSharedFileOperationRequest create() =>
      StartSharedFileOperationRequest._();
  @$core.override
  StartSharedFileOperationRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static StartSharedFileOperationRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<StartSharedFileOperationRequest>(
          create);
  static StartSharedFileOperationRequest? _defaultInstance;

  @$pb.TagNumber(7)
  @$pb.TagNumber(8)
  @$pb.TagNumber(9)
  @$pb.TagNumber(10)
  StartSharedFileOperationRequest_Action whichAction() =>
      _StartSharedFileOperationRequest_ActionByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(7)
  @$pb.TagNumber(8)
  @$pb.TagNumber(9)
  @$pb.TagNumber(10)
  void clearAction() => $_clearField($_whichOneof(0));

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
  $core.String get operationId => $_getSZ(2);
  @$pb.TagNumber(3)
  set operationId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasOperationId() => $_has(2);
  @$pb.TagNumber(3)
  void clearOperationId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get grantId => $_getSZ(3);
  @$pb.TagNumber(4)
  set grantId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasGrantId() => $_has(3);
  @$pb.TagNumber(4)
  void clearGrantId() => $_clearField(4);

  @$pb.TagNumber(5)
  $fixnum.Int64 get grantRevision => $_getI64(4);
  @$pb.TagNumber(5)
  set grantRevision($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasGrantRevision() => $_has(4);
  @$pb.TagNumber(5)
  void clearGrantRevision() => $_clearField(5);

  @$pb.TagNumber(6)
  SharedFolderPath get path => $_getN(5);
  @$pb.TagNumber(6)
  set path(SharedFolderPath value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasPath() => $_has(5);
  @$pb.TagNumber(6)
  void clearPath() => $_clearField(6);
  @$pb.TagNumber(6)
  SharedFolderPath ensurePath() => $_ensure(5);

  @$pb.TagNumber(7)
  ReadSharedFile get read => $_getN(6);
  @$pb.TagNumber(7)
  set read(ReadSharedFile value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasRead() => $_has(6);
  @$pb.TagNumber(7)
  void clearRead() => $_clearField(7);
  @$pb.TagNumber(7)
  ReadSharedFile ensureRead() => $_ensure(6);

  @$pb.TagNumber(8)
  WriteSharedFile get write => $_getN(7);
  @$pb.TagNumber(8)
  set write(WriteSharedFile value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasWrite() => $_has(7);
  @$pb.TagNumber(8)
  void clearWrite() => $_clearField(8);
  @$pb.TagNumber(8)
  WriteSharedFile ensureWrite() => $_ensure(7);

  @$pb.TagNumber(9)
  RenameSharedFile get rename => $_getN(8);
  @$pb.TagNumber(9)
  set rename(RenameSharedFile value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasRename() => $_has(8);
  @$pb.TagNumber(9)
  void clearRename() => $_clearField(9);
  @$pb.TagNumber(9)
  RenameSharedFile ensureRename() => $_ensure(8);

  @$pb.TagNumber(10)
  DeleteSharedFile get delete => $_getN(9);
  @$pb.TagNumber(10)
  set delete(DeleteSharedFile value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasDelete() => $_has(9);
  @$pb.TagNumber(10)
  void clearDelete() => $_clearField(10);
  @$pb.TagNumber(10)
  DeleteSharedFile ensureDelete() => $_ensure(9);
}

class SharedFileResult extends $pb.GeneratedMessage {
  factory SharedFileResult({
    $core.String? operationId,
    $core.bool? completed,
    $core.bool? outcomeConfirmed,
    $0.ErrorCode? errorCode,
  }) {
    final result = create();
    if (operationId != null) result.operationId = operationId;
    if (completed != null) result.completed = completed;
    if (outcomeConfirmed != null) result.outcomeConfirmed = outcomeConfirmed;
    if (errorCode != null) result.errorCode = errorCode;
    return result;
  }

  SharedFileResult._();

  factory SharedFileResult.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory SharedFileResult.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SharedFileResult',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'operationId')
    ..aOB(2, _omitFieldNames ? '' : 'completed')
    ..aOB(3, _omitFieldNames ? '' : 'outcomeConfirmed')
    ..aE<$0.ErrorCode>(4, _omitFieldNames ? '' : 'errorCode',
        enumValues: $0.ErrorCode.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SharedFileResult clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SharedFileResult copyWith(void Function(SharedFileResult) updates) =>
      super.copyWith((message) => updates(message as SharedFileResult))
          as SharedFileResult;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static SharedFileResult create() => SharedFileResult._();
  @$core.override
  SharedFileResult createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static SharedFileResult getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SharedFileResult>(create);
  static SharedFileResult? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get operationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set operationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasOperationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearOperationId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get completed => $_getBF(1);
  @$pb.TagNumber(2)
  set completed($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCompleted() => $_has(1);
  @$pb.TagNumber(2)
  void clearCompleted() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get outcomeConfirmed => $_getBF(2);
  @$pb.TagNumber(3)
  set outcomeConfirmed($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasOutcomeConfirmed() => $_has(2);
  @$pb.TagNumber(3)
  void clearOutcomeConfirmed() => $_clearField(3);

  @$pb.TagNumber(4)
  $0.ErrorCode get errorCode => $_getN(3);
  @$pb.TagNumber(4)
  set errorCode($0.ErrorCode value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasErrorCode() => $_has(3);
  @$pb.TagNumber(4)
  void clearErrorCode() => $_clearField(4);
}

class StartSharedFileOperationResponse extends $pb.GeneratedMessage {
  factory StartSharedFileOperationResponse({
    SharedFileResult? result,
  }) {
    final result$ = create();
    if (result != null) result$.result = result;
    return result$;
  }

  StartSharedFileOperationResponse._();

  factory StartSharedFileOperationResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory StartSharedFileOperationResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StartSharedFileOperationResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<SharedFileResult>(1, _omitFieldNames ? '' : 'result',
        subBuilder: SharedFileResult.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartSharedFileOperationResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartSharedFileOperationResponse copyWith(
          void Function(StartSharedFileOperationResponse) updates) =>
      super.copyWith(
              (message) => updates(message as StartSharedFileOperationResponse))
          as StartSharedFileOperationResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static StartSharedFileOperationResponse create() =>
      StartSharedFileOperationResponse._();
  @$core.override
  StartSharedFileOperationResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static StartSharedFileOperationResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<StartSharedFileOperationResponse>(
          create);
  static StartSharedFileOperationResponse? _defaultInstance;

  @$pb.TagNumber(1)
  SharedFileResult get result => $_getN(0);
  @$pb.TagNumber(1)
  set result(SharedFileResult value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasResult() => $_has(0);
  @$pb.TagNumber(1)
  void clearResult() => $_clearField(1);
  @$pb.TagNumber(1)
  SharedFileResult ensureResult() => $_ensure(0);
}

class GetSharedFileResultRequest extends $pb.GeneratedMessage {
  factory GetSharedFileResultRequest({
    $0.ProfileRef? profile,
    $core.String? operationId,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (operationId != null) result.operationId = operationId;
    return result;
  }

  GetSharedFileResultRequest._();

  factory GetSharedFileResultRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetSharedFileResultRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetSharedFileResultRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$0.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $0.ProfileRef.create)
    ..aOS(2, _omitFieldNames ? '' : 'operationId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSharedFileResultRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSharedFileResultRequest copyWith(
          void Function(GetSharedFileResultRequest) updates) =>
      super.copyWith(
              (message) => updates(message as GetSharedFileResultRequest))
          as GetSharedFileResultRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetSharedFileResultRequest create() => GetSharedFileResultRequest._();
  @$core.override
  GetSharedFileResultRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetSharedFileResultRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetSharedFileResultRequest>(create);
  static GetSharedFileResultRequest? _defaultInstance;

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
  $core.String get operationId => $_getSZ(1);
  @$pb.TagNumber(2)
  set operationId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasOperationId() => $_has(1);
  @$pb.TagNumber(2)
  void clearOperationId() => $_clearField(2);
}

class GetSharedFileResultResponse extends $pb.GeneratedMessage {
  factory GetSharedFileResultResponse({
    SharedFileResult? result,
  }) {
    final result$ = create();
    if (result != null) result$.result = result;
    return result$;
  }

  GetSharedFileResultResponse._();

  factory GetSharedFileResultResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetSharedFileResultResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetSharedFileResultResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<SharedFileResult>(1, _omitFieldNames ? '' : 'result',
        subBuilder: SharedFileResult.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSharedFileResultResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSharedFileResultResponse copyWith(
          void Function(GetSharedFileResultResponse) updates) =>
      super.copyWith(
              (message) => updates(message as GetSharedFileResultResponse))
          as GetSharedFileResultResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetSharedFileResultResponse create() =>
      GetSharedFileResultResponse._();
  @$core.override
  GetSharedFileResultResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetSharedFileResultResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetSharedFileResultResponse>(create);
  static GetSharedFileResultResponse? _defaultInstance;

  @$pb.TagNumber(1)
  SharedFileResult get result => $_getN(0);
  @$pb.TagNumber(1)
  set result(SharedFileResult value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasResult() => $_has(0);
  @$pb.TagNumber(1)
  void clearResult() => $_clearField(1);
  @$pb.TagNumber(1)
  SharedFileResult ensureResult() => $_ensure(0);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');

// This is a generated file - do not edit.
//
// Generated from client/files/v1/exchange.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;

import '../../v0/files.pb.dart' as $1;

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

class FileOperationBinding extends $pb.GeneratedMessage {
  factory FileOperationBinding({
    $core.String? operationId,
    $core.String? grantId,
    $core.String? resourceId,
    $fixnum.Int64? grantRevision,
  }) {
    final result = create();
    if (operationId != null) result.operationId = operationId;
    if (grantId != null) result.grantId = grantId;
    if (resourceId != null) result.resourceId = resourceId;
    if (grantRevision != null) result.grantRevision = grantRevision;
    return result;
  }

  FileOperationBinding._();

  factory FileOperationBinding.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory FileOperationBinding.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'FileOperationBinding',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'client.files.v1'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'operationId')
    ..aOS(2, _omitFieldNames ? '' : 'grantId')
    ..aOS(3, _omitFieldNames ? '' : 'resourceId')
    ..a<$fixnum.Int64>(
        4, _omitFieldNames ? '' : 'grantRevision', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FileOperationBinding clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FileOperationBinding copyWith(void Function(FileOperationBinding) updates) =>
      super.copyWith((message) => updates(message as FileOperationBinding))
          as FileOperationBinding;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static FileOperationBinding create() => FileOperationBinding._();
  @$core.override
  FileOperationBinding createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static FileOperationBinding getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<FileOperationBinding>(create);
  static FileOperationBinding? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get operationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set operationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasOperationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearOperationId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get grantId => $_getSZ(1);
  @$pb.TagNumber(2)
  set grantId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasGrantId() => $_has(1);
  @$pb.TagNumber(2)
  void clearGrantId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get resourceId => $_getSZ(2);
  @$pb.TagNumber(3)
  set resourceId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasResourceId() => $_has(2);
  @$pb.TagNumber(3)
  void clearResourceId() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get grantRevision => $_getI64(3);
  @$pb.TagNumber(4)
  set grantRevision($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasGrantRevision() => $_has(3);
  @$pb.TagNumber(4)
  void clearGrantRevision() => $_clearField(4);
}

class FilePayloadChunk extends $pb.GeneratedMessage {
  factory FilePayloadChunk({
    $fixnum.Int64? offset,
    $core.List<$core.int>? data,
  }) {
    final result = create();
    if (offset != null) result.offset = offset;
    if (data != null) result.data = data;
    return result;
  }

  FilePayloadChunk._();

  factory FilePayloadChunk.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory FilePayloadChunk.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'FilePayloadChunk',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'client.files.v1'),
      createEmptyInstance: create)
    ..a<$fixnum.Int64>(1, _omitFieldNames ? '' : 'offset', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..a<$core.List<$core.int>>(
        2, _omitFieldNames ? '' : 'data', $pb.PbFieldType.OY)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FilePayloadChunk clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FilePayloadChunk copyWith(void Function(FilePayloadChunk) updates) =>
      super.copyWith((message) => updates(message as FilePayloadChunk))
          as FilePayloadChunk;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static FilePayloadChunk create() => FilePayloadChunk._();
  @$core.override
  FilePayloadChunk createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static FilePayloadChunk getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<FilePayloadChunk>(create);
  static FilePayloadChunk? _defaultInstance;

  /// Contiguous from zero. Nonempty, at most 65536 bytes per message.
  @$pb.TagNumber(1)
  $fixnum.Int64 get offset => $_getI64(0);
  @$pb.TagNumber(1)
  set offset($fixnum.Int64 value) => $_setInt64(0, value);
  @$pb.TagNumber(1)
  $core.bool hasOffset() => $_has(0);
  @$pb.TagNumber(1)
  void clearOffset() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.List<$core.int> get data => $_getN(1);
  @$pb.TagNumber(2)
  set data($core.List<$core.int> value) => $_setBytes(1, value);
  @$pb.TagNumber(2)
  $core.bool hasData() => $_has(1);
  @$pb.TagNumber(2)
  void clearData() => $_clearField(2);
}

class FilePayloadEnd extends $pb.GeneratedMessage {
  factory FilePayloadEnd({
    $core.List<$core.int>? sha256,
    $fixnum.Int64? sizeBytes,
  }) {
    final result = create();
    if (sha256 != null) result.sha256 = sha256;
    if (sizeBytes != null) result.sizeBytes = sizeBytes;
    return result;
  }

  FilePayloadEnd._();

  factory FilePayloadEnd.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory FilePayloadEnd.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'FilePayloadEnd',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'client.files.v1'),
      createEmptyInstance: create)
    ..a<$core.List<$core.int>>(
        1, _omitFieldNames ? '' : 'sha256', $pb.PbFieldType.OY)
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'sizeBytes', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FilePayloadEnd clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FilePayloadEnd copyWith(void Function(FilePayloadEnd) updates) =>
      super.copyWith((message) => updates(message as FilePayloadEnd))
          as FilePayloadEnd;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static FilePayloadEnd create() => FilePayloadEnd._();
  @$core.override
  FilePayloadEnd createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static FilePayloadEnd getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<FilePayloadEnd>(create);
  static FilePayloadEnd? _defaultInstance;

  /// Exactly 32 SHA-256 bytes for the complete payload, including empty files.
  @$pb.TagNumber(1)
  $core.List<$core.int> get sha256 => $_getN(0);
  @$pb.TagNumber(1)
  set sha256($core.List<$core.int> value) => $_setBytes(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSha256() => $_has(0);
  @$pb.TagNumber(1)
  void clearSha256() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get sizeBytes => $_getI64(1);
  @$pb.TagNumber(2)
  set sizeBytes($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSizeBytes() => $_has(1);
  @$pb.TagNumber(2)
  void clearSizeBytes() => $_clearField(2);
}

class OfferedFile extends $pb.GeneratedMessage {
  factory OfferedFile({
    $core.String? displayName,
  }) {
    final result = create();
    if (displayName != null) result.displayName = displayName;
    return result;
  }

  OfferedFile._();

  factory OfferedFile.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory OfferedFile.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'OfferedFile',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'client.files.v1'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'displayName')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  OfferedFile clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  OfferedFile copyWith(void Function(OfferedFile) updates) =>
      super.copyWith((message) => updates(message as OfferedFile))
          as OfferedFile;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static OfferedFile create() => OfferedFile._();
  @$core.override
  OfferedFile createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static OfferedFile getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<OfferedFile>(create);
  static OfferedFile? _defaultInstance;

  /// A single untrusted base name used only as a display suggestion.
  @$pb.TagNumber(1)
  $core.String get displayName => $_getSZ(0);
  @$pb.TagNumber(1)
  set displayName($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasDisplayName() => $_has(0);
  @$pb.TagNumber(1)
  void clearDisplayName() => $_clearField(1);
}

/// Metadata only, on the same authenticated overlay channel as WriteFile.
/// Repeat the same immutable offer to read the recipient's durable decision.
class OfferFileRequest extends $pb.GeneratedMessage {
  factory OfferFileRequest({
    FileOperationBinding? binding,
    OfferedFile? file,
    $fixnum.Int64? sizeBytes,
  }) {
    final result = create();
    if (binding != null) result.binding = binding;
    if (file != null) result.file = file;
    if (sizeBytes != null) result.sizeBytes = sizeBytes;
    return result;
  }

  OfferFileRequest._();

  factory OfferFileRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory OfferFileRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'OfferFileRequest',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'client.files.v1'),
      createEmptyInstance: create)
    ..aOM<FileOperationBinding>(1, _omitFieldNames ? '' : 'binding',
        subBuilder: FileOperationBinding.create)
    ..aOM<OfferedFile>(2, _omitFieldNames ? '' : 'file',
        subBuilder: OfferedFile.create)
    ..a<$fixnum.Int64>(
        3, _omitFieldNames ? '' : 'sizeBytes', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  OfferFileRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  OfferFileRequest copyWith(void Function(OfferFileRequest) updates) =>
      super.copyWith((message) => updates(message as OfferFileRequest))
          as OfferFileRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static OfferFileRequest create() => OfferFileRequest._();
  @$core.override
  OfferFileRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static OfferFileRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<OfferFileRequest>(create);
  static OfferFileRequest? _defaultInstance;

  @$pb.TagNumber(1)
  FileOperationBinding get binding => $_getN(0);
  @$pb.TagNumber(1)
  set binding(FileOperationBinding value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasBinding() => $_has(0);
  @$pb.TagNumber(1)
  void clearBinding() => $_clearField(1);
  @$pb.TagNumber(1)
  FileOperationBinding ensureBinding() => $_ensure(0);

  @$pb.TagNumber(2)
  OfferedFile get file => $_getN(1);
  @$pb.TagNumber(2)
  set file(OfferedFile value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasFile() => $_has(1);
  @$pb.TagNumber(2)
  void clearFile() => $_clearField(2);
  @$pb.TagNumber(2)
  OfferedFile ensureFile() => $_ensure(1);

  @$pb.TagNumber(3)
  $fixnum.Int64 get sizeBytes => $_getI64(2);
  @$pb.TagNumber(3)
  set sizeBytes($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSizeBytes() => $_has(2);
  @$pb.TagNumber(3)
  void clearSizeBytes() => $_clearField(3);
}

class OfferFileResponse extends $pb.GeneratedMessage {
  factory OfferFileResponse({
    $1.FileDeliveryState? state,
  }) {
    final result = create();
    if (state != null) result.state = state;
    return result;
  }

  OfferFileResponse._();

  factory OfferFileResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory OfferFileResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'OfferFileResponse',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'client.files.v1'),
      createEmptyInstance: create)
    ..aE<$1.FileDeliveryState>(1, _omitFieldNames ? '' : 'state',
        enumValues: $1.FileDeliveryState.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  OfferFileResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  OfferFileResponse copyWith(void Function(OfferFileResponse) updates) =>
      super.copyWith((message) => updates(message as OfferFileResponse))
          as OfferFileResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static OfferFileResponse create() => OfferFileResponse._();
  @$core.override
  OfferFileResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static OfferFileResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<OfferFileResponse>(create);
  static OfferFileResponse? _defaultInstance;

  /// AWAITING_ACCEPTANCE forbids payload frames. ACCEPTED allows the sender to
  /// start WriteFile for this offer. CANCELLED also covers an explicit decline.
  @$pb.TagNumber(1)
  $1.FileDeliveryState get state => $_getN(0);
  @$pb.TagNumber(1)
  set state($1.FileDeliveryState value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasState() => $_has(0);
  @$pb.TagNumber(1)
  void clearState() => $_clearField(1);
}

class FolderWrite extends $pb.GeneratedMessage {
  factory FolderWrite({
    $1.SharedFolderPath? path,
    $core.bool? replace,
  }) {
    final result = create();
    if (path != null) result.path = path;
    if (replace != null) result.replace = replace;
    return result;
  }

  FolderWrite._();

  factory FolderWrite.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory FolderWrite.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'FolderWrite',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'client.files.v1'),
      createEmptyInstance: create)
    ..aOM<$1.SharedFolderPath>(1, _omitFieldNames ? '' : 'path',
        subBuilder: $1.SharedFolderPath.create)
    ..aOB(2, _omitFieldNames ? '' : 'replace')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FolderWrite clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FolderWrite copyWith(void Function(FolderWrite) updates) =>
      super.copyWith((message) => updates(message as FolderWrite))
          as FolderWrite;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static FolderWrite create() => FolderWrite._();
  @$core.override
  FolderWrite createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static FolderWrite getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<FolderWrite>(create);
  static FolderWrite? _defaultInstance;

  @$pb.TagNumber(1)
  $1.SharedFolderPath get path => $_getN(0);
  @$pb.TagNumber(1)
  set path($1.SharedFolderPath value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasPath() => $_has(0);
  @$pb.TagNumber(1)
  void clearPath() => $_clearField(1);
  @$pb.TagNumber(1)
  $1.SharedFolderPath ensurePath() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.bool get replace => $_getBF(1);
  @$pb.TagNumber(2)
  set replace($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasReplace() => $_has(1);
  @$pb.TagNumber(2)
  void clearReplace() => $_clearField(2);
}

enum FileWriteHeader_Target { transfer, folder, notSet }

class FileWriteHeader extends $pb.GeneratedMessage {
  factory FileWriteHeader({
    FileOperationBinding? binding,
    $fixnum.Int64? sizeBytes,
    OfferedFile? transfer,
    FolderWrite? folder,
  }) {
    final result = create();
    if (binding != null) result.binding = binding;
    if (sizeBytes != null) result.sizeBytes = sizeBytes;
    if (transfer != null) result.transfer = transfer;
    if (folder != null) result.folder = folder;
    return result;
  }

  FileWriteHeader._();

  factory FileWriteHeader.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory FileWriteHeader.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, FileWriteHeader_Target>
      _FileWriteHeader_TargetByTag = {
    3: FileWriteHeader_Target.transfer,
    4: FileWriteHeader_Target.folder,
    0: FileWriteHeader_Target.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'FileWriteHeader',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'client.files.v1'),
      createEmptyInstance: create)
    ..oo(0, [3, 4])
    ..aOM<FileOperationBinding>(1, _omitFieldNames ? '' : 'binding',
        subBuilder: FileOperationBinding.create)
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'sizeBytes', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOM<OfferedFile>(3, _omitFieldNames ? '' : 'transfer',
        subBuilder: OfferedFile.create)
    ..aOM<FolderWrite>(4, _omitFieldNames ? '' : 'folder',
        subBuilder: FolderWrite.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FileWriteHeader clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FileWriteHeader copyWith(void Function(FileWriteHeader) updates) =>
      super.copyWith((message) => updates(message as FileWriteHeader))
          as FileWriteHeader;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static FileWriteHeader create() => FileWriteHeader._();
  @$core.override
  FileWriteHeader createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static FileWriteHeader getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<FileWriteHeader>(create);
  static FileWriteHeader? _defaultInstance;

  @$pb.TagNumber(3)
  @$pb.TagNumber(4)
  FileWriteHeader_Target whichTarget() =>
      _FileWriteHeader_TargetByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(3)
  @$pb.TagNumber(4)
  void clearTarget() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(1)
  FileOperationBinding get binding => $_getN(0);
  @$pb.TagNumber(1)
  set binding(FileOperationBinding value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasBinding() => $_has(0);
  @$pb.TagNumber(1)
  void clearBinding() => $_clearField(1);
  @$pb.TagNumber(1)
  FileOperationBinding ensureBinding() => $_ensure(0);

  /// Hard maximum 1073741824. The receiver also checks the actual stream.
  @$pb.TagNumber(2)
  $fixnum.Int64 get sizeBytes => $_getI64(1);
  @$pb.TagNumber(2)
  set sizeBytes($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSizeBytes() => $_has(1);
  @$pb.TagNumber(2)
  void clearSizeBytes() => $_clearField(2);

  @$pb.TagNumber(3)
  OfferedFile get transfer => $_getN(2);
  @$pb.TagNumber(3)
  set transfer(OfferedFile value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasTransfer() => $_has(2);
  @$pb.TagNumber(3)
  void clearTransfer() => $_clearField(3);
  @$pb.TagNumber(3)
  OfferedFile ensureTransfer() => $_ensure(2);

  @$pb.TagNumber(4)
  FolderWrite get folder => $_getN(3);
  @$pb.TagNumber(4)
  set folder(FolderWrite value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasFolder() => $_has(3);
  @$pb.TagNumber(4)
  void clearFolder() => $_clearField(4);
  @$pb.TagNumber(4)
  FolderWrite ensureFolder() => $_ensure(3);
}

enum WriteFileRequest_Frame { header, chunk, end, notSet }

class WriteFileRequest extends $pb.GeneratedMessage {
  factory WriteFileRequest({
    FileWriteHeader? header,
    FilePayloadChunk? chunk,
    FilePayloadEnd? end,
  }) {
    final result = create();
    if (header != null) result.header = header;
    if (chunk != null) result.chunk = chunk;
    if (end != null) result.end = end;
    return result;
  }

  WriteFileRequest._();

  factory WriteFileRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory WriteFileRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, WriteFileRequest_Frame>
      _WriteFileRequest_FrameByTag = {
    1: WriteFileRequest_Frame.header,
    2: WriteFileRequest_Frame.chunk,
    3: WriteFileRequest_Frame.end,
    0: WriteFileRequest_Frame.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'WriteFileRequest',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'client.files.v1'),
      createEmptyInstance: create)
    ..oo(0, [1, 2, 3])
    ..aOM<FileWriteHeader>(1, _omitFieldNames ? '' : 'header',
        subBuilder: FileWriteHeader.create)
    ..aOM<FilePayloadChunk>(2, _omitFieldNames ? '' : 'chunk',
        subBuilder: FilePayloadChunk.create)
    ..aOM<FilePayloadEnd>(3, _omitFieldNames ? '' : 'end',
        subBuilder: FilePayloadEnd.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WriteFileRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WriteFileRequest copyWith(void Function(WriteFileRequest) updates) =>
      super.copyWith((message) => updates(message as WriteFileRequest))
          as WriteFileRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static WriteFileRequest create() => WriteFileRequest._();
  @$core.override
  WriteFileRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static WriteFileRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<WriteFileRequest>(create);
  static WriteFileRequest? _defaultInstance;

  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  WriteFileRequest_Frame whichFrame() =>
      _WriteFileRequest_FrameByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  void clearFrame() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(1)
  FileWriteHeader get header => $_getN(0);
  @$pb.TagNumber(1)
  set header(FileWriteHeader value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasHeader() => $_has(0);
  @$pb.TagNumber(1)
  void clearHeader() => $_clearField(1);
  @$pb.TagNumber(1)
  FileWriteHeader ensureHeader() => $_ensure(0);

  @$pb.TagNumber(2)
  FilePayloadChunk get chunk => $_getN(1);
  @$pb.TagNumber(2)
  set chunk(FilePayloadChunk value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasChunk() => $_has(1);
  @$pb.TagNumber(2)
  void clearChunk() => $_clearField(2);
  @$pb.TagNumber(2)
  FilePayloadChunk ensureChunk() => $_ensure(1);

  @$pb.TagNumber(3)
  FilePayloadEnd get end => $_getN(2);
  @$pb.TagNumber(3)
  set end(FilePayloadEnd value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasEnd() => $_has(2);
  @$pb.TagNumber(3)
  void clearEnd() => $_clearField(3);
  @$pb.TagNumber(3)
  FilePayloadEnd ensureEnd() => $_ensure(2);
}

class WriteFileResponse extends $pb.GeneratedMessage {
  factory WriteFileResponse({
    $core.String? operationId,
  }) {
    final result = create();
    if (operationId != null) result.operationId = operationId;
    return result;
  }

  WriteFileResponse._();

  factory WriteFileResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory WriteFileResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'WriteFileResponse',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'client.files.v1'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'operationId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WriteFileResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WriteFileResponse copyWith(void Function(WriteFileResponse) updates) =>
      super.copyWith((message) => updates(message as WriteFileResponse))
          as WriteFileResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static WriteFileResponse create() => WriteFileResponse._();
  @$core.override
  WriteFileResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static WriteFileResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<WriteFileResponse>(create);
  static WriteFileResponse? _defaultInstance;

  /// Stable receipt for this operation after verified complete publication.
  @$pb.TagNumber(1)
  $core.String get operationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set operationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasOperationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearOperationId() => $_clearField(1);
}

class ReadFileRequest extends $pb.GeneratedMessage {
  factory ReadFileRequest({
    FileOperationBinding? binding,
    $1.SharedFolderPath? path,
  }) {
    final result = create();
    if (binding != null) result.binding = binding;
    if (path != null) result.path = path;
    return result;
  }

  ReadFileRequest._();

  factory ReadFileRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ReadFileRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ReadFileRequest',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'client.files.v1'),
      createEmptyInstance: create)
    ..aOM<FileOperationBinding>(1, _omitFieldNames ? '' : 'binding',
        subBuilder: FileOperationBinding.create)
    ..aOM<$1.SharedFolderPath>(2, _omitFieldNames ? '' : 'path',
        subBuilder: $1.SharedFolderPath.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReadFileRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReadFileRequest copyWith(void Function(ReadFileRequest) updates) =>
      super.copyWith((message) => updates(message as ReadFileRequest))
          as ReadFileRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ReadFileRequest create() => ReadFileRequest._();
  @$core.override
  ReadFileRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ReadFileRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ReadFileRequest>(create);
  static ReadFileRequest? _defaultInstance;

  @$pb.TagNumber(1)
  FileOperationBinding get binding => $_getN(0);
  @$pb.TagNumber(1)
  set binding(FileOperationBinding value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasBinding() => $_has(0);
  @$pb.TagNumber(1)
  void clearBinding() => $_clearField(1);
  @$pb.TagNumber(1)
  FileOperationBinding ensureBinding() => $_ensure(0);

  @$pb.TagNumber(2)
  $1.SharedFolderPath get path => $_getN(1);
  @$pb.TagNumber(2)
  set path($1.SharedFolderPath value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasPath() => $_has(1);
  @$pb.TagNumber(2)
  void clearPath() => $_clearField(2);
  @$pb.TagNumber(2)
  $1.SharedFolderPath ensurePath() => $_ensure(1);
}

class FileReadHeader extends $pb.GeneratedMessage {
  factory FileReadHeader({
    $fixnum.Int64? sizeBytes,
  }) {
    final result = create();
    if (sizeBytes != null) result.sizeBytes = sizeBytes;
    return result;
  }

  FileReadHeader._();

  factory FileReadHeader.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory FileReadHeader.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'FileReadHeader',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'client.files.v1'),
      createEmptyInstance: create)
    ..a<$fixnum.Int64>(
        1, _omitFieldNames ? '' : 'sizeBytes', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FileReadHeader clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FileReadHeader copyWith(void Function(FileReadHeader) updates) =>
      super.copyWith((message) => updates(message as FileReadHeader))
          as FileReadHeader;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static FileReadHeader create() => FileReadHeader._();
  @$core.override
  FileReadHeader createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static FileReadHeader getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<FileReadHeader>(create);
  static FileReadHeader? _defaultInstance;

  @$pb.TagNumber(1)
  $fixnum.Int64 get sizeBytes => $_getI64(0);
  @$pb.TagNumber(1)
  set sizeBytes($fixnum.Int64 value) => $_setInt64(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSizeBytes() => $_has(0);
  @$pb.TagNumber(1)
  void clearSizeBytes() => $_clearField(1);
}

enum ReadFileResponse_Frame { header, chunk, end, notSet }

class ReadFileResponse extends $pb.GeneratedMessage {
  factory ReadFileResponse({
    FileReadHeader? header,
    FilePayloadChunk? chunk,
    FilePayloadEnd? end,
  }) {
    final result = create();
    if (header != null) result.header = header;
    if (chunk != null) result.chunk = chunk;
    if (end != null) result.end = end;
    return result;
  }

  ReadFileResponse._();

  factory ReadFileResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ReadFileResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, ReadFileResponse_Frame>
      _ReadFileResponse_FrameByTag = {
    1: ReadFileResponse_Frame.header,
    2: ReadFileResponse_Frame.chunk,
    3: ReadFileResponse_Frame.end,
    0: ReadFileResponse_Frame.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ReadFileResponse',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'client.files.v1'),
      createEmptyInstance: create)
    ..oo(0, [1, 2, 3])
    ..aOM<FileReadHeader>(1, _omitFieldNames ? '' : 'header',
        subBuilder: FileReadHeader.create)
    ..aOM<FilePayloadChunk>(2, _omitFieldNames ? '' : 'chunk',
        subBuilder: FilePayloadChunk.create)
    ..aOM<FilePayloadEnd>(3, _omitFieldNames ? '' : 'end',
        subBuilder: FilePayloadEnd.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReadFileResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReadFileResponse copyWith(void Function(ReadFileResponse) updates) =>
      super.copyWith((message) => updates(message as ReadFileResponse))
          as ReadFileResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ReadFileResponse create() => ReadFileResponse._();
  @$core.override
  ReadFileResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ReadFileResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ReadFileResponse>(create);
  static ReadFileResponse? _defaultInstance;

  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  ReadFileResponse_Frame whichFrame() =>
      _ReadFileResponse_FrameByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  void clearFrame() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(1)
  FileReadHeader get header => $_getN(0);
  @$pb.TagNumber(1)
  set header(FileReadHeader value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasHeader() => $_has(0);
  @$pb.TagNumber(1)
  void clearHeader() => $_clearField(1);
  @$pb.TagNumber(1)
  FileReadHeader ensureHeader() => $_ensure(0);

  @$pb.TagNumber(2)
  FilePayloadChunk get chunk => $_getN(1);
  @$pb.TagNumber(2)
  set chunk(FilePayloadChunk value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasChunk() => $_has(1);
  @$pb.TagNumber(2)
  void clearChunk() => $_clearField(2);
  @$pb.TagNumber(2)
  FilePayloadChunk ensureChunk() => $_ensure(1);

  @$pb.TagNumber(3)
  FilePayloadEnd get end => $_getN(2);
  @$pb.TagNumber(3)
  set end(FilePayloadEnd value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasEnd() => $_has(2);
  @$pb.TagNumber(3)
  void clearEnd() => $_clearField(3);
  @$pb.TagNumber(3)
  FilePayloadEnd ensureEnd() => $_ensure(2);
}

class BrowseFolderRequest extends $pb.GeneratedMessage {
  factory BrowseFolderRequest({
    FileOperationBinding? binding,
    $1.SharedFolderPath? directory,
    $core.int? pageSize,
    $core.String? pageToken,
  }) {
    final result = create();
    if (binding != null) result.binding = binding;
    if (directory != null) result.directory = directory;
    if (pageSize != null) result.pageSize = pageSize;
    if (pageToken != null) result.pageToken = pageToken;
    return result;
  }

  BrowseFolderRequest._();

  factory BrowseFolderRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory BrowseFolderRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'BrowseFolderRequest',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'client.files.v1'),
      createEmptyInstance: create)
    ..aOM<FileOperationBinding>(1, _omitFieldNames ? '' : 'binding',
        subBuilder: FileOperationBinding.create)
    ..aOM<$1.SharedFolderPath>(2, _omitFieldNames ? '' : 'directory',
        subBuilder: $1.SharedFolderPath.create)
    ..aI(3, _omitFieldNames ? '' : 'pageSize', fieldType: $pb.PbFieldType.OU3)
    ..aOS(4, _omitFieldNames ? '' : 'pageToken')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  BrowseFolderRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  BrowseFolderRequest copyWith(void Function(BrowseFolderRequest) updates) =>
      super.copyWith((message) => updates(message as BrowseFolderRequest))
          as BrowseFolderRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static BrowseFolderRequest create() => BrowseFolderRequest._();
  @$core.override
  BrowseFolderRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static BrowseFolderRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<BrowseFolderRequest>(create);
  static BrowseFolderRequest? _defaultInstance;

  @$pb.TagNumber(1)
  FileOperationBinding get binding => $_getN(0);
  @$pb.TagNumber(1)
  set binding(FileOperationBinding value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasBinding() => $_has(0);
  @$pb.TagNumber(1)
  void clearBinding() => $_clearField(1);
  @$pb.TagNumber(1)
  FileOperationBinding ensureBinding() => $_ensure(0);

  @$pb.TagNumber(2)
  $1.SharedFolderPath get directory => $_getN(1);
  @$pb.TagNumber(2)
  set directory($1.SharedFolderPath value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasDirectory() => $_has(1);
  @$pb.TagNumber(2)
  void clearDirectory() => $_clearField(2);
  @$pb.TagNumber(2)
  $1.SharedFolderPath ensureDirectory() => $_ensure(1);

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

class BrowseFolderResponse extends $pb.GeneratedMessage {
  factory BrowseFolderResponse({
    $core.Iterable<$1.SharedFolderEntry>? entries,
    $core.String? nextPageToken,
  }) {
    final result = create();
    if (entries != null) result.entries.addAll(entries);
    if (nextPageToken != null) result.nextPageToken = nextPageToken;
    return result;
  }

  BrowseFolderResponse._();

  factory BrowseFolderResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory BrowseFolderResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'BrowseFolderResponse',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'client.files.v1'),
      createEmptyInstance: create)
    ..pPM<$1.SharedFolderEntry>(1, _omitFieldNames ? '' : 'entries',
        subBuilder: $1.SharedFolderEntry.create)
    ..aOS(2, _omitFieldNames ? '' : 'nextPageToken')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  BrowseFolderResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  BrowseFolderResponse copyWith(void Function(BrowseFolderResponse) updates) =>
      super.copyWith((message) => updates(message as BrowseFolderResponse))
          as BrowseFolderResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static BrowseFolderResponse create() => BrowseFolderResponse._();
  @$core.override
  BrowseFolderResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static BrowseFolderResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<BrowseFolderResponse>(create);
  static BrowseFolderResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$1.SharedFolderEntry> get entries => $_getList(0);

  @$pb.TagNumber(2)
  $core.String get nextPageToken => $_getSZ(1);
  @$pb.TagNumber(2)
  set nextPageToken($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasNextPageToken() => $_has(1);
  @$pb.TagNumber(2)
  void clearNextPageToken() => $_clearField(2);
}

class RenameFileRequest extends $pb.GeneratedMessage {
  factory RenameFileRequest({
    FileOperationBinding? binding,
    $1.SharedFolderPath? source,
    $1.SharedFolderPath? destination,
  }) {
    final result = create();
    if (binding != null) result.binding = binding;
    if (source != null) result.source = source;
    if (destination != null) result.destination = destination;
    return result;
  }

  RenameFileRequest._();

  factory RenameFileRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory RenameFileRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RenameFileRequest',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'client.files.v1'),
      createEmptyInstance: create)
    ..aOM<FileOperationBinding>(1, _omitFieldNames ? '' : 'binding',
        subBuilder: FileOperationBinding.create)
    ..aOM<$1.SharedFolderPath>(2, _omitFieldNames ? '' : 'source',
        subBuilder: $1.SharedFolderPath.create)
    ..aOM<$1.SharedFolderPath>(3, _omitFieldNames ? '' : 'destination',
        subBuilder: $1.SharedFolderPath.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RenameFileRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RenameFileRequest copyWith(void Function(RenameFileRequest) updates) =>
      super.copyWith((message) => updates(message as RenameFileRequest))
          as RenameFileRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static RenameFileRequest create() => RenameFileRequest._();
  @$core.override
  RenameFileRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static RenameFileRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RenameFileRequest>(create);
  static RenameFileRequest? _defaultInstance;

  @$pb.TagNumber(1)
  FileOperationBinding get binding => $_getN(0);
  @$pb.TagNumber(1)
  set binding(FileOperationBinding value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasBinding() => $_has(0);
  @$pb.TagNumber(1)
  void clearBinding() => $_clearField(1);
  @$pb.TagNumber(1)
  FileOperationBinding ensureBinding() => $_ensure(0);

  @$pb.TagNumber(2)
  $1.SharedFolderPath get source => $_getN(1);
  @$pb.TagNumber(2)
  set source($1.SharedFolderPath value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasSource() => $_has(1);
  @$pb.TagNumber(2)
  void clearSource() => $_clearField(2);
  @$pb.TagNumber(2)
  $1.SharedFolderPath ensureSource() => $_ensure(1);

  @$pb.TagNumber(3)
  $1.SharedFolderPath get destination => $_getN(2);
  @$pb.TagNumber(3)
  set destination($1.SharedFolderPath value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasDestination() => $_has(2);
  @$pb.TagNumber(3)
  void clearDestination() => $_clearField(3);
  @$pb.TagNumber(3)
  $1.SharedFolderPath ensureDestination() => $_ensure(2);
}

class RenameFileResponse extends $pb.GeneratedMessage {
  factory RenameFileResponse({
    $core.String? operationId,
  }) {
    final result = create();
    if (operationId != null) result.operationId = operationId;
    return result;
  }

  RenameFileResponse._();

  factory RenameFileResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory RenameFileResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RenameFileResponse',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'client.files.v1'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'operationId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RenameFileResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RenameFileResponse copyWith(void Function(RenameFileResponse) updates) =>
      super.copyWith((message) => updates(message as RenameFileResponse))
          as RenameFileResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static RenameFileResponse create() => RenameFileResponse._();
  @$core.override
  RenameFileResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static RenameFileResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RenameFileResponse>(create);
  static RenameFileResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get operationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set operationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasOperationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearOperationId() => $_clearField(1);
}

class DeleteFileRequest extends $pb.GeneratedMessage {
  factory DeleteFileRequest({
    FileOperationBinding? binding,
    $1.SharedFolderPath? path,
  }) {
    final result = create();
    if (binding != null) result.binding = binding;
    if (path != null) result.path = path;
    return result;
  }

  DeleteFileRequest._();

  factory DeleteFileRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory DeleteFileRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteFileRequest',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'client.files.v1'),
      createEmptyInstance: create)
    ..aOM<FileOperationBinding>(1, _omitFieldNames ? '' : 'binding',
        subBuilder: FileOperationBinding.create)
    ..aOM<$1.SharedFolderPath>(2, _omitFieldNames ? '' : 'path',
        subBuilder: $1.SharedFolderPath.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteFileRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteFileRequest copyWith(void Function(DeleteFileRequest) updates) =>
      super.copyWith((message) => updates(message as DeleteFileRequest))
          as DeleteFileRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static DeleteFileRequest create() => DeleteFileRequest._();
  @$core.override
  DeleteFileRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static DeleteFileRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteFileRequest>(create);
  static DeleteFileRequest? _defaultInstance;

  @$pb.TagNumber(1)
  FileOperationBinding get binding => $_getN(0);
  @$pb.TagNumber(1)
  set binding(FileOperationBinding value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasBinding() => $_has(0);
  @$pb.TagNumber(1)
  void clearBinding() => $_clearField(1);
  @$pb.TagNumber(1)
  FileOperationBinding ensureBinding() => $_ensure(0);

  @$pb.TagNumber(2)
  $1.SharedFolderPath get path => $_getN(1);
  @$pb.TagNumber(2)
  set path($1.SharedFolderPath value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasPath() => $_has(1);
  @$pb.TagNumber(2)
  void clearPath() => $_clearField(2);
  @$pb.TagNumber(2)
  $1.SharedFolderPath ensurePath() => $_ensure(1);
}

class DeleteFileResponse extends $pb.GeneratedMessage {
  factory DeleteFileResponse({
    $core.String? operationId,
  }) {
    final result = create();
    if (operationId != null) result.operationId = operationId;
    return result;
  }

  DeleteFileResponse._();

  factory DeleteFileResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory DeleteFileResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteFileResponse',
      package:
          const $pb.PackageName(_omitMessageNames ? '' : 'client.files.v1'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'operationId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteFileResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteFileResponse copyWith(void Function(DeleteFileResponse) updates) =>
      super.copyWith((message) => updates(message as DeleteFileResponse))
          as DeleteFileResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static DeleteFileResponse create() => DeleteFileResponse._();
  @$core.override
  DeleteFileResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static DeleteFileResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteFileResponse>(create);
  static DeleteFileResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get operationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set operationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasOperationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearOperationId() => $_clearField(1);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');

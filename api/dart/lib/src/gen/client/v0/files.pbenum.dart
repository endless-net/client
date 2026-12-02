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

import 'package:protobuf/protobuf.dart' as $pb;

class FolderAccessMode extends $pb.ProtobufEnum {
  static const FolderAccessMode FOLDER_ACCESS_MODE_UNSPECIFIED =
      FolderAccessMode._(
          0, _omitEnumNames ? '' : 'FOLDER_ACCESS_MODE_UNSPECIFIED');
  static const FolderAccessMode FOLDER_ACCESS_MODE_READ =
      FolderAccessMode._(1, _omitEnumNames ? '' : 'FOLDER_ACCESS_MODE_READ');
  static const FolderAccessMode FOLDER_ACCESS_MODE_READ_WRITE =
      FolderAccessMode._(
          2, _omitEnumNames ? '' : 'FOLDER_ACCESS_MODE_READ_WRITE');

  static const $core.List<FolderAccessMode> values = <FolderAccessMode>[
    FOLDER_ACCESS_MODE_UNSPECIFIED,
    FOLDER_ACCESS_MODE_READ,
    FOLDER_ACCESS_MODE_READ_WRITE,
  ];

  static final $core.List<FolderAccessMode?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static FolderAccessMode? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const FolderAccessMode._(super.value, super.name);
}

class FileDeliveryState extends $pb.ProtobufEnum {
  static const FileDeliveryState FILE_DELIVERY_STATE_UNSPECIFIED =
      FileDeliveryState._(
          0, _omitEnumNames ? '' : 'FILE_DELIVERY_STATE_UNSPECIFIED');
  static const FileDeliveryState FILE_DELIVERY_STATE_PENDING =
      FileDeliveryState._(
          1, _omitEnumNames ? '' : 'FILE_DELIVERY_STATE_PENDING');
  static const FileDeliveryState FILE_DELIVERY_STATE_TRANSFERRING =
      FileDeliveryState._(
          2, _omitEnumNames ? '' : 'FILE_DELIVERY_STATE_TRANSFERRING');
  static const FileDeliveryState FILE_DELIVERY_STATE_UNCONFIRMED =
      FileDeliveryState._(
          3, _omitEnumNames ? '' : 'FILE_DELIVERY_STATE_UNCONFIRMED');
  static const FileDeliveryState FILE_DELIVERY_STATE_DELIVERED =
      FileDeliveryState._(
          4, _omitEnumNames ? '' : 'FILE_DELIVERY_STATE_DELIVERED');
  static const FileDeliveryState FILE_DELIVERY_STATE_FAILED =
      FileDeliveryState._(
          5, _omitEnumNames ? '' : 'FILE_DELIVERY_STATE_FAILED');
  static const FileDeliveryState FILE_DELIVERY_STATE_CANCELLED =
      FileDeliveryState._(
          6, _omitEnumNames ? '' : 'FILE_DELIVERY_STATE_CANCELLED');
  static const FileDeliveryState FILE_DELIVERY_STATE_RESTRICTED =
      FileDeliveryState._(
          7, _omitEnumNames ? '' : 'FILE_DELIVERY_STATE_RESTRICTED');

  /// No contents may be sent while the recipient chooses whether to accept.
  static const FileDeliveryState FILE_DELIVERY_STATE_AWAITING_ACCEPTANCE =
      FileDeliveryState._(
          8, _omitEnumNames ? '' : 'FILE_DELIVERY_STATE_AWAITING_ACCEPTANCE');
  static const FileDeliveryState FILE_DELIVERY_STATE_ACCEPTED =
      FileDeliveryState._(
          9, _omitEnumNames ? '' : 'FILE_DELIVERY_STATE_ACCEPTED');

  static const $core.List<FileDeliveryState> values = <FileDeliveryState>[
    FILE_DELIVERY_STATE_UNSPECIFIED,
    FILE_DELIVERY_STATE_PENDING,
    FILE_DELIVERY_STATE_TRANSFERRING,
    FILE_DELIVERY_STATE_UNCONFIRMED,
    FILE_DELIVERY_STATE_DELIVERED,
    FILE_DELIVERY_STATE_FAILED,
    FILE_DELIVERY_STATE_CANCELLED,
    FILE_DELIVERY_STATE_RESTRICTED,
    FILE_DELIVERY_STATE_AWAITING_ACCEPTANCE,
    FILE_DELIVERY_STATE_ACCEPTED,
  ];

  static final $core.List<FileDeliveryState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 9);
  static FileDeliveryState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const FileDeliveryState._(super.value, super.name);
}

class SharedFolderView extends $pb.ProtobufEnum {
  static const SharedFolderView SHARED_FOLDER_VIEW_UNSPECIFIED =
      SharedFolderView._(
          0, _omitEnumNames ? '' : 'SHARED_FOLDER_VIEW_UNSPECIFIED');
  static const SharedFolderView SHARED_FOLDER_VIEW_OWNED =
      SharedFolderView._(1, _omitEnumNames ? '' : 'SHARED_FOLDER_VIEW_OWNED');
  static const SharedFolderView SHARED_FOLDER_VIEW_RECEIVED =
      SharedFolderView._(
          2, _omitEnumNames ? '' : 'SHARED_FOLDER_VIEW_RECEIVED');

  static const $core.List<SharedFolderView> values = <SharedFolderView>[
    SHARED_FOLDER_VIEW_UNSPECIFIED,
    SHARED_FOLDER_VIEW_OWNED,
    SHARED_FOLDER_VIEW_RECEIVED,
  ];

  static final $core.List<SharedFolderView?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static SharedFolderView? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const SharedFolderView._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');

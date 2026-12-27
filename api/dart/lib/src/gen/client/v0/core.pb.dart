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

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as $1;

import 'common.pb.dart' as $2;
import 'core.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'core.pbenum.dart';

class ResourceRef extends $pb.GeneratedMessage {
  factory ResourceRef({
    $core.String? accountId,
    $core.String? networkId,
    $core.String? targetNodeId,
    $core.String? targetRegistrationId,
    $core.String? resourceId,
    $fixnum.Int64? revision,
  }) {
    final result = create();
    if (accountId != null) result.accountId = accountId;
    if (networkId != null) result.networkId = networkId;
    if (targetNodeId != null) result.targetNodeId = targetNodeId;
    if (targetRegistrationId != null)
      result.targetRegistrationId = targetRegistrationId;
    if (resourceId != null) result.resourceId = resourceId;
    if (revision != null) result.revision = revision;
    return result;
  }

  ResourceRef._();

  factory ResourceRef.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ResourceRef.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ResourceRef',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'accountId')
    ..aOS(2, _omitFieldNames ? '' : 'networkId')
    ..aOS(3, _omitFieldNames ? '' : 'targetNodeId')
    ..aOS(4, _omitFieldNames ? '' : 'targetRegistrationId')
    ..aOS(5, _omitFieldNames ? '' : 'resourceId')
    ..a<$fixnum.Int64>(
        6, _omitFieldNames ? '' : 'revision', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ResourceRef clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ResourceRef copyWith(void Function(ResourceRef) updates) =>
      super.copyWith((message) => updates(message as ResourceRef))
          as ResourceRef;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ResourceRef create() => ResourceRef._();
  @$core.override
  ResourceRef createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ResourceRef getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ResourceRef>(create);
  static ResourceRef? _defaultInstance;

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
  $core.String get targetNodeId => $_getSZ(2);
  @$pb.TagNumber(3)
  set targetNodeId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasTargetNodeId() => $_has(2);
  @$pb.TagNumber(3)
  void clearTargetNodeId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get targetRegistrationId => $_getSZ(3);
  @$pb.TagNumber(4)
  set targetRegistrationId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasTargetRegistrationId() => $_has(3);
  @$pb.TagNumber(4)
  void clearTargetRegistrationId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get resourceId => $_getSZ(4);
  @$pb.TagNumber(5)
  set resourceId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasResourceId() => $_has(4);
  @$pb.TagNumber(5)
  void clearResourceId() => $_clearField(5);

  @$pb.TagNumber(6)
  $fixnum.Int64 get revision => $_getI64(5);
  @$pb.TagNumber(6)
  set revision($fixnum.Int64 value) => $_setInt64(5, value);
  @$pb.TagNumber(6)
  $core.bool hasRevision() => $_has(5);
  @$pb.TagNumber(6)
  void clearRevision() => $_clearField(6);
}

class ResourceOption extends $pb.GeneratedMessage {
  factory ResourceOption({
    ResourceRef? resource,
    $core.String? kind,
    $core.String? label,
    $1.Timestamp? validUntil,
    $core.String? variantId,
  }) {
    final result = create();
    if (resource != null) result.resource = resource;
    if (kind != null) result.kind = kind;
    if (label != null) result.label = label;
    if (validUntil != null) result.validUntil = validUntil;
    if (variantId != null) result.variantId = variantId;
    return result;
  }

  ResourceOption._();

  factory ResourceOption.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ResourceOption.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ResourceOption',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<ResourceRef>(1, _omitFieldNames ? '' : 'resource',
        subBuilder: ResourceRef.create)
    ..aOS(2, _omitFieldNames ? '' : 'kind')
    ..aOS(3, _omitFieldNames ? '' : 'label')
    ..aOM<$1.Timestamp>(4, _omitFieldNames ? '' : 'validUntil',
        subBuilder: $1.Timestamp.create)
    ..aOS(5, _omitFieldNames ? '' : 'variantId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ResourceOption clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ResourceOption copyWith(void Function(ResourceOption) updates) =>
      super.copyWith((message) => updates(message as ResourceOption))
          as ResourceOption;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ResourceOption create() => ResourceOption._();
  @$core.override
  ResourceOption createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ResourceOption getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ResourceOption>(create);
  static ResourceOption? _defaultInstance;

  @$pb.TagNumber(1)
  ResourceRef get resource => $_getN(0);
  @$pb.TagNumber(1)
  set resource(ResourceRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasResource() => $_has(0);
  @$pb.TagNumber(1)
  void clearResource() => $_clearField(1);
  @$pb.TagNumber(1)
  ResourceRef ensureResource() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.String get kind => $_getSZ(1);
  @$pb.TagNumber(2)
  set kind($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasKind() => $_has(1);
  @$pb.TagNumber(2)
  void clearKind() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get label => $_getSZ(2);
  @$pb.TagNumber(3)
  set label($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasLabel() => $_has(2);
  @$pb.TagNumber(3)
  void clearLabel() => $_clearField(3);

  @$pb.TagNumber(4)
  $1.Timestamp get validUntil => $_getN(3);
  @$pb.TagNumber(4)
  set validUntil($1.Timestamp value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasValidUntil() => $_has(3);
  @$pb.TagNumber(4)
  void clearValidUntil() => $_clearField(4);
  @$pb.TagNumber(4)
  $1.Timestamp ensureValidUntil() => $_ensure(3);

  /// Required server-selected variant within kind, [a-z0-9][a-z0-9._-]{0,63}.
  /// Immutable for this resource. Never parse label or dial from this field.
  @$pb.TagNumber(5)
  $core.String get variantId => $_getSZ(4);
  @$pb.TagNumber(5)
  set variantId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasVariantId() => $_has(4);
  @$pb.TagNumber(5)
  void clearVariantId() => $_clearField(5);
}

class ListDeviceResourcesRequest extends $pb.GeneratedMessage {
  factory ListDeviceResourcesRequest({
    $2.ProfileRef? profile,
    $core.String? networkId,
    $core.String? targetNodeId,
    $core.String? pageToken,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (networkId != null) result.networkId = networkId;
    if (targetNodeId != null) result.targetNodeId = targetNodeId;
    if (pageToken != null) result.pageToken = pageToken;
    return result;
  }

  ListDeviceResourcesRequest._();

  factory ListDeviceResourcesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListDeviceResourcesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListDeviceResourcesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$2.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $2.ProfileRef.create)
    ..aOS(2, _omitFieldNames ? '' : 'networkId')
    ..aOS(3, _omitFieldNames ? '' : 'targetNodeId')
    ..aOS(4, _omitFieldNames ? '' : 'pageToken')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListDeviceResourcesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListDeviceResourcesRequest copyWith(
          void Function(ListDeviceResourcesRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ListDeviceResourcesRequest))
          as ListDeviceResourcesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListDeviceResourcesRequest create() => ListDeviceResourcesRequest._();
  @$core.override
  ListDeviceResourcesRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListDeviceResourcesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListDeviceResourcesRequest>(create);
  static ListDeviceResourcesRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $2.ProfileRef get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile($2.ProfileRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  $2.ProfileRef ensureProfile() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.String get networkId => $_getSZ(1);
  @$pb.TagNumber(2)
  set networkId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasNetworkId() => $_has(1);
  @$pb.TagNumber(2)
  void clearNetworkId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get targetNodeId => $_getSZ(2);
  @$pb.TagNumber(3)
  set targetNodeId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasTargetNodeId() => $_has(2);
  @$pb.TagNumber(3)
  void clearTargetNodeId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get pageToken => $_getSZ(3);
  @$pb.TagNumber(4)
  set pageToken($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasPageToken() => $_has(3);
  @$pb.TagNumber(4)
  void clearPageToken() => $_clearField(4);
}

class ListDeviceResourcesResponse extends $pb.GeneratedMessage {
  factory ListDeviceResourcesResponse({
    $core.Iterable<ResourceOption>? resources,
    $core.String? nextPageToken,
  }) {
    final result = create();
    if (resources != null) result.resources.addAll(resources);
    if (nextPageToken != null) result.nextPageToken = nextPageToken;
    return result;
  }

  ListDeviceResourcesResponse._();

  factory ListDeviceResourcesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListDeviceResourcesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListDeviceResourcesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..pPM<ResourceOption>(1, _omitFieldNames ? '' : 'resources',
        subBuilder: ResourceOption.create)
    ..aOS(2, _omitFieldNames ? '' : 'nextPageToken')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListDeviceResourcesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListDeviceResourcesResponse copyWith(
          void Function(ListDeviceResourcesResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListDeviceResourcesResponse))
          as ListDeviceResourcesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListDeviceResourcesResponse create() =>
      ListDeviceResourcesResponse._();
  @$core.override
  ListDeviceResourcesResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListDeviceResourcesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListDeviceResourcesResponse>(create);
  static ListDeviceResourcesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<ResourceOption> get resources => $_getList(0);

  @$pb.TagNumber(2)
  $core.String get nextPageToken => $_getSZ(1);
  @$pb.TagNumber(2)
  set nextPageToken($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasNextPageToken() => $_has(1);
  @$pb.TagNumber(2)
  void clearNextPageToken() => $_clearField(2);
}

/// IDs are correlation only. Verify process lifetime, OS principal, login
/// session and signed installation independently. Never trust a supplied PID.
class BindLaunchRequest extends $pb.GeneratedMessage {
  factory BindLaunchRequest({
    $2.ProfileRef? profile,
    $core.String? launchId,
    $core.List<$core.int>? processRef,
    $core.String? appId,
    $core.String? packageVersion,
    $core.String? actionId,
    ResourceRef? resource,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (launchId != null) result.launchId = launchId;
    if (processRef != null) result.processRef = processRef;
    if (appId != null) result.appId = appId;
    if (packageVersion != null) result.packageVersion = packageVersion;
    if (actionId != null) result.actionId = actionId;
    if (resource != null) result.resource = resource;
    return result;
  }

  BindLaunchRequest._();

  factory BindLaunchRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory BindLaunchRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'BindLaunchRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$2.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $2.ProfileRef.create)
    ..aOS(2, _omitFieldNames ? '' : 'launchId')
    ..a<$core.List<$core.int>>(
        3, _omitFieldNames ? '' : 'processRef', $pb.PbFieldType.OY)
    ..aOS(4, _omitFieldNames ? '' : 'appId')
    ..aOS(5, _omitFieldNames ? '' : 'packageVersion')
    ..aOS(6, _omitFieldNames ? '' : 'actionId')
    ..aOM<ResourceRef>(7, _omitFieldNames ? '' : 'resource',
        subBuilder: ResourceRef.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  BindLaunchRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  BindLaunchRequest copyWith(void Function(BindLaunchRequest) updates) =>
      super.copyWith((message) => updates(message as BindLaunchRequest))
          as BindLaunchRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static BindLaunchRequest create() => BindLaunchRequest._();
  @$core.override
  BindLaunchRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static BindLaunchRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<BindLaunchRequest>(create);
  static BindLaunchRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $2.ProfileRef get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile($2.ProfileRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  $2.ProfileRef ensureProfile() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.String get launchId => $_getSZ(1);
  @$pb.TagNumber(2)
  set launchId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasLaunchId() => $_has(1);
  @$pb.TagNumber(2)
  void clearLaunchId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.List<$core.int> get processRef => $_getN(2);
  @$pb.TagNumber(3)
  set processRef($core.List<$core.int> value) => $_setBytes(2, value);
  @$pb.TagNumber(3)
  $core.bool hasProcessRef() => $_has(2);
  @$pb.TagNumber(3)
  void clearProcessRef() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get appId => $_getSZ(3);
  @$pb.TagNumber(4)
  set appId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasAppId() => $_has(3);
  @$pb.TagNumber(4)
  void clearAppId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get packageVersion => $_getSZ(4);
  @$pb.TagNumber(5)
  set packageVersion($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasPackageVersion() => $_has(4);
  @$pb.TagNumber(5)
  void clearPackageVersion() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get actionId => $_getSZ(5);
  @$pb.TagNumber(6)
  set actionId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasActionId() => $_has(5);
  @$pb.TagNumber(6)
  void clearActionId() => $_clearField(6);

  @$pb.TagNumber(7)
  ResourceRef get resource => $_getN(6);
  @$pb.TagNumber(7)
  set resource(ResourceRef value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasResource() => $_has(6);
  @$pb.TagNumber(7)
  void clearResource() => $_clearField(7);
  @$pb.TagNumber(7)
  ResourceRef ensureResource() => $_ensure(6);
}

class BindLaunchResponse extends $pb.GeneratedMessage {
  factory BindLaunchResponse({
    AccessSnapshot? snapshot,
  }) {
    final result = create();
    if (snapshot != null) result.snapshot = snapshot;
    return result;
  }

  BindLaunchResponse._();

  factory BindLaunchResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory BindLaunchResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'BindLaunchResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<AccessSnapshot>(1, _omitFieldNames ? '' : 'snapshot',
        subBuilder: AccessSnapshot.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  BindLaunchResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  BindLaunchResponse copyWith(void Function(BindLaunchResponse) updates) =>
      super.copyWith((message) => updates(message as BindLaunchResponse))
          as BindLaunchResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static BindLaunchResponse create() => BindLaunchResponse._();
  @$core.override
  BindLaunchResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static BindLaunchResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<BindLaunchResponse>(create);
  static BindLaunchResponse? _defaultInstance;

  @$pb.TagNumber(1)
  AccessSnapshot get snapshot => $_getN(0);
  @$pb.TagNumber(1)
  set snapshot(AccessSnapshot value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSnapshot() => $_has(0);
  @$pb.TagNumber(1)
  void clearSnapshot() => $_clearField(1);
  @$pb.TagNumber(1)
  AccessSnapshot ensureSnapshot() => $_ensure(0);
}

/// Safe for both participants. Never includes confirmation proof or attach secret.
class AccessSnapshot extends $pb.GeneratedMessage {
  factory AccessSnapshot({
    $core.String? launchId,
    $core.String? attemptId,
    $core.String? sessionId,
    $fixnum.Int64? revision,
    AccessPhase? phase,
    AccessReason? reason,
    $1.Timestamp? confirmUntil,
    $1.Timestamp? accessUntil,
    $1.Timestamp? closeAcceptedAt,
    $1.Timestamp? stopConfirmedAt,
  }) {
    final result = create();
    if (launchId != null) result.launchId = launchId;
    if (attemptId != null) result.attemptId = attemptId;
    if (sessionId != null) result.sessionId = sessionId;
    if (revision != null) result.revision = revision;
    if (phase != null) result.phase = phase;
    if (reason != null) result.reason = reason;
    if (confirmUntil != null) result.confirmUntil = confirmUntil;
    if (accessUntil != null) result.accessUntil = accessUntil;
    if (closeAcceptedAt != null) result.closeAcceptedAt = closeAcceptedAt;
    if (stopConfirmedAt != null) result.stopConfirmedAt = stopConfirmedAt;
    return result;
  }

  AccessSnapshot._();

  factory AccessSnapshot.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory AccessSnapshot.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AccessSnapshot',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'launchId')
    ..aOS(2, _omitFieldNames ? '' : 'attemptId')
    ..aOS(3, _omitFieldNames ? '' : 'sessionId')
    ..a<$fixnum.Int64>(
        4, _omitFieldNames ? '' : 'revision', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aE<AccessPhase>(5, _omitFieldNames ? '' : 'phase',
        enumValues: AccessPhase.values)
    ..aE<AccessReason>(6, _omitFieldNames ? '' : 'reason',
        enumValues: AccessReason.values)
    ..aOM<$1.Timestamp>(7, _omitFieldNames ? '' : 'confirmUntil',
        subBuilder: $1.Timestamp.create)
    ..aOM<$1.Timestamp>(8, _omitFieldNames ? '' : 'accessUntil',
        subBuilder: $1.Timestamp.create)
    ..aOM<$1.Timestamp>(9, _omitFieldNames ? '' : 'closeAcceptedAt',
        subBuilder: $1.Timestamp.create)
    ..aOM<$1.Timestamp>(10, _omitFieldNames ? '' : 'stopConfirmedAt',
        subBuilder: $1.Timestamp.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AccessSnapshot clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AccessSnapshot copyWith(void Function(AccessSnapshot) updates) =>
      super.copyWith((message) => updates(message as AccessSnapshot))
          as AccessSnapshot;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static AccessSnapshot create() => AccessSnapshot._();
  @$core.override
  AccessSnapshot createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static AccessSnapshot getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AccessSnapshot>(create);
  static AccessSnapshot? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get launchId => $_getSZ(0);
  @$pb.TagNumber(1)
  set launchId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasLaunchId() => $_has(0);
  @$pb.TagNumber(1)
  void clearLaunchId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get attemptId => $_getSZ(1);
  @$pb.TagNumber(2)
  set attemptId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAttemptId() => $_has(1);
  @$pb.TagNumber(2)
  void clearAttemptId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get sessionId => $_getSZ(2);
  @$pb.TagNumber(3)
  set sessionId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSessionId() => $_has(2);
  @$pb.TagNumber(3)
  void clearSessionId() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get revision => $_getI64(3);
  @$pb.TagNumber(4)
  set revision($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRevision() => $_has(3);
  @$pb.TagNumber(4)
  void clearRevision() => $_clearField(4);

  @$pb.TagNumber(5)
  AccessPhase get phase => $_getN(4);
  @$pb.TagNumber(5)
  set phase(AccessPhase value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasPhase() => $_has(4);
  @$pb.TagNumber(5)
  void clearPhase() => $_clearField(5);

  @$pb.TagNumber(6)
  AccessReason get reason => $_getN(5);
  @$pb.TagNumber(6)
  set reason(AccessReason value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasReason() => $_has(5);
  @$pb.TagNumber(6)
  void clearReason() => $_clearField(6);

  @$pb.TagNumber(7)
  $1.Timestamp get confirmUntil => $_getN(6);
  @$pb.TagNumber(7)
  set confirmUntil($1.Timestamp value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasConfirmUntil() => $_has(6);
  @$pb.TagNumber(7)
  void clearConfirmUntil() => $_clearField(7);
  @$pb.TagNumber(7)
  $1.Timestamp ensureConfirmUntil() => $_ensure(6);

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

class PrepareAccessRequest extends $pb.GeneratedMessage {
  factory PrepareAccessRequest({
    $core.String? launchId,
    $core.String? requestId,
  }) {
    final result = create();
    if (launchId != null) result.launchId = launchId;
    if (requestId != null) result.requestId = requestId;
    return result;
  }

  PrepareAccessRequest._();

  factory PrepareAccessRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory PrepareAccessRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PrepareAccessRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'launchId')
    ..aOS(2, _omitFieldNames ? '' : 'requestId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PrepareAccessRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PrepareAccessRequest copyWith(void Function(PrepareAccessRequest) updates) =>
      super.copyWith((message) => updates(message as PrepareAccessRequest))
          as PrepareAccessRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static PrepareAccessRequest create() => PrepareAccessRequest._();
  @$core.override
  PrepareAccessRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static PrepareAccessRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PrepareAccessRequest>(create);
  static PrepareAccessRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get launchId => $_getSZ(0);
  @$pb.TagNumber(1)
  set launchId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasLaunchId() => $_has(0);
  @$pb.TagNumber(1)
  void clearLaunchId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get requestId => $_getSZ(1);
  @$pb.TagNumber(2)
  set requestId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRequestId() => $_has(1);
  @$pb.TagNumber(2)
  void clearRequestId() => $_clearField(2);
}

class PrepareAccessResponse extends $pb.GeneratedMessage {
  factory PrepareAccessResponse({
    AccessSnapshot? snapshot,
    $core.List<$core.int>? attachSecret,
    ResourceOption? selection,
  }) {
    final result = create();
    if (snapshot != null) result.snapshot = snapshot;
    if (attachSecret != null) result.attachSecret = attachSecret;
    if (selection != null) result.selection = selection;
    return result;
  }

  PrepareAccessResponse._();

  factory PrepareAccessResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory PrepareAccessResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PrepareAccessResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<AccessSnapshot>(1, _omitFieldNames ? '' : 'snapshot',
        subBuilder: AccessSnapshot.create)
    ..a<$core.List<$core.int>>(
        2, _omitFieldNames ? '' : 'attachSecret', $pb.PbFieldType.OY)
    ..aOM<ResourceOption>(3, _omitFieldNames ? '' : 'selection',
        subBuilder: ResourceOption.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PrepareAccessResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PrepareAccessResponse copyWith(
          void Function(PrepareAccessResponse) updates) =>
      super.copyWith((message) => updates(message as PrepareAccessResponse))
          as PrepareAccessResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static PrepareAccessResponse create() => PrepareAccessResponse._();
  @$core.override
  PrepareAccessResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static PrepareAccessResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PrepareAccessResponse>(create);
  static PrepareAccessResponse? _defaultInstance;

  @$pb.TagNumber(1)
  AccessSnapshot get snapshot => $_getN(0);
  @$pb.TagNumber(1)
  set snapshot(AccessSnapshot value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSnapshot() => $_has(0);
  @$pb.TagNumber(1)
  void clearSnapshot() => $_clearField(1);
  @$pb.TagNumber(1)
  AccessSnapshot ensureSnapshot() => $_ensure(0);

  /// Private to the authenticated initiating process. Never log or persist.
  @$pb.TagNumber(2)
  $core.List<$core.int> get attachSecret => $_getN(1);
  @$pb.TagNumber(2)
  set attachSecret($core.List<$core.int> value) => $_setBytes(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAttachSecret() => $_has(1);
  @$pb.TagNumber(2)
  void clearAttachSecret() => $_clearField(2);

  /// Required copy of the authoritative option verified at BindLaunch.
  /// Match its resource against StreamReady. Listing expiry is not a lease.
  @$pb.TagNumber(3)
  ResourceOption get selection => $_getN(2);
  @$pb.TagNumber(3)
  set selection(ResourceOption value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasSelection() => $_has(2);
  @$pb.TagNumber(3)
  void clearSelection() => $_clearField(3);
  @$pb.TagNumber(3)
  ResourceOption ensureSelection() => $_ensure(2);
}

class WatchAccessRequest extends $pb.GeneratedMessage {
  factory WatchAccessRequest({
    $core.String? launchId,
    $fixnum.Int64? afterRevision,
  }) {
    final result = create();
    if (launchId != null) result.launchId = launchId;
    if (afterRevision != null) result.afterRevision = afterRevision;
    return result;
  }

  WatchAccessRequest._();

  factory WatchAccessRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory WatchAccessRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'WatchAccessRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'launchId')
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'afterRevision', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchAccessRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchAccessRequest copyWith(void Function(WatchAccessRequest) updates) =>
      super.copyWith((message) => updates(message as WatchAccessRequest))
          as WatchAccessRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static WatchAccessRequest create() => WatchAccessRequest._();
  @$core.override
  WatchAccessRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static WatchAccessRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<WatchAccessRequest>(create);
  static WatchAccessRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get launchId => $_getSZ(0);
  @$pb.TagNumber(1)
  set launchId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasLaunchId() => $_has(0);
  @$pb.TagNumber(1)
  void clearLaunchId() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get afterRevision => $_getI64(1);
  @$pb.TagNumber(2)
  set afterRevision($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAfterRevision() => $_has(1);
  @$pb.TagNumber(2)
  void clearAfterRevision() => $_clearField(2);
}

class WatchAccessResponse extends $pb.GeneratedMessage {
  factory WatchAccessResponse({
    AccessSnapshot? snapshot,
  }) {
    final result = create();
    if (snapshot != null) result.snapshot = snapshot;
    return result;
  }

  WatchAccessResponse._();

  factory WatchAccessResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory WatchAccessResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'WatchAccessResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<AccessSnapshot>(1, _omitFieldNames ? '' : 'snapshot',
        subBuilder: AccessSnapshot.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchAccessResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchAccessResponse copyWith(void Function(WatchAccessResponse) updates) =>
      super.copyWith((message) => updates(message as WatchAccessResponse))
          as WatchAccessResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static WatchAccessResponse create() => WatchAccessResponse._();
  @$core.override
  WatchAccessResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static WatchAccessResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<WatchAccessResponse>(create);
  static WatchAccessResponse? _defaultInstance;

  /// Always start with authoritative state, then strictly newer revisions.
  @$pb.TagNumber(1)
  AccessSnapshot get snapshot => $_getN(0);
  @$pb.TagNumber(1)
  set snapshot(AccessSnapshot value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSnapshot() => $_has(0);
  @$pb.TagNumber(1)
  void clearSnapshot() => $_clearField(1);
  @$pb.TagNumber(1)
  AccessSnapshot ensureSnapshot() => $_ensure(0);
}

class GetConfirmationRequest extends $pb.GeneratedMessage {
  factory GetConfirmationRequest({
    $core.String? attemptId,
  }) {
    final result = create();
    if (attemptId != null) result.attemptId = attemptId;
    return result;
  }

  GetConfirmationRequest._();

  factory GetConfirmationRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetConfirmationRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetConfirmationRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'attemptId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetConfirmationRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetConfirmationRequest copyWith(
          void Function(GetConfirmationRequest) updates) =>
      super.copyWith((message) => updates(message as GetConfirmationRequest))
          as GetConfirmationRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetConfirmationRequest create() => GetConfirmationRequest._();
  @$core.override
  GetConfirmationRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetConfirmationRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetConfirmationRequest>(create);
  static GetConfirmationRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get attemptId => $_getSZ(0);
  @$pb.TagNumber(1)
  set attemptId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAttemptId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAttemptId() => $_clearField(1);
}

class GetConfirmationResponse extends $pb.GeneratedMessage {
  factory GetConfirmationResponse({
    AccessSnapshot? snapshot,
    ResourceRef? resource,
    $core.String? operatorUserId,
    $core.String? actionLabel,
    $core.String? targetLabel,
    $core.String? destinationLabel,
  }) {
    final result = create();
    if (snapshot != null) result.snapshot = snapshot;
    if (resource != null) result.resource = resource;
    if (operatorUserId != null) result.operatorUserId = operatorUserId;
    if (actionLabel != null) result.actionLabel = actionLabel;
    if (targetLabel != null) result.targetLabel = targetLabel;
    if (destinationLabel != null) result.destinationLabel = destinationLabel;
    return result;
  }

  GetConfirmationResponse._();

  factory GetConfirmationResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetConfirmationResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetConfirmationResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<AccessSnapshot>(1, _omitFieldNames ? '' : 'snapshot',
        subBuilder: AccessSnapshot.create)
    ..aOM<ResourceRef>(2, _omitFieldNames ? '' : 'resource',
        subBuilder: ResourceRef.create)
    ..aOS(3, _omitFieldNames ? '' : 'operatorUserId')
    ..aOS(4, _omitFieldNames ? '' : 'actionLabel')
    ..aOS(5, _omitFieldNames ? '' : 'targetLabel')
    ..aOS(6, _omitFieldNames ? '' : 'destinationLabel')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetConfirmationResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetConfirmationResponse copyWith(
          void Function(GetConfirmationResponse) updates) =>
      super.copyWith((message) => updates(message as GetConfirmationResponse))
          as GetConfirmationResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetConfirmationResponse create() => GetConfirmationResponse._();
  @$core.override
  GetConfirmationResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetConfirmationResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetConfirmationResponse>(create);
  static GetConfirmationResponse? _defaultInstance;

  @$pb.TagNumber(1)
  AccessSnapshot get snapshot => $_getN(0);
  @$pb.TagNumber(1)
  set snapshot(AccessSnapshot value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSnapshot() => $_has(0);
  @$pb.TagNumber(1)
  void clearSnapshot() => $_clearField(1);
  @$pb.TagNumber(1)
  AccessSnapshot ensureSnapshot() => $_ensure(0);

  @$pb.TagNumber(2)
  ResourceRef get resource => $_getN(1);
  @$pb.TagNumber(2)
  set resource(ResourceRef value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasResource() => $_has(1);
  @$pb.TagNumber(2)
  void clearResource() => $_clearField(2);
  @$pb.TagNumber(2)
  ResourceRef ensureResource() => $_ensure(1);

  @$pb.TagNumber(3)
  $core.String get operatorUserId => $_getSZ(2);
  @$pb.TagNumber(3)
  set operatorUserId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasOperatorUserId() => $_has(2);
  @$pb.TagNumber(3)
  void clearOperatorUserId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get actionLabel => $_getSZ(3);
  @$pb.TagNumber(4)
  set actionLabel($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasActionLabel() => $_has(3);
  @$pb.TagNumber(4)
  void clearActionLabel() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get targetLabel => $_getSZ(4);
  @$pb.TagNumber(5)
  set targetLabel($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasTargetLabel() => $_has(4);
  @$pb.TagNumber(5)
  void clearTargetLabel() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get destinationLabel => $_getSZ(5);
  @$pb.TagNumber(6)
  set destinationLabel($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasDestinationLabel() => $_has(5);
  @$pb.TagNumber(6)
  void clearDestinationLabel() => $_clearField(6);
}

enum ConfirmAccessRequest_Proof { totpCode, approveStart, notSet }

class ConfirmAccessRequest extends $pb.GeneratedMessage {
  factory ConfirmAccessRequest({
    $core.String? attemptId,
    $fixnum.Int64? expectedRevision,
    $core.String? requestId,
    $core.String? totpCode,
    $core.bool? approveStart,
  }) {
    final result = create();
    if (attemptId != null) result.attemptId = attemptId;
    if (expectedRevision != null) result.expectedRevision = expectedRevision;
    if (requestId != null) result.requestId = requestId;
    if (totpCode != null) result.totpCode = totpCode;
    if (approveStart != null) result.approveStart = approveStart;
    return result;
  }

  ConfirmAccessRequest._();

  factory ConfirmAccessRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ConfirmAccessRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, ConfirmAccessRequest_Proof>
      _ConfirmAccessRequest_ProofByTag = {
    4: ConfirmAccessRequest_Proof.totpCode,
    5: ConfirmAccessRequest_Proof.approveStart,
    0: ConfirmAccessRequest_Proof.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ConfirmAccessRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..oo(0, [4, 5])
    ..aOS(1, _omitFieldNames ? '' : 'attemptId')
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'expectedRevision', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOS(3, _omitFieldNames ? '' : 'requestId')
    ..aOS(4, _omitFieldNames ? '' : 'totpCode')
    ..aOB(5, _omitFieldNames ? '' : 'approveStart')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ConfirmAccessRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ConfirmAccessRequest copyWith(void Function(ConfirmAccessRequest) updates) =>
      super.copyWith((message) => updates(message as ConfirmAccessRequest))
          as ConfirmAccessRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ConfirmAccessRequest create() => ConfirmAccessRequest._();
  @$core.override
  ConfirmAccessRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ConfirmAccessRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ConfirmAccessRequest>(create);
  static ConfirmAccessRequest? _defaultInstance;

  @$pb.TagNumber(4)
  @$pb.TagNumber(5)
  ConfirmAccessRequest_Proof whichProof() =>
      _ConfirmAccessRequest_ProofByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(4)
  @$pb.TagNumber(5)
  void clearProof() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(1)
  $core.String get attemptId => $_getSZ(0);
  @$pb.TagNumber(1)
  set attemptId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAttemptId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAttemptId() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get expectedRevision => $_getI64(1);
  @$pb.TagNumber(2)
  set expectedRevision($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasExpectedRevision() => $_has(1);
  @$pb.TagNumber(2)
  void clearExpectedRevision() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get requestId => $_getSZ(2);
  @$pb.TagNumber(3)
  set requestId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRequestId() => $_has(2);
  @$pb.TagNumber(3)
  void clearRequestId() => $_clearField(3);

  /// Secret for Identity only. Never replay after an ambiguous response.
  @$pb.TagNumber(4)
  $core.String get totpCode => $_getSZ(3);
  @$pb.TagNumber(4)
  set totpCode($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasTotpCode() => $_has(3);
  @$pb.TagNumber(4)
  void clearTotpCode() => $_clearField(4);

  /// True only when the server explicitly returned AWAITING_START.
  @$pb.TagNumber(5)
  $core.bool get approveStart => $_getBF(4);
  @$pb.TagNumber(5)
  set approveStart($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasApproveStart() => $_has(4);
  @$pb.TagNumber(5)
  void clearApproveStart() => $_clearField(5);
}

class ConfirmAccessResponse extends $pb.GeneratedMessage {
  factory ConfirmAccessResponse({
    AccessSnapshot? snapshot,
  }) {
    final result = create();
    if (snapshot != null) result.snapshot = snapshot;
    return result;
  }

  ConfirmAccessResponse._();

  factory ConfirmAccessResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ConfirmAccessResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ConfirmAccessResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<AccessSnapshot>(1, _omitFieldNames ? '' : 'snapshot',
        subBuilder: AccessSnapshot.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ConfirmAccessResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ConfirmAccessResponse copyWith(
          void Function(ConfirmAccessResponse) updates) =>
      super.copyWith((message) => updates(message as ConfirmAccessResponse))
          as ConfirmAccessResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ConfirmAccessResponse create() => ConfirmAccessResponse._();
  @$core.override
  ConfirmAccessResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ConfirmAccessResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ConfirmAccessResponse>(create);
  static ConfirmAccessResponse? _defaultInstance;

  @$pb.TagNumber(1)
  AccessSnapshot get snapshot => $_getN(0);
  @$pb.TagNumber(1)
  set snapshot(AccessSnapshot value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSnapshot() => $_has(0);
  @$pb.TagNumber(1)
  void clearSnapshot() => $_clearField(1);
  @$pb.TagNumber(1)
  AccessSnapshot ensureSnapshot() => $_ensure(0);
}

class StreamAttachment extends $pb.GeneratedMessage {
  factory StreamAttachment({
    $2.ProfileRef? profile,
    $core.String? attemptId,
    $core.List<$core.int>? attachSecret,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (attemptId != null) result.attemptId = attemptId;
    if (attachSecret != null) result.attachSecret = attachSecret;
    return result;
  }

  StreamAttachment._();

  factory StreamAttachment.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory StreamAttachment.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StreamAttachment',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$2.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $2.ProfileRef.create)
    ..aOS(2, _omitFieldNames ? '' : 'attemptId')
    ..a<$core.List<$core.int>>(
        3, _omitFieldNames ? '' : 'attachSecret', $pb.PbFieldType.OY)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StreamAttachment clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StreamAttachment copyWith(void Function(StreamAttachment) updates) =>
      super.copyWith((message) => updates(message as StreamAttachment))
          as StreamAttachment;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static StreamAttachment create() => StreamAttachment._();
  @$core.override
  StreamAttachment createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static StreamAttachment getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<StreamAttachment>(create);
  static StreamAttachment? _defaultInstance;

  @$pb.TagNumber(1)
  $2.ProfileRef get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile($2.ProfileRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  $2.ProfileRef ensureProfile() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.String get attemptId => $_getSZ(1);
  @$pb.TagNumber(2)
  set attemptId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAttemptId() => $_has(1);
  @$pb.TagNumber(2)
  void clearAttemptId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.List<$core.int> get attachSecret => $_getN(2);
  @$pb.TagNumber(3)
  set attachSecret($core.List<$core.int> value) => $_setBytes(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAttachSecret() => $_has(2);
  @$pb.TagNumber(3)
  void clearAttachSecret() => $_clearField(3);
}

enum OpenStreamRequest_Frame { attach, data, presenceReply, outcome, notSet }

class OpenStreamRequest extends $pb.GeneratedMessage {
  factory OpenStreamRequest({
    StreamAttachment? attach,
    $core.List<$core.int>? data,
    $core.List<$core.int>? presenceReply,
    ApplicationOutcome? outcome,
  }) {
    final result = create();
    if (attach != null) result.attach = attach;
    if (data != null) result.data = data;
    if (presenceReply != null) result.presenceReply = presenceReply;
    if (outcome != null) result.outcome = outcome;
    return result;
  }

  OpenStreamRequest._();

  factory OpenStreamRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory OpenStreamRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, OpenStreamRequest_Frame>
      _OpenStreamRequest_FrameByTag = {
    1: OpenStreamRequest_Frame.attach,
    2: OpenStreamRequest_Frame.data,
    3: OpenStreamRequest_Frame.presenceReply,
    4: OpenStreamRequest_Frame.outcome,
    0: OpenStreamRequest_Frame.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'OpenStreamRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..oo(0, [1, 2, 3, 4])
    ..aOM<StreamAttachment>(1, _omitFieldNames ? '' : 'attach',
        subBuilder: StreamAttachment.create)
    ..a<$core.List<$core.int>>(
        2, _omitFieldNames ? '' : 'data', $pb.PbFieldType.OY)
    ..a<$core.List<$core.int>>(
        3, _omitFieldNames ? '' : 'presenceReply', $pb.PbFieldType.OY)
    ..aE<ApplicationOutcome>(4, _omitFieldNames ? '' : 'outcome',
        enumValues: ApplicationOutcome.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  OpenStreamRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  OpenStreamRequest copyWith(void Function(OpenStreamRequest) updates) =>
      super.copyWith((message) => updates(message as OpenStreamRequest))
          as OpenStreamRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static OpenStreamRequest create() => OpenStreamRequest._();
  @$core.override
  OpenStreamRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static OpenStreamRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<OpenStreamRequest>(create);
  static OpenStreamRequest? _defaultInstance;

  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  @$pb.TagNumber(4)
  OpenStreamRequest_Frame whichFrame() =>
      _OpenStreamRequest_FrameByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  @$pb.TagNumber(4)
  void clearFrame() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(1)
  StreamAttachment get attach => $_getN(0);
  @$pb.TagNumber(1)
  set attach(StreamAttachment value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasAttach() => $_has(0);
  @$pb.TagNumber(1)
  void clearAttach() => $_clearField(1);
  @$pb.TagNumber(1)
  StreamAttachment ensureAttach() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.List<$core.int> get data => $_getN(1);
  @$pb.TagNumber(2)
  set data($core.List<$core.int> value) => $_setBytes(1, value);
  @$pb.TagNumber(2)
  $core.bool hasData() => $_has(1);
  @$pb.TagNumber(2)
  void clearData() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.List<$core.int> get presenceReply => $_getN(2);
  @$pb.TagNumber(3)
  set presenceReply($core.List<$core.int> value) => $_setBytes(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPresenceReply() => $_has(2);
  @$pb.TagNumber(3)
  void clearPresenceReply() => $_clearField(3);

  @$pb.TagNumber(4)
  ApplicationOutcome get outcome => $_getN(3);
  @$pb.TagNumber(4)
  set outcome(ApplicationOutcome value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasOutcome() => $_has(3);
  @$pb.TagNumber(4)
  void clearOutcome() => $_clearField(4);
}

class StreamReady extends $pb.GeneratedMessage {
  factory StreamReady({
    ResourceRef? resource,
    $core.String? targetServerName,
    $core.String? sessionId,
  }) {
    final result = create();
    if (resource != null) result.resource = resource;
    if (targetServerName != null) result.targetServerName = targetServerName;
    if (sessionId != null) result.sessionId = sessionId;
    return result;
  }

  StreamReady._();

  factory StreamReady.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory StreamReady.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StreamReady',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<ResourceRef>(1, _omitFieldNames ? '' : 'resource',
        subBuilder: ResourceRef.create)
    ..aOS(2, _omitFieldNames ? '' : 'targetServerName')
    ..aOS(3, _omitFieldNames ? '' : 'sessionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StreamReady clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StreamReady copyWith(void Function(StreamReady) updates) =>
      super.copyWith((message) => updates(message as StreamReady))
          as StreamReady;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static StreamReady create() => StreamReady._();
  @$core.override
  StreamReady createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static StreamReady getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<StreamReady>(create);
  static StreamReady? _defaultInstance;

  @$pb.TagNumber(1)
  ResourceRef get resource => $_getN(0);
  @$pb.TagNumber(1)
  set resource(ResourceRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasResource() => $_has(0);
  @$pb.TagNumber(1)
  void clearResource() => $_clearField(1);
  @$pb.TagNumber(1)
  ResourceRef ensureResource() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.String get targetServerName => $_getSZ(1);
  @$pb.TagNumber(2)
  set targetServerName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTargetServerName() => $_has(1);
  @$pb.TagNumber(2)
  void clearTargetServerName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get sessionId => $_getSZ(2);
  @$pb.TagNumber(3)
  set sessionId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSessionId() => $_has(2);
  @$pb.TagNumber(3)
  void clearSessionId() => $_clearField(3);
}

enum OpenStreamResponse_Frame { ready, data, presenceProbe, end, notSet }

class OpenStreamResponse extends $pb.GeneratedMessage {
  factory OpenStreamResponse({
    StreamReady? ready,
    $core.List<$core.int>? data,
    $core.List<$core.int>? presenceProbe,
    AccessSnapshot? end,
  }) {
    final result = create();
    if (ready != null) result.ready = ready;
    if (data != null) result.data = data;
    if (presenceProbe != null) result.presenceProbe = presenceProbe;
    if (end != null) result.end = end;
    return result;
  }

  OpenStreamResponse._();

  factory OpenStreamResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory OpenStreamResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, OpenStreamResponse_Frame>
      _OpenStreamResponse_FrameByTag = {
    1: OpenStreamResponse_Frame.ready,
    2: OpenStreamResponse_Frame.data,
    3: OpenStreamResponse_Frame.presenceProbe,
    4: OpenStreamResponse_Frame.end,
    0: OpenStreamResponse_Frame.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'OpenStreamResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..oo(0, [1, 2, 3, 4])
    ..aOM<StreamReady>(1, _omitFieldNames ? '' : 'ready',
        subBuilder: StreamReady.create)
    ..a<$core.List<$core.int>>(
        2, _omitFieldNames ? '' : 'data', $pb.PbFieldType.OY)
    ..a<$core.List<$core.int>>(
        3, _omitFieldNames ? '' : 'presenceProbe', $pb.PbFieldType.OY)
    ..aOM<AccessSnapshot>(4, _omitFieldNames ? '' : 'end',
        subBuilder: AccessSnapshot.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  OpenStreamResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  OpenStreamResponse copyWith(void Function(OpenStreamResponse) updates) =>
      super.copyWith((message) => updates(message as OpenStreamResponse))
          as OpenStreamResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static OpenStreamResponse create() => OpenStreamResponse._();
  @$core.override
  OpenStreamResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static OpenStreamResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<OpenStreamResponse>(create);
  static OpenStreamResponse? _defaultInstance;

  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  @$pb.TagNumber(4)
  OpenStreamResponse_Frame whichFrame() =>
      _OpenStreamResponse_FrameByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  @$pb.TagNumber(4)
  void clearFrame() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(1)
  StreamReady get ready => $_getN(0);
  @$pb.TagNumber(1)
  set ready(StreamReady value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasReady() => $_has(0);
  @$pb.TagNumber(1)
  void clearReady() => $_clearField(1);
  @$pb.TagNumber(1)
  StreamReady ensureReady() => $_ensure(0);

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

  @$pb.TagNumber(4)
  AccessSnapshot get end => $_getN(3);
  @$pb.TagNumber(4)
  set end(AccessSnapshot value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasEnd() => $_has(3);
  @$pb.TagNumber(4)
  void clearEnd() => $_clearField(4);
  @$pb.TagNumber(4)
  AccessSnapshot ensureEnd() => $_ensure(3);
}

class CloseAccessRequest extends $pb.GeneratedMessage {
  factory CloseAccessRequest({
    $core.String? launchId,
    $core.String? requestId,
  }) {
    final result = create();
    if (launchId != null) result.launchId = launchId;
    if (requestId != null) result.requestId = requestId;
    return result;
  }

  CloseAccessRequest._();

  factory CloseAccessRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory CloseAccessRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CloseAccessRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'launchId')
    ..aOS(2, _omitFieldNames ? '' : 'requestId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CloseAccessRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CloseAccessRequest copyWith(void Function(CloseAccessRequest) updates) =>
      super.copyWith((message) => updates(message as CloseAccessRequest))
          as CloseAccessRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static CloseAccessRequest create() => CloseAccessRequest._();
  @$core.override
  CloseAccessRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static CloseAccessRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CloseAccessRequest>(create);
  static CloseAccessRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get launchId => $_getSZ(0);
  @$pb.TagNumber(1)
  set launchId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasLaunchId() => $_has(0);
  @$pb.TagNumber(1)
  void clearLaunchId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get requestId => $_getSZ(1);
  @$pb.TagNumber(2)
  set requestId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRequestId() => $_has(1);
  @$pb.TagNumber(2)
  void clearRequestId() => $_clearField(2);
}

class CloseAccessResponse extends $pb.GeneratedMessage {
  factory CloseAccessResponse({
    AccessSnapshot? snapshot,
  }) {
    final result = create();
    if (snapshot != null) result.snapshot = snapshot;
    return result;
  }

  CloseAccessResponse._();

  factory CloseAccessResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory CloseAccessResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CloseAccessResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<AccessSnapshot>(1, _omitFieldNames ? '' : 'snapshot',
        subBuilder: AccessSnapshot.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CloseAccessResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CloseAccessResponse copyWith(void Function(CloseAccessResponse) updates) =>
      super.copyWith((message) => updates(message as CloseAccessResponse))
          as CloseAccessResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static CloseAccessResponse create() => CloseAccessResponse._();
  @$core.override
  CloseAccessResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static CloseAccessResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CloseAccessResponse>(create);
  static CloseAccessResponse? _defaultInstance;

  @$pb.TagNumber(1)
  AccessSnapshot get snapshot => $_getN(0);
  @$pb.TagNumber(1)
  set snapshot(AccessSnapshot value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSnapshot() => $_has(0);
  @$pb.TagNumber(1)
  void clearSnapshot() => $_clearField(1);
  @$pb.TagNumber(1)
  AccessSnapshot ensureSnapshot() => $_ensure(0);
}

/// First frame. The requested ID must match a verified installation, process,
/// profile and OS session. Registration alone never authorizes incoming traffic.
class HandlerRegistration extends $pb.GeneratedMessage {
  factory HandlerRegistration({
    $2.ProfileRef? profile,
    $core.String? handlerId,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (handlerId != null) result.handlerId = handlerId;
    return result;
  }

  HandlerRegistration._();

  factory HandlerRegistration.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory HandlerRegistration.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'HandlerRegistration',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$2.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $2.ProfileRef.create)
    ..aOS(2, _omitFieldNames ? '' : 'handlerId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HandlerRegistration clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HandlerRegistration copyWith(void Function(HandlerRegistration) updates) =>
      super.copyWith((message) => updates(message as HandlerRegistration))
          as HandlerRegistration;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static HandlerRegistration create() => HandlerRegistration._();
  @$core.override
  HandlerRegistration createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static HandlerRegistration getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<HandlerRegistration>(create);
  static HandlerRegistration? _defaultInstance;

  @$pb.TagNumber(1)
  $2.ProfileRef get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile($2.ProfileRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  $2.ProfileRef ensureProfile() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.String get handlerId => $_getSZ(1);
  @$pb.TagNumber(2)
  set handlerId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasHandlerId() => $_has(1);
  @$pb.TagNumber(2)
  void clearHandlerId() => $_clearField(2);
}

class HandlerOffer extends $pb.GeneratedMessage {
  factory HandlerOffer({
    $core.String? sessionId,
    $core.String? operatorUserId,
    $core.String? sourceNodeId,
    $core.String? sourceRegistrationId,
    ResourceRef? resource,
    $core.String? actionId,
    $1.Timestamp? accessUntil,
    $core.List<$core.int>? challenge,
    $core.String? handlerId,
  }) {
    final result = create();
    if (sessionId != null) result.sessionId = sessionId;
    if (operatorUserId != null) result.operatorUserId = operatorUserId;
    if (sourceNodeId != null) result.sourceNodeId = sourceNodeId;
    if (sourceRegistrationId != null)
      result.sourceRegistrationId = sourceRegistrationId;
    if (resource != null) result.resource = resource;
    if (actionId != null) result.actionId = actionId;
    if (accessUntil != null) result.accessUntil = accessUntil;
    if (challenge != null) result.challenge = challenge;
    if (handlerId != null) result.handlerId = handlerId;
    return result;
  }

  HandlerOffer._();

  factory HandlerOffer.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory HandlerOffer.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'HandlerOffer',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'operatorUserId')
    ..aOS(3, _omitFieldNames ? '' : 'sourceNodeId')
    ..aOS(4, _omitFieldNames ? '' : 'sourceRegistrationId')
    ..aOM<ResourceRef>(5, _omitFieldNames ? '' : 'resource',
        subBuilder: ResourceRef.create)
    ..aOS(6, _omitFieldNames ? '' : 'actionId')
    ..aOM<$1.Timestamp>(7, _omitFieldNames ? '' : 'accessUntil',
        subBuilder: $1.Timestamp.create)
    ..a<$core.List<$core.int>>(
        8, _omitFieldNames ? '' : 'challenge', $pb.PbFieldType.OY)
    ..aOS(9, _omitFieldNames ? '' : 'handlerId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HandlerOffer clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HandlerOffer copyWith(void Function(HandlerOffer) updates) =>
      super.copyWith((message) => updates(message as HandlerOffer))
          as HandlerOffer;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static HandlerOffer create() => HandlerOffer._();
  @$core.override
  HandlerOffer createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static HandlerOffer getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<HandlerOffer>(create);
  static HandlerOffer? _defaultInstance;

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
  $core.String get sourceRegistrationId => $_getSZ(3);
  @$pb.TagNumber(4)
  set sourceRegistrationId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasSourceRegistrationId() => $_has(3);
  @$pb.TagNumber(4)
  void clearSourceRegistrationId() => $_clearField(4);

  @$pb.TagNumber(5)
  ResourceRef get resource => $_getN(4);
  @$pb.TagNumber(5)
  set resource(ResourceRef value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasResource() => $_has(4);
  @$pb.TagNumber(5)
  void clearResource() => $_clearField(5);
  @$pb.TagNumber(5)
  ResourceRef ensureResource() => $_ensure(4);

  @$pb.TagNumber(6)
  $core.String get actionId => $_getSZ(5);
  @$pb.TagNumber(6)
  set actionId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasActionId() => $_has(5);
  @$pb.TagNumber(6)
  void clearActionId() => $_clearField(6);

  @$pb.TagNumber(7)
  $1.Timestamp get accessUntil => $_getN(6);
  @$pb.TagNumber(7)
  set accessUntil($1.Timestamp value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasAccessUntil() => $_has(6);
  @$pb.TagNumber(7)
  void clearAccessUntil() => $_clearField(7);
  @$pb.TagNumber(7)
  $1.Timestamp ensureAccessUntil() => $_ensure(6);

  @$pb.TagNumber(8)
  $core.List<$core.int> get challenge => $_getN(7);
  @$pb.TagNumber(8)
  set challenge($core.List<$core.int> value) => $_setBytes(7, value);
  @$pb.TagNumber(8)
  $core.bool hasChallenge() => $_has(7);
  @$pb.TagNumber(8)
  void clearChallenge() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get handlerId => $_getSZ(8);
  @$pb.TagNumber(9)
  set handlerId($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasHandlerId() => $_has(8);
  @$pb.TagNumber(9)
  void clearHandlerId() => $_clearField(9);
}

class HandlerDecision extends $pb.GeneratedMessage {
  factory HandlerDecision({
    $core.String? sessionId,
    $core.List<$core.int>? challenge,
    $core.String? acceptedActionId,
  }) {
    final result = create();
    if (sessionId != null) result.sessionId = sessionId;
    if (challenge != null) result.challenge = challenge;
    if (acceptedActionId != null) result.acceptedActionId = acceptedActionId;
    return result;
  }

  HandlerDecision._();

  factory HandlerDecision.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory HandlerDecision.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'HandlerDecision',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..a<$core.List<$core.int>>(
        2, _omitFieldNames ? '' : 'challenge', $pb.PbFieldType.OY)
    ..aOS(3, _omitFieldNames ? '' : 'acceptedActionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HandlerDecision clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HandlerDecision copyWith(void Function(HandlerDecision) updates) =>
      super.copyWith((message) => updates(message as HandlerDecision))
          as HandlerDecision;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static HandlerDecision create() => HandlerDecision._();
  @$core.override
  HandlerDecision createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static HandlerDecision getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<HandlerDecision>(create);
  static HandlerDecision? _defaultInstance;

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

  /// Echo the exact offered action to accept. Absence or mismatch denies.
  @$pb.TagNumber(3)
  $core.String get acceptedActionId => $_getSZ(2);
  @$pb.TagNumber(3)
  set acceptedActionId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAcceptedActionId() => $_has(2);
  @$pb.TagNumber(3)
  void clearAcceptedActionId() => $_clearField(3);
}

enum ServeRequest_Frame { register, decision, data, stop, notSet }

class ServeRequest extends $pb.GeneratedMessage {
  factory ServeRequest({
    HandlerRegistration? register,
    HandlerDecision? decision,
    $core.List<$core.int>? data,
    $core.bool? stop,
  }) {
    final result = create();
    if (register != null) result.register = register;
    if (decision != null) result.decision = decision;
    if (data != null) result.data = data;
    if (stop != null) result.stop = stop;
    return result;
  }

  ServeRequest._();

  factory ServeRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ServeRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, ServeRequest_Frame>
      _ServeRequest_FrameByTag = {
    1: ServeRequest_Frame.register,
    2: ServeRequest_Frame.decision,
    3: ServeRequest_Frame.data,
    4: ServeRequest_Frame.stop,
    0: ServeRequest_Frame.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ServeRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..oo(0, [1, 2, 3, 4])
    ..aOM<HandlerRegistration>(1, _omitFieldNames ? '' : 'register',
        subBuilder: HandlerRegistration.create)
    ..aOM<HandlerDecision>(2, _omitFieldNames ? '' : 'decision',
        subBuilder: HandlerDecision.create)
    ..a<$core.List<$core.int>>(
        3, _omitFieldNames ? '' : 'data', $pb.PbFieldType.OY)
    ..aOB(4, _omitFieldNames ? '' : 'stop')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ServeRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ServeRequest copyWith(void Function(ServeRequest) updates) =>
      super.copyWith((message) => updates(message as ServeRequest))
          as ServeRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ServeRequest create() => ServeRequest._();
  @$core.override
  ServeRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ServeRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ServeRequest>(create);
  static ServeRequest? _defaultInstance;

  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  @$pb.TagNumber(4)
  ServeRequest_Frame whichFrame() => _ServeRequest_FrameByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  @$pb.TagNumber(4)
  void clearFrame() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(1)
  HandlerRegistration get register => $_getN(0);
  @$pb.TagNumber(1)
  set register(HandlerRegistration value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasRegister() => $_has(0);
  @$pb.TagNumber(1)
  void clearRegister() => $_clearField(1);
  @$pb.TagNumber(1)
  HandlerRegistration ensureRegister() => $_ensure(0);

  @$pb.TagNumber(2)
  HandlerDecision get decision => $_getN(1);
  @$pb.TagNumber(2)
  set decision(HandlerDecision value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasDecision() => $_has(1);
  @$pb.TagNumber(2)
  void clearDecision() => $_clearField(2);
  @$pb.TagNumber(2)
  HandlerDecision ensureDecision() => $_ensure(1);

  @$pb.TagNumber(3)
  $core.List<$core.int> get data => $_getN(2);
  @$pb.TagNumber(3)
  set data($core.List<$core.int> value) => $_setBytes(2, value);
  @$pb.TagNumber(3)
  $core.bool hasData() => $_has(2);
  @$pb.TagNumber(3)
  void clearData() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get stop => $_getBF(3);
  @$pb.TagNumber(4)
  set stop($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasStop() => $_has(3);
  @$pb.TagNumber(4)
  void clearStop() => $_clearField(4);
}

enum ServeResponse_Frame { offer, ready, data, end, notSet }

class ServeResponse extends $pb.GeneratedMessage {
  factory ServeResponse({
    HandlerOffer? offer,
    $core.bool? ready,
    $core.List<$core.int>? data,
    AccessReason? end,
  }) {
    final result = create();
    if (offer != null) result.offer = offer;
    if (ready != null) result.ready = ready;
    if (data != null) result.data = data;
    if (end != null) result.end = end;
    return result;
  }

  ServeResponse._();

  factory ServeResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ServeResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, ServeResponse_Frame>
      _ServeResponse_FrameByTag = {
    1: ServeResponse_Frame.offer,
    2: ServeResponse_Frame.ready,
    3: ServeResponse_Frame.data,
    4: ServeResponse_Frame.end,
    0: ServeResponse_Frame.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ServeResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..oo(0, [1, 2, 3, 4])
    ..aOM<HandlerOffer>(1, _omitFieldNames ? '' : 'offer',
        subBuilder: HandlerOffer.create)
    ..aOB(2, _omitFieldNames ? '' : 'ready')
    ..a<$core.List<$core.int>>(
        3, _omitFieldNames ? '' : 'data', $pb.PbFieldType.OY)
    ..aE<AccessReason>(4, _omitFieldNames ? '' : 'end',
        enumValues: AccessReason.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ServeResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ServeResponse copyWith(void Function(ServeResponse) updates) =>
      super.copyWith((message) => updates(message as ServeResponse))
          as ServeResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ServeResponse create() => ServeResponse._();
  @$core.override
  ServeResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ServeResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ServeResponse>(create);
  static ServeResponse? _defaultInstance;

  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  @$pb.TagNumber(4)
  ServeResponse_Frame whichFrame() =>
      _ServeResponse_FrameByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(1)
  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  @$pb.TagNumber(4)
  void clearFrame() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(1)
  HandlerOffer get offer => $_getN(0);
  @$pb.TagNumber(1)
  set offer(HandlerOffer value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasOffer() => $_has(0);
  @$pb.TagNumber(1)
  void clearOffer() => $_clearField(1);
  @$pb.TagNumber(1)
  HandlerOffer ensureOffer() => $_ensure(0);

  /// True only after acceptance and a fresh check of the exact lease.
  @$pb.TagNumber(2)
  $core.bool get ready => $_getBF(1);
  @$pb.TagNumber(2)
  set ready($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasReady() => $_has(1);
  @$pb.TagNumber(2)
  void clearReady() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.List<$core.int> get data => $_getN(2);
  @$pb.TagNumber(3)
  set data($core.List<$core.int> value) => $_setBytes(2, value);
  @$pb.TagNumber(3)
  $core.bool hasData() => $_has(2);
  @$pb.TagNumber(3)
  void clearData() => $_clearField(3);

  @$pb.TagNumber(4)
  AccessReason get end => $_getN(3);
  @$pb.TagNumber(4)
  set end(AccessReason value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasEnd() => $_has(3);
  @$pb.TagNumber(4)
  void clearEnd() => $_clearField(4);
}

class Core {
  static final launchCaller = $pb.Extension<LaunchCaller>(
      _omitMessageNames ? '' : 'google.protobuf.MethodOptions',
      _omitFieldNames ? '' : 'launchCaller',
      51002,
      $pb.PbFieldType.OE,
      defaultOrMaker: LaunchCaller.LAUNCH_CALLER_UNSPECIFIED,
      valueOf: LaunchCaller.valueOf,
      enumValues: LaunchCaller.values);
  static void registerAllExtensions($pb.ExtensionRegistry registry) {
    registry.add(launchCaller);
  }
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');

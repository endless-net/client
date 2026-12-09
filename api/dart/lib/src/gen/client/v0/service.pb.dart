// This is a generated file - do not edit.
//
// Generated from client/v0/service.proto.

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
    as $7;

import 'common.pb.dart' as $4;
import 'features.pb.dart' as $6;
import 'runtime.pb.dart' as $5;
import 'service.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'service.pbenum.dart';

class GetRuntimeInfoRequest extends $pb.GeneratedMessage {
  factory GetRuntimeInfoRequest() => create();

  GetRuntimeInfoRequest._();

  factory GetRuntimeInfoRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetRuntimeInfoRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetRuntimeInfoRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetRuntimeInfoRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetRuntimeInfoRequest copyWith(
          void Function(GetRuntimeInfoRequest) updates) =>
      super.copyWith((message) => updates(message as GetRuntimeInfoRequest))
          as GetRuntimeInfoRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetRuntimeInfoRequest create() => GetRuntimeInfoRequest._();
  @$core.override
  GetRuntimeInfoRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetRuntimeInfoRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetRuntimeInfoRequest>(create);
  static GetRuntimeInfoRequest? _defaultInstance;
}

class GetRuntimeInfoResponse extends $pb.GeneratedMessage {
  factory GetRuntimeInfoResponse({
    $4.RuntimeInfo? runtime,
  }) {
    final result = create();
    if (runtime != null) result.runtime = runtime;
    return result;
  }

  GetRuntimeInfoResponse._();

  factory GetRuntimeInfoResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetRuntimeInfoResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetRuntimeInfoResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.RuntimeInfo>(1, _omitFieldNames ? '' : 'runtime',
        subBuilder: $4.RuntimeInfo.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetRuntimeInfoResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetRuntimeInfoResponse copyWith(
          void Function(GetRuntimeInfoResponse) updates) =>
      super.copyWith((message) => updates(message as GetRuntimeInfoResponse))
          as GetRuntimeInfoResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetRuntimeInfoResponse create() => GetRuntimeInfoResponse._();
  @$core.override
  GetRuntimeInfoResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetRuntimeInfoResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetRuntimeInfoResponse>(create);
  static GetRuntimeInfoResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $4.RuntimeInfo get runtime => $_getN(0);
  @$pb.TagNumber(1)
  set runtime($4.RuntimeInfo value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasRuntime() => $_has(0);
  @$pb.TagNumber(1)
  void clearRuntime() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.RuntimeInfo ensureRuntime() => $_ensure(0);
}

class GetStatusRequest extends $pb.GeneratedMessage {
  factory GetStatusRequest() => create();

  GetStatusRequest._();

  factory GetStatusRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetStatusRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetStatusRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetStatusRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetStatusRequest copyWith(void Function(GetStatusRequest) updates) =>
      super.copyWith((message) => updates(message as GetStatusRequest))
          as GetStatusRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetStatusRequest create() => GetStatusRequest._();
  @$core.override
  GetStatusRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetStatusRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetStatusRequest>(create);
  static GetStatusRequest? _defaultInstance;
}

class GetStatusResponse extends $pb.GeneratedMessage {
  factory GetStatusResponse({
    $5.Status? status,
  }) {
    final result = create();
    if (status != null) result.status = status;
    return result;
  }

  GetStatusResponse._();

  factory GetStatusResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetStatusResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetStatusResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$5.Status>(1, _omitFieldNames ? '' : 'status',
        subBuilder: $5.Status.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetStatusResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetStatusResponse copyWith(void Function(GetStatusResponse) updates) =>
      super.copyWith((message) => updates(message as GetStatusResponse))
          as GetStatusResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetStatusResponse create() => GetStatusResponse._();
  @$core.override
  GetStatusResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetStatusResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetStatusResponse>(create);
  static GetStatusResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $5.Status get status => $_getN(0);
  @$pb.TagNumber(1)
  set status($5.Status value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasStatus() => $_has(0);
  @$pb.TagNumber(1)
  void clearStatus() => $_clearField(1);
  @$pb.TagNumber(1)
  $5.Status ensureStatus() => $_ensure(0);
}

class WatchEventsRequest extends $pb.GeneratedMessage {
  factory WatchEventsRequest() => create();

  WatchEventsRequest._();

  factory WatchEventsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory WatchEventsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'WatchEventsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchEventsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchEventsRequest copyWith(void Function(WatchEventsRequest) updates) =>
      super.copyWith((message) => updates(message as WatchEventsRequest))
          as WatchEventsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static WatchEventsRequest create() => WatchEventsRequest._();
  @$core.override
  WatchEventsRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static WatchEventsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<WatchEventsRequest>(create);
  static WatchEventsRequest? _defaultInstance;
}

class EnrollRequest extends $pb.GeneratedMessage {
  factory EnrollRequest({
    $4.MutationContext? mutation,
    $4.ProfileRef? profile,
    $5.EnrollmentMode? mode,
    $core.String? hostname,
    $core.String? requestId,
    JoinTokenEnrollment? joinTokenEnrollment,
  }) {
    final result = create();
    if (mutation != null) result.mutation = mutation;
    if (profile != null) result.profile = profile;
    if (mode != null) result.mode = mode;
    if (hostname != null) result.hostname = hostname;
    if (requestId != null) result.requestId = requestId;
    if (joinTokenEnrollment != null)
      result.joinTokenEnrollment = joinTokenEnrollment;
    return result;
  }

  EnrollRequest._();

  factory EnrollRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory EnrollRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'EnrollRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.MutationContext>(1, _omitFieldNames ? '' : 'mutation',
        subBuilder: $4.MutationContext.create)
    ..aOM<$4.ProfileRef>(2, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aE<$5.EnrollmentMode>(3, _omitFieldNames ? '' : 'mode',
        enumValues: $5.EnrollmentMode.values)
    ..aOS(4, _omitFieldNames ? '' : 'hostname')
    ..aOS(7, _omitFieldNames ? '' : 'requestId')
    ..aOM<JoinTokenEnrollment>(8, _omitFieldNames ? '' : 'joinTokenEnrollment',
        subBuilder: JoinTokenEnrollment.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  EnrollRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  EnrollRequest copyWith(void Function(EnrollRequest) updates) =>
      super.copyWith((message) => updates(message as EnrollRequest))
          as EnrollRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static EnrollRequest create() => EnrollRequest._();
  @$core.override
  EnrollRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static EnrollRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<EnrollRequest>(create);
  static EnrollRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.MutationContext get mutation => $_getN(0);
  @$pb.TagNumber(1)
  set mutation($4.MutationContext value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMutation() => $_has(0);
  @$pb.TagNumber(1)
  void clearMutation() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.MutationContext ensureMutation() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ProfileRef get profile => $_getN(1);
  @$pb.TagNumber(2)
  set profile($4.ProfileRef value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProfile() => $_has(1);
  @$pb.TagNumber(2)
  void clearProfile() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.ProfileRef ensureProfile() => $_ensure(1);

  @$pb.TagNumber(3)
  $5.EnrollmentMode get mode => $_getN(2);
  @$pb.TagNumber(3)
  set mode($5.EnrollmentMode value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasMode() => $_has(2);
  @$pb.TagNumber(3)
  void clearMode() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get hostname => $_getSZ(3);
  @$pb.TagNumber(4)
  set hostname($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasHostname() => $_has(3);
  @$pb.TagNumber(4)
  void clearHostname() => $_clearField(4);

  /// Canonical UUID generated by the caller. The daemon persists the original
  /// request before remote effects. Use current lookup after an uncertain ACK;
  /// never blindly retry Enroll with a new UUID. Same caller,
  /// profile/origin/mode/hostname and identity binding returns the same attempt.
  /// Changed input conflicts. MutationContext is a separate concurrency check.
  @$pb.TagNumber(7)
  $core.String get requestId => $_getSZ(4);
  @$pb.TagNumber(7)
  set requestId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(7)
  $core.bool hasRequestId() => $_has(4);
  @$pb.TagNumber(7)
  void clearRequestId() => $_clearField(7);

  /// Absent: start native login through Identity. Present: enroll directly in
  /// the specified Account/Network with the owner's registration key. A present
  /// but incomplete target is invalid and must never start a native login.
  /// Its target and key binding participate in the request_id conflict check.
  @$pb.TagNumber(8)
  JoinTokenEnrollment get joinTokenEnrollment => $_getN(5);
  @$pb.TagNumber(8)
  set joinTokenEnrollment(JoinTokenEnrollment value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasJoinTokenEnrollment() => $_has(5);
  @$pb.TagNumber(8)
  void clearJoinTokenEnrollment() => $_clearField(8);
  @$pb.TagNumber(8)
  JoinTokenEnrollment ensureJoinTokenEnrollment() => $_ensure(5);
}

class EnrollResponse extends $pb.GeneratedMessage {
  factory EnrollResponse({
    $5.EnrollmentAttempt? attempt,
  }) {
    final result = create();
    if (attempt != null) result.attempt = attempt;
    return result;
  }

  EnrollResponse._();

  factory EnrollResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory EnrollResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'EnrollResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$5.EnrollmentAttempt>(3, _omitFieldNames ? '' : 'attempt',
        subBuilder: $5.EnrollmentAttempt.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  EnrollResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  EnrollResponse copyWith(void Function(EnrollResponse) updates) =>
      super.copyWith((message) => updates(message as EnrollResponse))
          as EnrollResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static EnrollResponse create() => EnrollResponse._();
  @$core.override
  EnrollResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static EnrollResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<EnrollResponse>(create);
  static EnrollResponse? _defaultInstance;

  @$pb.TagNumber(3)
  $5.EnrollmentAttempt get attempt => $_getN(0);
  @$pb.TagNumber(3)
  set attempt($5.EnrollmentAttempt value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasAttempt() => $_has(0);
  @$pb.TagNumber(3)
  void clearAttempt() => $_clearField(3);
  @$pb.TagNumber(3)
  $5.EnrollmentAttempt ensureAttempt() => $_ensure(0);
}

enum GetEnrollmentAttemptRequest_Selector {
  attemptId,
  requestId,
  current,
  notSet
}

class GetEnrollmentAttemptRequest extends $pb.GeneratedMessage {
  factory GetEnrollmentAttemptRequest({
    $4.ProfileRef? profile,
    $core.String? attemptId,
    $core.String? requestId,
    $core.bool? current,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (attemptId != null) result.attemptId = attemptId;
    if (requestId != null) result.requestId = requestId;
    if (current != null) result.current = current;
    return result;
  }

  GetEnrollmentAttemptRequest._();

  factory GetEnrollmentAttemptRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetEnrollmentAttemptRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, GetEnrollmentAttemptRequest_Selector>
      _GetEnrollmentAttemptRequest_SelectorByTag = {
    2: GetEnrollmentAttemptRequest_Selector.attemptId,
    3: GetEnrollmentAttemptRequest_Selector.requestId,
    4: GetEnrollmentAttemptRequest_Selector.current,
    0: GetEnrollmentAttemptRequest_Selector.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetEnrollmentAttemptRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..oo(0, [2, 3, 4])
    ..aOM<$4.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aOS(2, _omitFieldNames ? '' : 'attemptId')
    ..aOS(3, _omitFieldNames ? '' : 'requestId')
    ..aOB(4, _omitFieldNames ? '' : 'current')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetEnrollmentAttemptRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetEnrollmentAttemptRequest copyWith(
          void Function(GetEnrollmentAttemptRequest) updates) =>
      super.copyWith(
              (message) => updates(message as GetEnrollmentAttemptRequest))
          as GetEnrollmentAttemptRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetEnrollmentAttemptRequest create() =>
      GetEnrollmentAttemptRequest._();
  @$core.override
  GetEnrollmentAttemptRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetEnrollmentAttemptRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetEnrollmentAttemptRequest>(create);
  static GetEnrollmentAttemptRequest? _defaultInstance;

  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  @$pb.TagNumber(4)
  GetEnrollmentAttemptRequest_Selector whichSelector() =>
      _GetEnrollmentAttemptRequest_SelectorByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  @$pb.TagNumber(4)
  void clearSelector() => $_clearField($_whichOneof(0));

  /// Empty profile means the active profile. OS owner authorization is mandatory;
  /// this read never claims an unowned installation or exports native grants.
  @$pb.TagNumber(1)
  $4.ProfileRef get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile($4.ProfileRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ProfileRef ensureProfile() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.String get attemptId => $_getSZ(1);
  @$pb.TagNumber(2)
  set attemptId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAttemptId() => $_has(1);
  @$pb.TagNumber(2)
  void clearAttemptId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get requestId => $_getSZ(2);
  @$pb.TagNumber(3)
  set requestId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRequestId() => $_has(2);
  @$pb.TagNumber(3)
  void clearRequestId() => $_clearField(3);

  /// Only true is valid: return the existing attempt for this profile, including
  /// a terminal/uncertain outcome. No attempt -> NotFound; foreign caller ->
  /// PermissionDenied. False or absent decoded selector -> InvalidArgument.
  /// Exactly one decoded typed oneof is used. Standard binary protobuf last-wins
  /// semantics apply to repeated wire selectors; no custom wire codec is implied.
  /// This allows a new CLI lifetime to reattach without a private local journal.
  @$pb.TagNumber(4)
  $core.bool get current => $_getBF(3);
  @$pb.TagNumber(4)
  set current($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasCurrent() => $_has(3);
  @$pb.TagNumber(4)
  void clearCurrent() => $_clearField(4);
}

class GetEnrollmentAttemptResponse extends $pb.GeneratedMessage {
  factory GetEnrollmentAttemptResponse({
    $5.EnrollmentAttempt? attempt,
  }) {
    final result = create();
    if (attempt != null) result.attempt = attempt;
    return result;
  }

  GetEnrollmentAttemptResponse._();

  factory GetEnrollmentAttemptResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetEnrollmentAttemptResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetEnrollmentAttemptResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$5.EnrollmentAttempt>(1, _omitFieldNames ? '' : 'attempt',
        subBuilder: $5.EnrollmentAttempt.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetEnrollmentAttemptResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetEnrollmentAttemptResponse copyWith(
          void Function(GetEnrollmentAttemptResponse) updates) =>
      super.copyWith(
              (message) => updates(message as GetEnrollmentAttemptResponse))
          as GetEnrollmentAttemptResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetEnrollmentAttemptResponse create() =>
      GetEnrollmentAttemptResponse._();
  @$core.override
  GetEnrollmentAttemptResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetEnrollmentAttemptResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetEnrollmentAttemptResponse>(create);
  static GetEnrollmentAttemptResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $5.EnrollmentAttempt get attempt => $_getN(0);
  @$pb.TagNumber(1)
  set attempt($5.EnrollmentAttempt value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasAttempt() => $_has(0);
  @$pb.TagNumber(1)
  void clearAttempt() => $_clearField(1);
  @$pb.TagNumber(1)
  $5.EnrollmentAttempt ensureAttempt() => $_ensure(0);
}

class ListEnrollmentTargetsRequest extends $pb.GeneratedMessage {
  factory ListEnrollmentTargetsRequest({
    $4.ProfileRef? profile,
    $core.String? attemptId,
    $4.PageRequest? page,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (attemptId != null) result.attemptId = attemptId;
    if (page != null) result.page = page;
    return result;
  }

  ListEnrollmentTargetsRequest._();

  factory ListEnrollmentTargetsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListEnrollmentTargetsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListEnrollmentTargetsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aOS(2, _omitFieldNames ? '' : 'attemptId')
    ..aOM<$4.PageRequest>(3, _omitFieldNames ? '' : 'page',
        subBuilder: $4.PageRequest.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListEnrollmentTargetsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListEnrollmentTargetsRequest copyWith(
          void Function(ListEnrollmentTargetsRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ListEnrollmentTargetsRequest))
          as ListEnrollmentTargetsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListEnrollmentTargetsRequest create() =>
      ListEnrollmentTargetsRequest._();
  @$core.override
  ListEnrollmentTargetsRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListEnrollmentTargetsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListEnrollmentTargetsRequest>(create);
  static ListEnrollmentTargetsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.ProfileRef get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile($4.ProfileRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ProfileRef ensureProfile() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.String get attemptId => $_getSZ(1);
  @$pb.TagNumber(2)
  set attemptId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAttemptId() => $_has(1);
  @$pb.TagNumber(2)
  void clearAttemptId() => $_clearField(2);

  @$pb.TagNumber(3)
  $4.PageRequest get page => $_getN(2);
  @$pb.TagNumber(3)
  set page($4.PageRequest value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasPage() => $_has(2);
  @$pb.TagNumber(3)
  void clearPage() => $_clearField(3);
  @$pb.TagNumber(3)
  $4.PageRequest ensurePage() => $_ensure(2);
}

class ListEnrollmentTargetsResponse extends $pb.GeneratedMessage {
  factory ListEnrollmentTargetsResponse({
    $core.Iterable<$5.EnrollmentTarget>? targets,
    $4.PageResponse? page,
    $4.SnapshotMetadata? metadata,
  }) {
    final result = create();
    if (targets != null) result.targets.addAll(targets);
    if (page != null) result.page = page;
    if (metadata != null) result.metadata = metadata;
    return result;
  }

  ListEnrollmentTargetsResponse._();

  factory ListEnrollmentTargetsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListEnrollmentTargetsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListEnrollmentTargetsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..pPM<$5.EnrollmentTarget>(1, _omitFieldNames ? '' : 'targets',
        subBuilder: $5.EnrollmentTarget.create)
    ..aOM<$4.PageResponse>(2, _omitFieldNames ? '' : 'page',
        subBuilder: $4.PageResponse.create)
    ..aOM<$4.SnapshotMetadata>(3, _omitFieldNames ? '' : 'metadata',
        subBuilder: $4.SnapshotMetadata.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListEnrollmentTargetsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListEnrollmentTargetsResponse copyWith(
          void Function(ListEnrollmentTargetsResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListEnrollmentTargetsResponse))
          as ListEnrollmentTargetsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListEnrollmentTargetsResponse create() =>
      ListEnrollmentTargetsResponse._();
  @$core.override
  ListEnrollmentTargetsResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListEnrollmentTargetsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListEnrollmentTargetsResponse>(create);
  static ListEnrollmentTargetsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$5.EnrollmentTarget> get targets => $_getList(0);

  @$pb.TagNumber(2)
  $4.PageResponse get page => $_getN(1);
  @$pb.TagNumber(2)
  set page($4.PageResponse value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasPage() => $_has(1);
  @$pb.TagNumber(2)
  void clearPage() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.PageResponse ensurePage() => $_ensure(1);

  @$pb.TagNumber(3)
  $4.SnapshotMetadata get metadata => $_getN(2);
  @$pb.TagNumber(3)
  set metadata($4.SnapshotMetadata value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasMetadata() => $_has(2);
  @$pb.TagNumber(3)
  void clearMetadata() => $_clearField(3);
  @$pb.TagNumber(3)
  $4.SnapshotMetadata ensureMetadata() => $_ensure(2);
}

class SelectEnrollmentTargetRequest extends $pb.GeneratedMessage {
  factory SelectEnrollmentTargetRequest({
    $4.MutationContext? mutation,
    $4.ProfileRef? profile,
    $core.String? attemptId,
    $core.String? accountId,
    $core.String? networkId,
  }) {
    final result = create();
    if (mutation != null) result.mutation = mutation;
    if (profile != null) result.profile = profile;
    if (attemptId != null) result.attemptId = attemptId;
    if (accountId != null) result.accountId = accountId;
    if (networkId != null) result.networkId = networkId;
    return result;
  }

  SelectEnrollmentTargetRequest._();

  factory SelectEnrollmentTargetRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory SelectEnrollmentTargetRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SelectEnrollmentTargetRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.MutationContext>(1, _omitFieldNames ? '' : 'mutation',
        subBuilder: $4.MutationContext.create)
    ..aOM<$4.ProfileRef>(2, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aOS(3, _omitFieldNames ? '' : 'attemptId')
    ..aOS(4, _omitFieldNames ? '' : 'accountId')
    ..aOS(5, _omitFieldNames ? '' : 'networkId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SelectEnrollmentTargetRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SelectEnrollmentTargetRequest copyWith(
          void Function(SelectEnrollmentTargetRequest) updates) =>
      super.copyWith(
              (message) => updates(message as SelectEnrollmentTargetRequest))
          as SelectEnrollmentTargetRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static SelectEnrollmentTargetRequest create() =>
      SelectEnrollmentTargetRequest._();
  @$core.override
  SelectEnrollmentTargetRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static SelectEnrollmentTargetRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SelectEnrollmentTargetRequest>(create);
  static SelectEnrollmentTargetRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.MutationContext get mutation => $_getN(0);
  @$pb.TagNumber(1)
  set mutation($4.MutationContext value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMutation() => $_has(0);
  @$pb.TagNumber(1)
  void clearMutation() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.MutationContext ensureMutation() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ProfileRef get profile => $_getN(1);
  @$pb.TagNumber(2)
  set profile($4.ProfileRef value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProfile() => $_has(1);
  @$pb.TagNumber(2)
  void clearProfile() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.ProfileRef ensureProfile() => $_ensure(1);

  @$pb.TagNumber(3)
  $core.String get attemptId => $_getSZ(2);
  @$pb.TagNumber(3)
  set attemptId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAttemptId() => $_has(2);
  @$pb.TagNumber(3)
  void clearAttemptId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get accountId => $_getSZ(3);
  @$pb.TagNumber(4)
  set accountId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasAccountId() => $_has(3);
  @$pb.TagNumber(4)
  void clearAccountId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get networkId => $_getSZ(4);
  @$pb.TagNumber(5)
  set networkId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasNetworkId() => $_has(4);
  @$pb.TagNumber(5)
  void clearNetworkId() => $_clearField(5);
}

class SelectEnrollmentTargetResponse extends $pb.GeneratedMessage {
  factory SelectEnrollmentTargetResponse({
    $5.EnrollmentAttempt? attempt,
  }) {
    final result = create();
    if (attempt != null) result.attempt = attempt;
    return result;
  }

  SelectEnrollmentTargetResponse._();

  factory SelectEnrollmentTargetResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory SelectEnrollmentTargetResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SelectEnrollmentTargetResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$5.EnrollmentAttempt>(1, _omitFieldNames ? '' : 'attempt',
        subBuilder: $5.EnrollmentAttempt.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SelectEnrollmentTargetResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SelectEnrollmentTargetResponse copyWith(
          void Function(SelectEnrollmentTargetResponse) updates) =>
      super.copyWith(
              (message) => updates(message as SelectEnrollmentTargetResponse))
          as SelectEnrollmentTargetResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static SelectEnrollmentTargetResponse create() =>
      SelectEnrollmentTargetResponse._();
  @$core.override
  SelectEnrollmentTargetResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static SelectEnrollmentTargetResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SelectEnrollmentTargetResponse>(create);
  static SelectEnrollmentTargetResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $5.EnrollmentAttempt get attempt => $_getN(0);
  @$pb.TagNumber(1)
  set attempt($5.EnrollmentAttempt value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasAttempt() => $_has(0);
  @$pb.TagNumber(1)
  void clearAttempt() => $_clearField(1);
  @$pb.TagNumber(1)
  $5.EnrollmentAttempt ensureAttempt() => $_ensure(0);
}

class CancelEnrollmentAttemptRequest extends $pb.GeneratedMessage {
  factory CancelEnrollmentAttemptRequest({
    $4.MutationContext? mutation,
    $4.ProfileRef? profile,
    $core.String? attemptId,
  }) {
    final result = create();
    if (mutation != null) result.mutation = mutation;
    if (profile != null) result.profile = profile;
    if (attemptId != null) result.attemptId = attemptId;
    return result;
  }

  CancelEnrollmentAttemptRequest._();

  factory CancelEnrollmentAttemptRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory CancelEnrollmentAttemptRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CancelEnrollmentAttemptRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.MutationContext>(1, _omitFieldNames ? '' : 'mutation',
        subBuilder: $4.MutationContext.create)
    ..aOM<$4.ProfileRef>(2, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aOS(3, _omitFieldNames ? '' : 'attemptId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelEnrollmentAttemptRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelEnrollmentAttemptRequest copyWith(
          void Function(CancelEnrollmentAttemptRequest) updates) =>
      super.copyWith(
              (message) => updates(message as CancelEnrollmentAttemptRequest))
          as CancelEnrollmentAttemptRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static CancelEnrollmentAttemptRequest create() =>
      CancelEnrollmentAttemptRequest._();
  @$core.override
  CancelEnrollmentAttemptRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static CancelEnrollmentAttemptRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CancelEnrollmentAttemptRequest>(create);
  static CancelEnrollmentAttemptRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.MutationContext get mutation => $_getN(0);
  @$pb.TagNumber(1)
  set mutation($4.MutationContext value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMutation() => $_has(0);
  @$pb.TagNumber(1)
  void clearMutation() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.MutationContext ensureMutation() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ProfileRef get profile => $_getN(1);
  @$pb.TagNumber(2)
  set profile($4.ProfileRef value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProfile() => $_has(1);
  @$pb.TagNumber(2)
  void clearProfile() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.ProfileRef ensureProfile() => $_ensure(1);

  @$pb.TagNumber(3)
  $core.String get attemptId => $_getSZ(2);
  @$pb.TagNumber(3)
  set attemptId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAttemptId() => $_has(2);
  @$pb.TagNumber(3)
  void clearAttemptId() => $_clearField(3);
}

class CancelEnrollmentAttemptResponse extends $pb.GeneratedMessage {
  factory CancelEnrollmentAttemptResponse({
    $5.EnrollmentAttempt? attempt,
  }) {
    final result = create();
    if (attempt != null) result.attempt = attempt;
    return result;
  }

  CancelEnrollmentAttemptResponse._();

  factory CancelEnrollmentAttemptResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory CancelEnrollmentAttemptResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CancelEnrollmentAttemptResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$5.EnrollmentAttempt>(1, _omitFieldNames ? '' : 'attempt',
        subBuilder: $5.EnrollmentAttempt.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelEnrollmentAttemptResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelEnrollmentAttemptResponse copyWith(
          void Function(CancelEnrollmentAttemptResponse) updates) =>
      super.copyWith(
              (message) => updates(message as CancelEnrollmentAttemptResponse))
          as CancelEnrollmentAttemptResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static CancelEnrollmentAttemptResponse create() =>
      CancelEnrollmentAttemptResponse._();
  @$core.override
  CancelEnrollmentAttemptResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static CancelEnrollmentAttemptResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CancelEnrollmentAttemptResponse>(
          create);
  static CancelEnrollmentAttemptResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $5.EnrollmentAttempt get attempt => $_getN(0);
  @$pb.TagNumber(1)
  set attempt($5.EnrollmentAttempt value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasAttempt() => $_has(0);
  @$pb.TagNumber(1)
  void clearAttempt() => $_clearField(1);
  @$pb.TagNumber(1)
  $5.EnrollmentAttempt ensureAttempt() => $_ensure(0);
}

class ConnectRequest extends $pb.GeneratedMessage {
  factory ConnectRequest({
    $4.MutationContext? mutation,
    $4.ProfileRef? profile,
    $core.bool? async,
  }) {
    final result = create();
    if (mutation != null) result.mutation = mutation;
    if (profile != null) result.profile = profile;
    if (async != null) result.async = async;
    return result;
  }

  ConnectRequest._();

  factory ConnectRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ConnectRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ConnectRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.MutationContext>(1, _omitFieldNames ? '' : 'mutation',
        subBuilder: $4.MutationContext.create)
    ..aOM<$4.ProfileRef>(2, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aOB(3, _omitFieldNames ? '' : 'async')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ConnectRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ConnectRequest copyWith(void Function(ConnectRequest) updates) =>
      super.copyWith((message) => updates(message as ConnectRequest))
          as ConnectRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ConnectRequest create() => ConnectRequest._();
  @$core.override
  ConnectRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ConnectRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ConnectRequest>(create);
  static ConnectRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.MutationContext get mutation => $_getN(0);
  @$pb.TagNumber(1)
  set mutation($4.MutationContext value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMutation() => $_has(0);
  @$pb.TagNumber(1)
  void clearMutation() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.MutationContext ensureMutation() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ProfileRef get profile => $_getN(1);
  @$pb.TagNumber(2)
  set profile($4.ProfileRef value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProfile() => $_has(1);
  @$pb.TagNumber(2)
  void clearProfile() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.ProfileRef ensureProfile() => $_ensure(1);

  /// False waits for a connected tunnel or failure; true returns after intent
  /// is accepted, with subsequent connection changes in GetStatus/WatchEvents.
  @$pb.TagNumber(3)
  $core.bool get async => $_getBF(2);
  @$pb.TagNumber(3)
  set async($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAsync() => $_has(2);
  @$pb.TagNumber(3)
  void clearAsync() => $_clearField(3);
}

class ConnectResponse extends $pb.GeneratedMessage {
  factory ConnectResponse() => create();

  ConnectResponse._();

  factory ConnectResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ConnectResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ConnectResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ConnectResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ConnectResponse copyWith(void Function(ConnectResponse) updates) =>
      super.copyWith((message) => updates(message as ConnectResponse))
          as ConnectResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ConnectResponse create() => ConnectResponse._();
  @$core.override
  ConnectResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ConnectResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ConnectResponse>(create);
  static ConnectResponse? _defaultInstance;
}

class DisconnectRequest extends $pb.GeneratedMessage {
  factory DisconnectRequest({
    $4.MutationContext? mutation,
    $4.ProfileRef? profile,
  }) {
    final result = create();
    if (mutation != null) result.mutation = mutation;
    if (profile != null) result.profile = profile;
    return result;
  }

  DisconnectRequest._();

  factory DisconnectRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory DisconnectRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DisconnectRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.MutationContext>(1, _omitFieldNames ? '' : 'mutation',
        subBuilder: $4.MutationContext.create)
    ..aOM<$4.ProfileRef>(2, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DisconnectRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DisconnectRequest copyWith(void Function(DisconnectRequest) updates) =>
      super.copyWith((message) => updates(message as DisconnectRequest))
          as DisconnectRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static DisconnectRequest create() => DisconnectRequest._();
  @$core.override
  DisconnectRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static DisconnectRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DisconnectRequest>(create);
  static DisconnectRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.MutationContext get mutation => $_getN(0);
  @$pb.TagNumber(1)
  set mutation($4.MutationContext value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMutation() => $_has(0);
  @$pb.TagNumber(1)
  void clearMutation() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.MutationContext ensureMutation() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ProfileRef get profile => $_getN(1);
  @$pb.TagNumber(2)
  set profile($4.ProfileRef value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProfile() => $_has(1);
  @$pb.TagNumber(2)
  void clearProfile() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.ProfileRef ensureProfile() => $_ensure(1);
}

class DisconnectResponse extends $pb.GeneratedMessage {
  factory DisconnectResponse({
    $4.ChangeResult? change,
  }) {
    final result = create();
    if (change != null) result.change = change;
    return result;
  }

  DisconnectResponse._();

  factory DisconnectResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory DisconnectResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DisconnectResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.ChangeResult>(1, _omitFieldNames ? '' : 'change',
        subBuilder: $4.ChangeResult.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DisconnectResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DisconnectResponse copyWith(void Function(DisconnectResponse) updates) =>
      super.copyWith((message) => updates(message as DisconnectResponse))
          as DisconnectResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static DisconnectResponse create() => DisconnectResponse._();
  @$core.override
  DisconnectResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static DisconnectResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DisconnectResponse>(create);
  static DisconnectResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $4.ChangeResult get change => $_getN(0);
  @$pb.TagNumber(1)
  set change($4.ChangeResult value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasChange() => $_has(0);
  @$pb.TagNumber(1)
  void clearChange() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ChangeResult ensureChange() => $_ensure(0);
}

class GetServerIdentityRequest extends $pb.GeneratedMessage {
  factory GetServerIdentityRequest({
    $4.ProfileRef? profile,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    return result;
  }

  GetServerIdentityRequest._();

  factory GetServerIdentityRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetServerIdentityRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetServerIdentityRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetServerIdentityRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetServerIdentityRequest copyWith(
          void Function(GetServerIdentityRequest) updates) =>
      super.copyWith((message) => updates(message as GetServerIdentityRequest))
          as GetServerIdentityRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetServerIdentityRequest create() => GetServerIdentityRequest._();
  @$core.override
  GetServerIdentityRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetServerIdentityRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetServerIdentityRequest>(create);
  static GetServerIdentityRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.ProfileRef get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile($4.ProfileRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ProfileRef ensureProfile() => $_ensure(0);
}

class GetServerIdentityResponse extends $pb.GeneratedMessage {
  factory GetServerIdentityResponse({
    $5.ServerIdentity? identity,
    $4.SnapshotMetadata? metadata,
  }) {
    final result = create();
    if (identity != null) result.identity = identity;
    if (metadata != null) result.metadata = metadata;
    return result;
  }

  GetServerIdentityResponse._();

  factory GetServerIdentityResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetServerIdentityResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetServerIdentityResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$5.ServerIdentity>(1, _omitFieldNames ? '' : 'identity',
        subBuilder: $5.ServerIdentity.create)
    ..aOM<$4.SnapshotMetadata>(2, _omitFieldNames ? '' : 'metadata',
        subBuilder: $4.SnapshotMetadata.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetServerIdentityResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetServerIdentityResponse copyWith(
          void Function(GetServerIdentityResponse) updates) =>
      super.copyWith((message) => updates(message as GetServerIdentityResponse))
          as GetServerIdentityResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetServerIdentityResponse create() => GetServerIdentityResponse._();
  @$core.override
  GetServerIdentityResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetServerIdentityResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetServerIdentityResponse>(create);
  static GetServerIdentityResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $5.ServerIdentity get identity => $_getN(0);
  @$pb.TagNumber(1)
  set identity($5.ServerIdentity value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasIdentity() => $_has(0);
  @$pb.TagNumber(1)
  void clearIdentity() => $_clearField(1);
  @$pb.TagNumber(1)
  $5.ServerIdentity ensureIdentity() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.SnapshotMetadata get metadata => $_getN(1);
  @$pb.TagNumber(2)
  set metadata($4.SnapshotMetadata value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasMetadata() => $_has(1);
  @$pb.TagNumber(2)
  void clearMetadata() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.SnapshotMetadata ensureMetadata() => $_ensure(1);
}

class TrustServerIdentityRequest extends $pb.GeneratedMessage {
  factory TrustServerIdentityRequest({
    $4.MutationContext? mutation,
    $4.ProfileRef? profile,
    $core.String? confirmedControlOrigin,
    $core.String? confirmedKeyId,
    $core.String? confirmedAnnouncementId,
  }) {
    final result = create();
    if (mutation != null) result.mutation = mutation;
    if (profile != null) result.profile = profile;
    if (confirmedControlOrigin != null)
      result.confirmedControlOrigin = confirmedControlOrigin;
    if (confirmedKeyId != null) result.confirmedKeyId = confirmedKeyId;
    if (confirmedAnnouncementId != null)
      result.confirmedAnnouncementId = confirmedAnnouncementId;
    return result;
  }

  TrustServerIdentityRequest._();

  factory TrustServerIdentityRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory TrustServerIdentityRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'TrustServerIdentityRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.MutationContext>(1, _omitFieldNames ? '' : 'mutation',
        subBuilder: $4.MutationContext.create)
    ..aOM<$4.ProfileRef>(2, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aOS(3, _omitFieldNames ? '' : 'confirmedControlOrigin')
    ..aOS(4, _omitFieldNames ? '' : 'confirmedKeyId')
    ..aOS(5, _omitFieldNames ? '' : 'confirmedAnnouncementId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TrustServerIdentityRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TrustServerIdentityRequest copyWith(
          void Function(TrustServerIdentityRequest) updates) =>
      super.copyWith(
              (message) => updates(message as TrustServerIdentityRequest))
          as TrustServerIdentityRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static TrustServerIdentityRequest create() => TrustServerIdentityRequest._();
  @$core.override
  TrustServerIdentityRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static TrustServerIdentityRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<TrustServerIdentityRequest>(create);
  static TrustServerIdentityRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.MutationContext get mutation => $_getN(0);
  @$pb.TagNumber(1)
  set mutation($4.MutationContext value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMutation() => $_has(0);
  @$pb.TagNumber(1)
  void clearMutation() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.MutationContext ensureMutation() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ProfileRef get profile => $_getN(1);
  @$pb.TagNumber(2)
  set profile($4.ProfileRef value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProfile() => $_has(1);
  @$pb.TagNumber(2)
  void clearProfile() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.ProfileRef ensureProfile() => $_ensure(1);

  @$pb.TagNumber(3)
  $core.String get confirmedControlOrigin => $_getSZ(2);
  @$pb.TagNumber(3)
  set confirmedControlOrigin($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasConfirmedControlOrigin() => $_has(2);
  @$pb.TagNumber(3)
  void clearConfirmedControlOrigin() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get confirmedKeyId => $_getSZ(3);
  @$pb.TagNumber(4)
  set confirmedKeyId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasConfirmedKeyId() => $_has(3);
  @$pb.TagNumber(4)
  void clearConfirmedKeyId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get confirmedAnnouncementId => $_getSZ(4);
  @$pb.TagNumber(5)
  set confirmedAnnouncementId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasConfirmedAnnouncementId() => $_has(4);
  @$pb.TagNumber(5)
  void clearConfirmedAnnouncementId() => $_clearField(5);
}

class TrustServerIdentityResponse extends $pb.GeneratedMessage {
  factory TrustServerIdentityResponse({
    $4.ChangeResult? change,
  }) {
    final result = create();
    if (change != null) result.change = change;
    return result;
  }

  TrustServerIdentityResponse._();

  factory TrustServerIdentityResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory TrustServerIdentityResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'TrustServerIdentityResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.ChangeResult>(1, _omitFieldNames ? '' : 'change',
        subBuilder: $4.ChangeResult.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TrustServerIdentityResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TrustServerIdentityResponse copyWith(
          void Function(TrustServerIdentityResponse) updates) =>
      super.copyWith(
              (message) => updates(message as TrustServerIdentityResponse))
          as TrustServerIdentityResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static TrustServerIdentityResponse create() =>
      TrustServerIdentityResponse._();
  @$core.override
  TrustServerIdentityResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static TrustServerIdentityResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<TrustServerIdentityResponse>(create);
  static TrustServerIdentityResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $4.ChangeResult get change => $_getN(0);
  @$pb.TagNumber(1)
  set change($4.ChangeResult value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasChange() => $_has(0);
  @$pb.TagNumber(1)
  void clearChange() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ChangeResult ensureChange() => $_ensure(0);
}

class LogoutRequest extends $pb.GeneratedMessage {
  factory LogoutRequest({
    $4.MutationContext? mutation,
    $4.ProfileRef? profile,
  }) {
    final result = create();
    if (mutation != null) result.mutation = mutation;
    if (profile != null) result.profile = profile;
    return result;
  }

  LogoutRequest._();

  factory LogoutRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory LogoutRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'LogoutRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.MutationContext>(1, _omitFieldNames ? '' : 'mutation',
        subBuilder: $4.MutationContext.create)
    ..aOM<$4.ProfileRef>(2, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  LogoutRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  LogoutRequest copyWith(void Function(LogoutRequest) updates) =>
      super.copyWith((message) => updates(message as LogoutRequest))
          as LogoutRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static LogoutRequest create() => LogoutRequest._();
  @$core.override
  LogoutRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static LogoutRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<LogoutRequest>(create);
  static LogoutRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.MutationContext get mutation => $_getN(0);
  @$pb.TagNumber(1)
  set mutation($4.MutationContext value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMutation() => $_has(0);
  @$pb.TagNumber(1)
  void clearMutation() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.MutationContext ensureMutation() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ProfileRef get profile => $_getN(1);
  @$pb.TagNumber(2)
  set profile($4.ProfileRef value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProfile() => $_has(1);
  @$pb.TagNumber(2)
  void clearProfile() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.ProfileRef ensureProfile() => $_ensure(1);
}

class LogoutResponse extends $pb.GeneratedMessage {
  factory LogoutResponse({
    $4.CleanupResult? cleanup,
  }) {
    final result = create();
    if (cleanup != null) result.cleanup = cleanup;
    return result;
  }

  LogoutResponse._();

  factory LogoutResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory LogoutResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'LogoutResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.CleanupResult>(1, _omitFieldNames ? '' : 'cleanup',
        subBuilder: $4.CleanupResult.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  LogoutResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  LogoutResponse copyWith(void Function(LogoutResponse) updates) =>
      super.copyWith((message) => updates(message as LogoutResponse))
          as LogoutResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static LogoutResponse create() => LogoutResponse._();
  @$core.override
  LogoutResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static LogoutResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<LogoutResponse>(create);
  static LogoutResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $4.CleanupResult get cleanup => $_getN(0);
  @$pb.TagNumber(1)
  set cleanup($4.CleanupResult value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasCleanup() => $_has(0);
  @$pb.TagNumber(1)
  void clearCleanup() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.CleanupResult ensureCleanup() => $_ensure(0);
}

class ForgetLocalEnrollmentRequest extends $pb.GeneratedMessage {
  factory ForgetLocalEnrollmentRequest({
    $4.MutationContext? mutation,
    $4.ProfileRef? profile,
    $core.bool? confirmed,
  }) {
    final result = create();
    if (mutation != null) result.mutation = mutation;
    if (profile != null) result.profile = profile;
    if (confirmed != null) result.confirmed = confirmed;
    return result;
  }

  ForgetLocalEnrollmentRequest._();

  factory ForgetLocalEnrollmentRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ForgetLocalEnrollmentRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ForgetLocalEnrollmentRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.MutationContext>(1, _omitFieldNames ? '' : 'mutation',
        subBuilder: $4.MutationContext.create)
    ..aOM<$4.ProfileRef>(2, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aOB(3, _omitFieldNames ? '' : 'confirmed')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ForgetLocalEnrollmentRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ForgetLocalEnrollmentRequest copyWith(
          void Function(ForgetLocalEnrollmentRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ForgetLocalEnrollmentRequest))
          as ForgetLocalEnrollmentRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ForgetLocalEnrollmentRequest create() =>
      ForgetLocalEnrollmentRequest._();
  @$core.override
  ForgetLocalEnrollmentRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ForgetLocalEnrollmentRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ForgetLocalEnrollmentRequest>(create);
  static ForgetLocalEnrollmentRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.MutationContext get mutation => $_getN(0);
  @$pb.TagNumber(1)
  set mutation($4.MutationContext value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMutation() => $_has(0);
  @$pb.TagNumber(1)
  void clearMutation() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.MutationContext ensureMutation() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ProfileRef get profile => $_getN(1);
  @$pb.TagNumber(2)
  set profile($4.ProfileRef value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProfile() => $_has(1);
  @$pb.TagNumber(2)
  void clearProfile() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.ProfileRef ensureProfile() => $_ensure(1);

  @$pb.TagNumber(3)
  $core.bool get confirmed => $_getBF(2);
  @$pb.TagNumber(3)
  set confirmed($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasConfirmed() => $_has(2);
  @$pb.TagNumber(3)
  void clearConfirmed() => $_clearField(3);
}

class ForgetLocalEnrollmentResponse extends $pb.GeneratedMessage {
  factory ForgetLocalEnrollmentResponse({
    $4.CleanupResult? cleanup,
  }) {
    final result = create();
    if (cleanup != null) result.cleanup = cleanup;
    return result;
  }

  ForgetLocalEnrollmentResponse._();

  factory ForgetLocalEnrollmentResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ForgetLocalEnrollmentResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ForgetLocalEnrollmentResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.CleanupResult>(1, _omitFieldNames ? '' : 'cleanup',
        subBuilder: $4.CleanupResult.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ForgetLocalEnrollmentResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ForgetLocalEnrollmentResponse copyWith(
          void Function(ForgetLocalEnrollmentResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ForgetLocalEnrollmentResponse))
          as ForgetLocalEnrollmentResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ForgetLocalEnrollmentResponse create() =>
      ForgetLocalEnrollmentResponse._();
  @$core.override
  ForgetLocalEnrollmentResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ForgetLocalEnrollmentResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ForgetLocalEnrollmentResponse>(create);
  static ForgetLocalEnrollmentResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $4.CleanupResult get cleanup => $_getN(0);
  @$pb.TagNumber(1)
  set cleanup($4.CleanupResult value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasCleanup() => $_has(0);
  @$pb.TagNumber(1)
  void clearCleanup() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.CleanupResult ensureCleanup() => $_ensure(0);
}

class ListNetworksRequest extends $pb.GeneratedMessage {
  factory ListNetworksRequest({
    $4.ProfileRef? profile,
    $4.PageRequest? page,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (page != null) result.page = page;
    return result;
  }

  ListNetworksRequest._();

  factory ListNetworksRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListNetworksRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListNetworksRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aOM<$4.PageRequest>(2, _omitFieldNames ? '' : 'page',
        subBuilder: $4.PageRequest.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListNetworksRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListNetworksRequest copyWith(void Function(ListNetworksRequest) updates) =>
      super.copyWith((message) => updates(message as ListNetworksRequest))
          as ListNetworksRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListNetworksRequest create() => ListNetworksRequest._();
  @$core.override
  ListNetworksRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListNetworksRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListNetworksRequest>(create);
  static ListNetworksRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.ProfileRef get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile($4.ProfileRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ProfileRef ensureProfile() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.PageRequest get page => $_getN(1);
  @$pb.TagNumber(2)
  set page($4.PageRequest value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasPage() => $_has(1);
  @$pb.TagNumber(2)
  void clearPage() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.PageRequest ensurePage() => $_ensure(1);
}

class ListNetworksResponse extends $pb.GeneratedMessage {
  factory ListNetworksResponse({
    $core.Iterable<$5.Network>? networks,
    $core.String? selectedNetworkId,
    $4.PageResponse? page,
  }) {
    final result = create();
    if (networks != null) result.networks.addAll(networks);
    if (selectedNetworkId != null) result.selectedNetworkId = selectedNetworkId;
    if (page != null) result.page = page;
    return result;
  }

  ListNetworksResponse._();

  factory ListNetworksResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListNetworksResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListNetworksResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..pPM<$5.Network>(1, _omitFieldNames ? '' : 'networks',
        subBuilder: $5.Network.create)
    ..aOS(2, _omitFieldNames ? '' : 'selectedNetworkId')
    ..aOM<$4.PageResponse>(3, _omitFieldNames ? '' : 'page',
        subBuilder: $4.PageResponse.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListNetworksResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListNetworksResponse copyWith(void Function(ListNetworksResponse) updates) =>
      super.copyWith((message) => updates(message as ListNetworksResponse))
          as ListNetworksResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListNetworksResponse create() => ListNetworksResponse._();
  @$core.override
  ListNetworksResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListNetworksResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListNetworksResponse>(create);
  static ListNetworksResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$5.Network> get networks => $_getList(0);

  @$pb.TagNumber(2)
  $core.String get selectedNetworkId => $_getSZ(1);
  @$pb.TagNumber(2)
  set selectedNetworkId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSelectedNetworkId() => $_has(1);
  @$pb.TagNumber(2)
  void clearSelectedNetworkId() => $_clearField(2);

  @$pb.TagNumber(3)
  $4.PageResponse get page => $_getN(2);
  @$pb.TagNumber(3)
  set page($4.PageResponse value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasPage() => $_has(2);
  @$pb.TagNumber(3)
  void clearPage() => $_clearField(3);
  @$pb.TagNumber(3)
  $4.PageResponse ensurePage() => $_ensure(2);
}

class SelectNetworkRequest extends $pb.GeneratedMessage {
  factory SelectNetworkRequest({
    $4.MutationContext? mutation,
    $4.ProfileRef? profile,
    $core.String? networkId,
  }) {
    final result = create();
    if (mutation != null) result.mutation = mutation;
    if (profile != null) result.profile = profile;
    if (networkId != null) result.networkId = networkId;
    return result;
  }

  SelectNetworkRequest._();

  factory SelectNetworkRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory SelectNetworkRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SelectNetworkRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.MutationContext>(1, _omitFieldNames ? '' : 'mutation',
        subBuilder: $4.MutationContext.create)
    ..aOM<$4.ProfileRef>(2, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aOS(3, _omitFieldNames ? '' : 'networkId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SelectNetworkRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SelectNetworkRequest copyWith(void Function(SelectNetworkRequest) updates) =>
      super.copyWith((message) => updates(message as SelectNetworkRequest))
          as SelectNetworkRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static SelectNetworkRequest create() => SelectNetworkRequest._();
  @$core.override
  SelectNetworkRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static SelectNetworkRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SelectNetworkRequest>(create);
  static SelectNetworkRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.MutationContext get mutation => $_getN(0);
  @$pb.TagNumber(1)
  set mutation($4.MutationContext value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMutation() => $_has(0);
  @$pb.TagNumber(1)
  void clearMutation() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.MutationContext ensureMutation() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ProfileRef get profile => $_getN(1);
  @$pb.TagNumber(2)
  set profile($4.ProfileRef value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProfile() => $_has(1);
  @$pb.TagNumber(2)
  void clearProfile() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.ProfileRef ensureProfile() => $_ensure(1);

  @$pb.TagNumber(3)
  $core.String get networkId => $_getSZ(2);
  @$pb.TagNumber(3)
  set networkId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasNetworkId() => $_has(2);
  @$pb.TagNumber(3)
  void clearNetworkId() => $_clearField(3);
}

class SelectNetworkResponse extends $pb.GeneratedMessage {
  factory SelectNetworkResponse({
    $4.SelectionResult? selection,
    $4.ConnectionContinuity? continuity,
  }) {
    final result = create();
    if (selection != null) result.selection = selection;
    if (continuity != null) result.continuity = continuity;
    return result;
  }

  SelectNetworkResponse._();

  factory SelectNetworkResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory SelectNetworkResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SelectNetworkResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.SelectionResult>(1, _omitFieldNames ? '' : 'selection',
        subBuilder: $4.SelectionResult.create)
    ..aE<$4.ConnectionContinuity>(2, _omitFieldNames ? '' : 'continuity',
        enumValues: $4.ConnectionContinuity.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SelectNetworkResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SelectNetworkResponse copyWith(
          void Function(SelectNetworkResponse) updates) =>
      super.copyWith((message) => updates(message as SelectNetworkResponse))
          as SelectNetworkResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static SelectNetworkResponse create() => SelectNetworkResponse._();
  @$core.override
  SelectNetworkResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static SelectNetworkResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SelectNetworkResponse>(create);
  static SelectNetworkResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $4.SelectionResult get selection => $_getN(0);
  @$pb.TagNumber(1)
  set selection($4.SelectionResult value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSelection() => $_has(0);
  @$pb.TagNumber(1)
  void clearSelection() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.SelectionResult ensureSelection() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ConnectionContinuity get continuity => $_getN(1);
  @$pb.TagNumber(2)
  set continuity($4.ConnectionContinuity value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasContinuity() => $_has(1);
  @$pb.TagNumber(2)
  void clearContinuity() => $_clearField(2);
}

class ListPeersRequest extends $pb.GeneratedMessage {
  factory ListPeersRequest({
    $4.ProfileRef? profile,
    $4.PageRequest? page,
    $core.String? search,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (page != null) result.page = page;
    if (search != null) result.search = search;
    return result;
  }

  ListPeersRequest._();

  factory ListPeersRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListPeersRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListPeersRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aOM<$4.PageRequest>(2, _omitFieldNames ? '' : 'page',
        subBuilder: $4.PageRequest.create)
    ..aOS(3, _omitFieldNames ? '' : 'search')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListPeersRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListPeersRequest copyWith(void Function(ListPeersRequest) updates) =>
      super.copyWith((message) => updates(message as ListPeersRequest))
          as ListPeersRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListPeersRequest create() => ListPeersRequest._();
  @$core.override
  ListPeersRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListPeersRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListPeersRequest>(create);
  static ListPeersRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.ProfileRef get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile($4.ProfileRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ProfileRef ensureProfile() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.PageRequest get page => $_getN(1);
  @$pb.TagNumber(2)
  set page($4.PageRequest value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasPage() => $_has(1);
  @$pb.TagNumber(2)
  void clearPage() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.PageRequest ensurePage() => $_ensure(1);

  @$pb.TagNumber(3)
  $core.String get search => $_getSZ(2);
  @$pb.TagNumber(3)
  set search($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSearch() => $_has(2);
  @$pb.TagNumber(3)
  void clearSearch() => $_clearField(3);
}

class ListPeersResponse extends $pb.GeneratedMessage {
  factory ListPeersResponse({
    $core.Iterable<$5.Peer>? peers,
    $4.PageResponse? page,
    $5.AgentSnapshotState? snapshotState,
    $fixnum.Int64? mapRevision,
    $fixnum.Int64? targetMapRevision,
  }) {
    final result = create();
    if (peers != null) result.peers.addAll(peers);
    if (page != null) result.page = page;
    if (snapshotState != null) result.snapshotState = snapshotState;
    if (mapRevision != null) result.mapRevision = mapRevision;
    if (targetMapRevision != null) result.targetMapRevision = targetMapRevision;
    return result;
  }

  ListPeersResponse._();

  factory ListPeersResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListPeersResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListPeersResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..pPM<$5.Peer>(1, _omitFieldNames ? '' : 'peers',
        subBuilder: $5.Peer.create)
    ..aOM<$4.PageResponse>(2, _omitFieldNames ? '' : 'page',
        subBuilder: $4.PageResponse.create)
    ..aE<$5.AgentSnapshotState>(3, _omitFieldNames ? '' : 'snapshotState',
        enumValues: $5.AgentSnapshotState.values)
    ..a<$fixnum.Int64>(
        4, _omitFieldNames ? '' : 'mapRevision', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..a<$fixnum.Int64>(
        5, _omitFieldNames ? '' : 'targetMapRevision', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListPeersResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListPeersResponse copyWith(void Function(ListPeersResponse) updates) =>
      super.copyWith((message) => updates(message as ListPeersResponse))
          as ListPeersResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListPeersResponse create() => ListPeersResponse._();
  @$core.override
  ListPeersResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListPeersResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListPeersResponse>(create);
  static ListPeersResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$5.Peer> get peers => $_getList(0);

  @$pb.TagNumber(2)
  $4.PageResponse get page => $_getN(1);
  @$pb.TagNumber(2)
  set page($4.PageResponse value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasPage() => $_has(1);
  @$pb.TagNumber(2)
  void clearPage() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.PageResponse ensurePage() => $_ensure(1);

  @$pb.TagNumber(3)
  $5.AgentSnapshotState get snapshotState => $_getN(2);
  @$pb.TagNumber(3)
  set snapshotState($5.AgentSnapshotState value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasSnapshotState() => $_has(2);
  @$pb.TagNumber(3)
  void clearSnapshotState() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get mapRevision => $_getI64(3);
  @$pb.TagNumber(4)
  set mapRevision($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasMapRevision() => $_has(3);
  @$pb.TagNumber(4)
  void clearMapRevision() => $_clearField(4);

  @$pb.TagNumber(5)
  $fixnum.Int64 get targetMapRevision => $_getI64(4);
  @$pb.TagNumber(5)
  set targetMapRevision($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasTargetMapRevision() => $_has(4);
  @$pb.TagNumber(5)
  void clearTargetMapRevision() => $_clearField(5);
}

class GetDiagnosticsRequest extends $pb.GeneratedMessage {
  factory GetDiagnosticsRequest({
    $4.ProfileRef? profile,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    return result;
  }

  GetDiagnosticsRequest._();

  factory GetDiagnosticsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetDiagnosticsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetDiagnosticsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetDiagnosticsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetDiagnosticsRequest copyWith(
          void Function(GetDiagnosticsRequest) updates) =>
      super.copyWith((message) => updates(message as GetDiagnosticsRequest))
          as GetDiagnosticsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetDiagnosticsRequest create() => GetDiagnosticsRequest._();
  @$core.override
  GetDiagnosticsRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetDiagnosticsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetDiagnosticsRequest>(create);
  static GetDiagnosticsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.ProfileRef get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile($4.ProfileRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ProfileRef ensureProfile() => $_ensure(0);
}

class GetDiagnosticsResponse extends $pb.GeneratedMessage {
  factory GetDiagnosticsResponse({
    $5.Diagnostics? diagnostics,
  }) {
    final result = create();
    if (diagnostics != null) result.diagnostics = diagnostics;
    return result;
  }

  GetDiagnosticsResponse._();

  factory GetDiagnosticsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetDiagnosticsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetDiagnosticsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$5.Diagnostics>(1, _omitFieldNames ? '' : 'diagnostics',
        subBuilder: $5.Diagnostics.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetDiagnosticsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetDiagnosticsResponse copyWith(
          void Function(GetDiagnosticsResponse) updates) =>
      super.copyWith((message) => updates(message as GetDiagnosticsResponse))
          as GetDiagnosticsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetDiagnosticsResponse create() => GetDiagnosticsResponse._();
  @$core.override
  GetDiagnosticsResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetDiagnosticsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetDiagnosticsResponse>(create);
  static GetDiagnosticsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $5.Diagnostics get diagnostics => $_getN(0);
  @$pb.TagNumber(1)
  set diagnostics($5.Diagnostics value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDiagnostics() => $_has(0);
  @$pb.TagNumber(1)
  void clearDiagnostics() => $_clearField(1);
  @$pb.TagNumber(1)
  $5.Diagnostics ensureDiagnostics() => $_ensure(0);
}

class CreateDiagnosticsBundleRequest extends $pb.GeneratedMessage {
  factory CreateDiagnosticsBundleRequest({
    $4.MutationContext? mutation,
    $4.ProfileRef? profile,
  }) {
    final result = create();
    if (mutation != null) result.mutation = mutation;
    if (profile != null) result.profile = profile;
    return result;
  }

  CreateDiagnosticsBundleRequest._();

  factory CreateDiagnosticsBundleRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory CreateDiagnosticsBundleRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CreateDiagnosticsBundleRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.MutationContext>(1, _omitFieldNames ? '' : 'mutation',
        subBuilder: $4.MutationContext.create)
    ..aOM<$4.ProfileRef>(2, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateDiagnosticsBundleRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateDiagnosticsBundleRequest copyWith(
          void Function(CreateDiagnosticsBundleRequest) updates) =>
      super.copyWith(
              (message) => updates(message as CreateDiagnosticsBundleRequest))
          as CreateDiagnosticsBundleRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static CreateDiagnosticsBundleRequest create() =>
      CreateDiagnosticsBundleRequest._();
  @$core.override
  CreateDiagnosticsBundleRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static CreateDiagnosticsBundleRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CreateDiagnosticsBundleRequest>(create);
  static CreateDiagnosticsBundleRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.MutationContext get mutation => $_getN(0);
  @$pb.TagNumber(1)
  set mutation($4.MutationContext value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMutation() => $_has(0);
  @$pb.TagNumber(1)
  void clearMutation() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.MutationContext ensureMutation() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ProfileRef get profile => $_getN(1);
  @$pb.TagNumber(2)
  set profile($4.ProfileRef value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProfile() => $_has(1);
  @$pb.TagNumber(2)
  void clearProfile() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.ProfileRef ensureProfile() => $_ensure(1);
}

class CreateDiagnosticsBundleResponse extends $pb.GeneratedMessage {
  factory CreateDiagnosticsBundleResponse({
    $4.BundleResult? bundle,
  }) {
    final result = create();
    if (bundle != null) result.bundle = bundle;
    return result;
  }

  CreateDiagnosticsBundleResponse._();

  factory CreateDiagnosticsBundleResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory CreateDiagnosticsBundleResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CreateDiagnosticsBundleResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.BundleResult>(1, _omitFieldNames ? '' : 'bundle',
        subBuilder: $4.BundleResult.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateDiagnosticsBundleResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateDiagnosticsBundleResponse copyWith(
          void Function(CreateDiagnosticsBundleResponse) updates) =>
      super.copyWith(
              (message) => updates(message as CreateDiagnosticsBundleResponse))
          as CreateDiagnosticsBundleResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static CreateDiagnosticsBundleResponse create() =>
      CreateDiagnosticsBundleResponse._();
  @$core.override
  CreateDiagnosticsBundleResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static CreateDiagnosticsBundleResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CreateDiagnosticsBundleResponse>(
          create);
  static CreateDiagnosticsBundleResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $4.BundleResult get bundle => $_getN(0);
  @$pb.TagNumber(1)
  set bundle($4.BundleResult value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasBundle() => $_has(0);
  @$pb.TagNumber(1)
  void clearBundle() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.BundleResult ensureBundle() => $_ensure(0);
}

class ReadDiagnosticsBundleRequest extends $pb.GeneratedMessage {
  factory ReadDiagnosticsBundleRequest({
    $core.String? bundleId,
    $fixnum.Int64? offset,
    $core.int? maxBytes,
  }) {
    final result = create();
    if (bundleId != null) result.bundleId = bundleId;
    if (offset != null) result.offset = offset;
    if (maxBytes != null) result.maxBytes = maxBytes;
    return result;
  }

  ReadDiagnosticsBundleRequest._();

  factory ReadDiagnosticsBundleRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ReadDiagnosticsBundleRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ReadDiagnosticsBundleRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'bundleId')
    ..a<$fixnum.Int64>(2, _omitFieldNames ? '' : 'offset', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aI(3, _omitFieldNames ? '' : 'maxBytes', fieldType: $pb.PbFieldType.OU3)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReadDiagnosticsBundleRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReadDiagnosticsBundleRequest copyWith(
          void Function(ReadDiagnosticsBundleRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ReadDiagnosticsBundleRequest))
          as ReadDiagnosticsBundleRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ReadDiagnosticsBundleRequest create() =>
      ReadDiagnosticsBundleRequest._();
  @$core.override
  ReadDiagnosticsBundleRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ReadDiagnosticsBundleRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ReadDiagnosticsBundleRequest>(create);
  static ReadDiagnosticsBundleRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get bundleId => $_getSZ(0);
  @$pb.TagNumber(1)
  set bundleId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasBundleId() => $_has(0);
  @$pb.TagNumber(1)
  void clearBundleId() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get offset => $_getI64(1);
  @$pb.TagNumber(2)
  set offset($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasOffset() => $_has(1);
  @$pb.TagNumber(2)
  void clearOffset() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get maxBytes => $_getIZ(2);
  @$pb.TagNumber(3)
  set maxBytes($core.int value) => $_setUnsignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasMaxBytes() => $_has(2);
  @$pb.TagNumber(3)
  void clearMaxBytes() => $_clearField(3);
}

class ReadDiagnosticsBundleResponse extends $pb.GeneratedMessage {
  factory ReadDiagnosticsBundleResponse({
    $core.List<$core.int>? data,
    $fixnum.Int64? nextOffset,
    $core.bool? eof,
  }) {
    final result = create();
    if (data != null) result.data = data;
    if (nextOffset != null) result.nextOffset = nextOffset;
    if (eof != null) result.eof = eof;
    return result;
  }

  ReadDiagnosticsBundleResponse._();

  factory ReadDiagnosticsBundleResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ReadDiagnosticsBundleResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ReadDiagnosticsBundleResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..a<$core.List<$core.int>>(
        1, _omitFieldNames ? '' : 'data', $pb.PbFieldType.OY)
    ..a<$fixnum.Int64>(
        2, _omitFieldNames ? '' : 'nextOffset', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOB(3, _omitFieldNames ? '' : 'eof')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReadDiagnosticsBundleResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReadDiagnosticsBundleResponse copyWith(
          void Function(ReadDiagnosticsBundleResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ReadDiagnosticsBundleResponse))
          as ReadDiagnosticsBundleResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ReadDiagnosticsBundleResponse create() =>
      ReadDiagnosticsBundleResponse._();
  @$core.override
  ReadDiagnosticsBundleResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ReadDiagnosticsBundleResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ReadDiagnosticsBundleResponse>(create);
  static ReadDiagnosticsBundleResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.List<$core.int> get data => $_getN(0);
  @$pb.TagNumber(1)
  set data($core.List<$core.int> value) => $_setBytes(0, value);
  @$pb.TagNumber(1)
  $core.bool hasData() => $_has(0);
  @$pb.TagNumber(1)
  void clearData() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get nextOffset => $_getI64(1);
  @$pb.TagNumber(2)
  set nextOffset($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasNextOffset() => $_has(1);
  @$pb.TagNumber(2)
  void clearNextOffset() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get eof => $_getBF(2);
  @$pb.TagNumber(3)
  set eof($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasEof() => $_has(2);
  @$pb.TagNumber(3)
  void clearEof() => $_clearField(3);
}

class ListRecentLogsRequest extends $pb.GeneratedMessage {
  factory ListRecentLogsRequest({
    $4.ProfileRef? profile,
    $4.PageRequest? page,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (page != null) result.page = page;
    return result;
  }

  ListRecentLogsRequest._();

  factory ListRecentLogsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListRecentLogsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListRecentLogsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aOM<$4.PageRequest>(2, _omitFieldNames ? '' : 'page',
        subBuilder: $4.PageRequest.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListRecentLogsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListRecentLogsRequest copyWith(
          void Function(ListRecentLogsRequest) updates) =>
      super.copyWith((message) => updates(message as ListRecentLogsRequest))
          as ListRecentLogsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListRecentLogsRequest create() => ListRecentLogsRequest._();
  @$core.override
  ListRecentLogsRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListRecentLogsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListRecentLogsRequest>(create);
  static ListRecentLogsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.ProfileRef get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile($4.ProfileRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ProfileRef ensureProfile() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.PageRequest get page => $_getN(1);
  @$pb.TagNumber(2)
  set page($4.PageRequest value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasPage() => $_has(1);
  @$pb.TagNumber(2)
  void clearPage() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.PageRequest ensurePage() => $_ensure(1);
}

class ListRecentLogsResponse extends $pb.GeneratedMessage {
  factory ListRecentLogsResponse({
    $core.Iterable<$5.LogEntry>? logs,
    $4.PageResponse? page,
  }) {
    final result = create();
    if (logs != null) result.logs.addAll(logs);
    if (page != null) result.page = page;
    return result;
  }

  ListRecentLogsResponse._();

  factory ListRecentLogsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListRecentLogsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListRecentLogsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..pPM<$5.LogEntry>(1, _omitFieldNames ? '' : 'logs',
        subBuilder: $5.LogEntry.create)
    ..aOM<$4.PageResponse>(2, _omitFieldNames ? '' : 'page',
        subBuilder: $4.PageResponse.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListRecentLogsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListRecentLogsResponse copyWith(
          void Function(ListRecentLogsResponse) updates) =>
      super.copyWith((message) => updates(message as ListRecentLogsResponse))
          as ListRecentLogsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListRecentLogsResponse create() => ListRecentLogsResponse._();
  @$core.override
  ListRecentLogsResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListRecentLogsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListRecentLogsResponse>(create);
  static ListRecentLogsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$5.LogEntry> get logs => $_getList(0);

  @$pb.TagNumber(2)
  $4.PageResponse get page => $_getN(1);
  @$pb.TagNumber(2)
  set page($4.PageResponse value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasPage() => $_has(1);
  @$pb.TagNumber(2)
  void clearPage() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.PageResponse ensurePage() => $_ensure(1);
}

class ListProfilesRequest extends $pb.GeneratedMessage {
  factory ListProfilesRequest({
    $4.PageRequest? page,
  }) {
    final result = create();
    if (page != null) result.page = page;
    return result;
  }

  ListProfilesRequest._();

  factory ListProfilesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListProfilesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListProfilesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.PageRequest>(1, _omitFieldNames ? '' : 'page',
        subBuilder: $4.PageRequest.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListProfilesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListProfilesRequest copyWith(void Function(ListProfilesRequest) updates) =>
      super.copyWith((message) => updates(message as ListProfilesRequest))
          as ListProfilesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListProfilesRequest create() => ListProfilesRequest._();
  @$core.override
  ListProfilesRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListProfilesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListProfilesRequest>(create);
  static ListProfilesRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.PageRequest get page => $_getN(0);
  @$pb.TagNumber(1)
  set page($4.PageRequest value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasPage() => $_has(0);
  @$pb.TagNumber(1)
  void clearPage() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.PageRequest ensurePage() => $_ensure(0);
}

class ListProfilesResponse extends $pb.GeneratedMessage {
  factory ListProfilesResponse({
    $core.Iterable<$5.Profile>? profiles,
    $core.String? activeProfileId,
    $4.PageResponse? page,
  }) {
    final result = create();
    if (profiles != null) result.profiles.addAll(profiles);
    if (activeProfileId != null) result.activeProfileId = activeProfileId;
    if (page != null) result.page = page;
    return result;
  }

  ListProfilesResponse._();

  factory ListProfilesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListProfilesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListProfilesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..pPM<$5.Profile>(1, _omitFieldNames ? '' : 'profiles',
        subBuilder: $5.Profile.create)
    ..aOS(2, _omitFieldNames ? '' : 'activeProfileId')
    ..aOM<$4.PageResponse>(3, _omitFieldNames ? '' : 'page',
        subBuilder: $4.PageResponse.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListProfilesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListProfilesResponse copyWith(void Function(ListProfilesResponse) updates) =>
      super.copyWith((message) => updates(message as ListProfilesResponse))
          as ListProfilesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListProfilesResponse create() => ListProfilesResponse._();
  @$core.override
  ListProfilesResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListProfilesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListProfilesResponse>(create);
  static ListProfilesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$5.Profile> get profiles => $_getList(0);

  @$pb.TagNumber(2)
  $core.String get activeProfileId => $_getSZ(1);
  @$pb.TagNumber(2)
  set activeProfileId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasActiveProfileId() => $_has(1);
  @$pb.TagNumber(2)
  void clearActiveProfileId() => $_clearField(2);

  @$pb.TagNumber(3)
  $4.PageResponse get page => $_getN(2);
  @$pb.TagNumber(3)
  set page($4.PageResponse value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasPage() => $_has(2);
  @$pb.TagNumber(3)
  void clearPage() => $_clearField(3);
  @$pb.TagNumber(3)
  $4.PageResponse ensurePage() => $_ensure(2);
}

class CreateProfileRequest extends $pb.GeneratedMessage {
  factory CreateProfileRequest({
    $4.MutationContext? mutation,
    $core.String? displayName,
    $core.String? controlOrigin,
  }) {
    final result = create();
    if (mutation != null) result.mutation = mutation;
    if (displayName != null) result.displayName = displayName;
    if (controlOrigin != null) result.controlOrigin = controlOrigin;
    return result;
  }

  CreateProfileRequest._();

  factory CreateProfileRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory CreateProfileRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CreateProfileRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.MutationContext>(1, _omitFieldNames ? '' : 'mutation',
        subBuilder: $4.MutationContext.create)
    ..aOS(2, _omitFieldNames ? '' : 'displayName')
    ..aOS(3, _omitFieldNames ? '' : 'controlOrigin')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateProfileRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateProfileRequest copyWith(void Function(CreateProfileRequest) updates) =>
      super.copyWith((message) => updates(message as CreateProfileRequest))
          as CreateProfileRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static CreateProfileRequest create() => CreateProfileRequest._();
  @$core.override
  CreateProfileRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static CreateProfileRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CreateProfileRequest>(create);
  static CreateProfileRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.MutationContext get mutation => $_getN(0);
  @$pb.TagNumber(1)
  set mutation($4.MutationContext value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMutation() => $_has(0);
  @$pb.TagNumber(1)
  void clearMutation() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.MutationContext ensureMutation() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.String get displayName => $_getSZ(1);
  @$pb.TagNumber(2)
  set displayName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDisplayName() => $_has(1);
  @$pb.TagNumber(2)
  void clearDisplayName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get controlOrigin => $_getSZ(2);
  @$pb.TagNumber(3)
  set controlOrigin($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasControlOrigin() => $_has(2);
  @$pb.TagNumber(3)
  void clearControlOrigin() => $_clearField(3);
}

class CreateProfileResponse extends $pb.GeneratedMessage {
  factory CreateProfileResponse({
    $4.ProfileResult? profile,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    return result;
  }

  CreateProfileResponse._();

  factory CreateProfileResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory CreateProfileResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CreateProfileResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.ProfileResult>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileResult.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateProfileResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateProfileResponse copyWith(
          void Function(CreateProfileResponse) updates) =>
      super.copyWith((message) => updates(message as CreateProfileResponse))
          as CreateProfileResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static CreateProfileResponse create() => CreateProfileResponse._();
  @$core.override
  CreateProfileResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static CreateProfileResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CreateProfileResponse>(create);
  static CreateProfileResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $4.ProfileResult get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile($4.ProfileResult value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ProfileResult ensureProfile() => $_ensure(0);
}

class SelectProfileRequest extends $pb.GeneratedMessage {
  factory SelectProfileRequest({
    $4.MutationContext? mutation,
    $4.ProfileRef? profile,
  }) {
    final result = create();
    if (mutation != null) result.mutation = mutation;
    if (profile != null) result.profile = profile;
    return result;
  }

  SelectProfileRequest._();

  factory SelectProfileRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory SelectProfileRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SelectProfileRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.MutationContext>(1, _omitFieldNames ? '' : 'mutation',
        subBuilder: $4.MutationContext.create)
    ..aOM<$4.ProfileRef>(2, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SelectProfileRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SelectProfileRequest copyWith(void Function(SelectProfileRequest) updates) =>
      super.copyWith((message) => updates(message as SelectProfileRequest))
          as SelectProfileRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static SelectProfileRequest create() => SelectProfileRequest._();
  @$core.override
  SelectProfileRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static SelectProfileRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SelectProfileRequest>(create);
  static SelectProfileRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.MutationContext get mutation => $_getN(0);
  @$pb.TagNumber(1)
  set mutation($4.MutationContext value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMutation() => $_has(0);
  @$pb.TagNumber(1)
  void clearMutation() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.MutationContext ensureMutation() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ProfileRef get profile => $_getN(1);
  @$pb.TagNumber(2)
  set profile($4.ProfileRef value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProfile() => $_has(1);
  @$pb.TagNumber(2)
  void clearProfile() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.ProfileRef ensureProfile() => $_ensure(1);
}

class SelectProfileResponse extends $pb.GeneratedMessage {
  factory SelectProfileResponse({
    $4.SelectionResult? selection,
    $4.ConnectionContinuity? continuity,
  }) {
    final result = create();
    if (selection != null) result.selection = selection;
    if (continuity != null) result.continuity = continuity;
    return result;
  }

  SelectProfileResponse._();

  factory SelectProfileResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory SelectProfileResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SelectProfileResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.SelectionResult>(1, _omitFieldNames ? '' : 'selection',
        subBuilder: $4.SelectionResult.create)
    ..aE<$4.ConnectionContinuity>(2, _omitFieldNames ? '' : 'continuity',
        enumValues: $4.ConnectionContinuity.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SelectProfileResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SelectProfileResponse copyWith(
          void Function(SelectProfileResponse) updates) =>
      super.copyWith((message) => updates(message as SelectProfileResponse))
          as SelectProfileResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static SelectProfileResponse create() => SelectProfileResponse._();
  @$core.override
  SelectProfileResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static SelectProfileResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SelectProfileResponse>(create);
  static SelectProfileResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $4.SelectionResult get selection => $_getN(0);
  @$pb.TagNumber(1)
  set selection($4.SelectionResult value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSelection() => $_has(0);
  @$pb.TagNumber(1)
  void clearSelection() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.SelectionResult ensureSelection() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ConnectionContinuity get continuity => $_getN(1);
  @$pb.TagNumber(2)
  set continuity($4.ConnectionContinuity value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasContinuity() => $_has(1);
  @$pb.TagNumber(2)
  void clearContinuity() => $_clearField(2);
}

class RenameProfileRequest extends $pb.GeneratedMessage {
  factory RenameProfileRequest({
    $4.MutationContext? mutation,
    $4.ProfileRef? profile,
    $core.String? displayName,
  }) {
    final result = create();
    if (mutation != null) result.mutation = mutation;
    if (profile != null) result.profile = profile;
    if (displayName != null) result.displayName = displayName;
    return result;
  }

  RenameProfileRequest._();

  factory RenameProfileRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory RenameProfileRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RenameProfileRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.MutationContext>(1, _omitFieldNames ? '' : 'mutation',
        subBuilder: $4.MutationContext.create)
    ..aOM<$4.ProfileRef>(2, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aOS(3, _omitFieldNames ? '' : 'displayName')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RenameProfileRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RenameProfileRequest copyWith(void Function(RenameProfileRequest) updates) =>
      super.copyWith((message) => updates(message as RenameProfileRequest))
          as RenameProfileRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static RenameProfileRequest create() => RenameProfileRequest._();
  @$core.override
  RenameProfileRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static RenameProfileRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RenameProfileRequest>(create);
  static RenameProfileRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.MutationContext get mutation => $_getN(0);
  @$pb.TagNumber(1)
  set mutation($4.MutationContext value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMutation() => $_has(0);
  @$pb.TagNumber(1)
  void clearMutation() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.MutationContext ensureMutation() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ProfileRef get profile => $_getN(1);
  @$pb.TagNumber(2)
  set profile($4.ProfileRef value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProfile() => $_has(1);
  @$pb.TagNumber(2)
  void clearProfile() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.ProfileRef ensureProfile() => $_ensure(1);

  @$pb.TagNumber(3)
  $core.String get displayName => $_getSZ(2);
  @$pb.TagNumber(3)
  set displayName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDisplayName() => $_has(2);
  @$pb.TagNumber(3)
  void clearDisplayName() => $_clearField(3);
}

class RenameProfileResponse extends $pb.GeneratedMessage {
  factory RenameProfileResponse({
    $4.ChangeResult? change,
  }) {
    final result = create();
    if (change != null) result.change = change;
    return result;
  }

  RenameProfileResponse._();

  factory RenameProfileResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory RenameProfileResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RenameProfileResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.ChangeResult>(1, _omitFieldNames ? '' : 'change',
        subBuilder: $4.ChangeResult.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RenameProfileResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RenameProfileResponse copyWith(
          void Function(RenameProfileResponse) updates) =>
      super.copyWith((message) => updates(message as RenameProfileResponse))
          as RenameProfileResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static RenameProfileResponse create() => RenameProfileResponse._();
  @$core.override
  RenameProfileResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static RenameProfileResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RenameProfileResponse>(create);
  static RenameProfileResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $4.ChangeResult get change => $_getN(0);
  @$pb.TagNumber(1)
  set change($4.ChangeResult value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasChange() => $_has(0);
  @$pb.TagNumber(1)
  void clearChange() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ChangeResult ensureChange() => $_ensure(0);
}

class RemoveProfileRequest extends $pb.GeneratedMessage {
  factory RemoveProfileRequest({
    $4.MutationContext? mutation,
    $4.ProfileRef? profile,
  }) {
    final result = create();
    if (mutation != null) result.mutation = mutation;
    if (profile != null) result.profile = profile;
    return result;
  }

  RemoveProfileRequest._();

  factory RemoveProfileRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory RemoveProfileRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RemoveProfileRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.MutationContext>(1, _omitFieldNames ? '' : 'mutation',
        subBuilder: $4.MutationContext.create)
    ..aOM<$4.ProfileRef>(2, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoveProfileRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoveProfileRequest copyWith(void Function(RemoveProfileRequest) updates) =>
      super.copyWith((message) => updates(message as RemoveProfileRequest))
          as RemoveProfileRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static RemoveProfileRequest create() => RemoveProfileRequest._();
  @$core.override
  RemoveProfileRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static RemoveProfileRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RemoveProfileRequest>(create);
  static RemoveProfileRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.MutationContext get mutation => $_getN(0);
  @$pb.TagNumber(1)
  set mutation($4.MutationContext value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMutation() => $_has(0);
  @$pb.TagNumber(1)
  void clearMutation() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.MutationContext ensureMutation() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ProfileRef get profile => $_getN(1);
  @$pb.TagNumber(2)
  set profile($4.ProfileRef value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProfile() => $_has(1);
  @$pb.TagNumber(2)
  void clearProfile() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.ProfileRef ensureProfile() => $_ensure(1);
}

class RemoveProfileResponse extends $pb.GeneratedMessage {
  factory RemoveProfileResponse({
    $4.ChangeResult? change,
  }) {
    final result = create();
    if (change != null) result.change = change;
    return result;
  }

  RemoveProfileResponse._();

  factory RemoveProfileResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory RemoveProfileResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RemoveProfileResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.ChangeResult>(1, _omitFieldNames ? '' : 'change',
        subBuilder: $4.ChangeResult.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoveProfileResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoveProfileResponse copyWith(
          void Function(RemoveProfileResponse) updates) =>
      super.copyWith((message) => updates(message as RemoveProfileResponse))
          as RemoveProfileResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static RemoveProfileResponse create() => RemoveProfileResponse._();
  @$core.override
  RemoveProfileResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static RemoveProfileResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RemoveProfileResponse>(create);
  static RemoveProfileResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $4.ChangeResult get change => $_getN(0);
  @$pb.TagNumber(1)
  set change($4.ChangeResult value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasChange() => $_has(0);
  @$pb.TagNumber(1)
  void clearChange() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ChangeResult ensureChange() => $_ensure(0);
}

class GetSessionRequest extends $pb.GeneratedMessage {
  factory GetSessionRequest({
    $4.ProfileRef? profile,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    return result;
  }

  GetSessionRequest._();

  factory GetSessionRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetSessionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetSessionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSessionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSessionRequest copyWith(void Function(GetSessionRequest) updates) =>
      super.copyWith((message) => updates(message as GetSessionRequest))
          as GetSessionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetSessionRequest create() => GetSessionRequest._();
  @$core.override
  GetSessionRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetSessionRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetSessionRequest>(create);
  static GetSessionRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.ProfileRef get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile($4.ProfileRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ProfileRef ensureProfile() => $_ensure(0);
}

class GetSessionResponse extends $pb.GeneratedMessage {
  factory GetSessionResponse({
    $5.Session? session,
    $4.SnapshotMetadata? metadata,
    $5.SessionLoginAttempt? loginAttempt,
  }) {
    final result = create();
    if (session != null) result.session = session;
    if (metadata != null) result.metadata = metadata;
    if (loginAttempt != null) result.loginAttempt = loginAttempt;
    return result;
  }

  GetSessionResponse._();

  factory GetSessionResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetSessionResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetSessionResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$5.Session>(1, _omitFieldNames ? '' : 'session',
        subBuilder: $5.Session.create)
    ..aOM<$4.SnapshotMetadata>(2, _omitFieldNames ? '' : 'metadata',
        subBuilder: $4.SnapshotMetadata.create)
    ..aOM<$5.SessionLoginAttempt>(3, _omitFieldNames ? '' : 'loginAttempt',
        subBuilder: $5.SessionLoginAttempt.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSessionResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSessionResponse copyWith(void Function(GetSessionResponse) updates) =>
      super.copyWith((message) => updates(message as GetSessionResponse))
          as GetSessionResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetSessionResponse create() => GetSessionResponse._();
  @$core.override
  GetSessionResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetSessionResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetSessionResponse>(create);
  static GetSessionResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $5.Session get session => $_getN(0);
  @$pb.TagNumber(1)
  set session($5.Session value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSession() => $_has(0);
  @$pb.TagNumber(1)
  void clearSession() => $_clearField(1);
  @$pb.TagNumber(1)
  $5.Session ensureSession() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.SnapshotMetadata get metadata => $_getN(1);
  @$pb.TagNumber(2)
  set metadata($4.SnapshotMetadata value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasMetadata() => $_has(1);
  @$pb.TagNumber(2)
  void clearMetadata() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.SnapshotMetadata ensureMetadata() => $_ensure(1);

  /// Current persisted attempt when present; reading never starts a login.
  @$pb.TagNumber(3)
  $5.SessionLoginAttempt get loginAttempt => $_getN(2);
  @$pb.TagNumber(3)
  set loginAttempt($5.SessionLoginAttempt value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasLoginAttempt() => $_has(2);
  @$pb.TagNumber(3)
  void clearLoginAttempt() => $_clearField(3);
  @$pb.TagNumber(3)
  $5.SessionLoginAttempt ensureLoginAttempt() => $_ensure(2);
}

class StartSessionLoginRequest extends $pb.GeneratedMessage {
  factory StartSessionLoginRequest({
    $4.MutationContext? mutation,
    $4.ProfileRef? profile,
    $core.String? requestId,
    $5.SessionLoginPurpose? purpose,
  }) {
    final result = create();
    if (mutation != null) result.mutation = mutation;
    if (profile != null) result.profile = profile;
    if (requestId != null) result.requestId = requestId;
    if (purpose != null) result.purpose = purpose;
    return result;
  }

  StartSessionLoginRequest._();

  factory StartSessionLoginRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory StartSessionLoginRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StartSessionLoginRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.MutationContext>(1, _omitFieldNames ? '' : 'mutation',
        subBuilder: $4.MutationContext.create)
    ..aOM<$4.ProfileRef>(2, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aOS(3, _omitFieldNames ? '' : 'requestId')
    ..aE<$5.SessionLoginPurpose>(4, _omitFieldNames ? '' : 'purpose',
        enumValues: $5.SessionLoginPurpose.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartSessionLoginRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartSessionLoginRequest copyWith(
          void Function(StartSessionLoginRequest) updates) =>
      super.copyWith((message) => updates(message as StartSessionLoginRequest))
          as StartSessionLoginRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static StartSessionLoginRequest create() => StartSessionLoginRequest._();
  @$core.override
  StartSessionLoginRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static StartSessionLoginRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<StartSessionLoginRequest>(create);
  static StartSessionLoginRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.MutationContext get mutation => $_getN(0);
  @$pb.TagNumber(1)
  set mutation($4.MutationContext value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMutation() => $_has(0);
  @$pb.TagNumber(1)
  void clearMutation() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.MutationContext ensureMutation() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ProfileRef get profile => $_getN(1);
  @$pb.TagNumber(2)
  set profile($4.ProfileRef value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProfile() => $_has(1);
  @$pb.TagNumber(2)
  void clearProfile() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.ProfileRef ensureProfile() => $_ensure(1);

  /// Canonical UUID persisted before dispatch; bound to owner/profile.
  /// Matching retry returns the original attempt before stale CAS rejection;
  /// changed binding conflicts. A new request must satisfy current CAS.
  @$pb.TagNumber(3)
  $core.String get requestId => $_getSZ(2);
  @$pb.TagNumber(3)
  set requestId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRequestId() => $_has(2);
  @$pb.TagNumber(3)
  void clearRequestId() => $_clearField(3);

  /// Required. USER_SESSION needs the original registered user. IDENTITY_RECOVERY
  /// needs an existing protected migration and may lack a confirmed Node; native
  /// consent alone grants no Node rights and cannot silently replace that user.
  @$pb.TagNumber(4)
  $5.SessionLoginPurpose get purpose => $_getN(3);
  @$pb.TagNumber(4)
  set purpose($5.SessionLoginPurpose value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasPurpose() => $_has(3);
  @$pb.TagNumber(4)
  void clearPurpose() => $_clearField(4);
}

class StartSessionLoginResponse extends $pb.GeneratedMessage {
  factory StartSessionLoginResponse({
    $5.SessionLoginAttempt? attempt,
  }) {
    final result = create();
    if (attempt != null) result.attempt = attempt;
    return result;
  }

  StartSessionLoginResponse._();

  factory StartSessionLoginResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory StartSessionLoginResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StartSessionLoginResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$5.SessionLoginAttempt>(1, _omitFieldNames ? '' : 'attempt',
        subBuilder: $5.SessionLoginAttempt.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartSessionLoginResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartSessionLoginResponse copyWith(
          void Function(StartSessionLoginResponse) updates) =>
      super.copyWith((message) => updates(message as StartSessionLoginResponse))
          as StartSessionLoginResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static StartSessionLoginResponse create() => StartSessionLoginResponse._();
  @$core.override
  StartSessionLoginResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static StartSessionLoginResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<StartSessionLoginResponse>(create);
  static StartSessionLoginResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $5.SessionLoginAttempt get attempt => $_getN(0);
  @$pb.TagNumber(1)
  set attempt($5.SessionLoginAttempt value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasAttempt() => $_has(0);
  @$pb.TagNumber(1)
  void clearAttempt() => $_clearField(1);
  @$pb.TagNumber(1)
  $5.SessionLoginAttempt ensureAttempt() => $_ensure(0);
}

enum GetSessionLoginRequest_Selector { attemptId, requestId, current, notSet }

class GetSessionLoginRequest extends $pb.GeneratedMessage {
  factory GetSessionLoginRequest({
    $4.ProfileRef? profile,
    $core.String? attemptId,
    $core.String? requestId,
    $core.bool? current,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (attemptId != null) result.attemptId = attemptId;
    if (requestId != null) result.requestId = requestId;
    if (current != null) result.current = current;
    return result;
  }

  GetSessionLoginRequest._();

  factory GetSessionLoginRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetSessionLoginRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, GetSessionLoginRequest_Selector>
      _GetSessionLoginRequest_SelectorByTag = {
    2: GetSessionLoginRequest_Selector.attemptId,
    3: GetSessionLoginRequest_Selector.requestId,
    4: GetSessionLoginRequest_Selector.current,
    0: GetSessionLoginRequest_Selector.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetSessionLoginRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..oo(0, [2, 3, 4])
    ..aOM<$4.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aOS(2, _omitFieldNames ? '' : 'attemptId')
    ..aOS(3, _omitFieldNames ? '' : 'requestId')
    ..aOB(4, _omitFieldNames ? '' : 'current')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSessionLoginRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSessionLoginRequest copyWith(
          void Function(GetSessionLoginRequest) updates) =>
      super.copyWith((message) => updates(message as GetSessionLoginRequest))
          as GetSessionLoginRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetSessionLoginRequest create() => GetSessionLoginRequest._();
  @$core.override
  GetSessionLoginRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetSessionLoginRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetSessionLoginRequest>(create);
  static GetSessionLoginRequest? _defaultInstance;

  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  @$pb.TagNumber(4)
  GetSessionLoginRequest_Selector whichSelector() =>
      _GetSessionLoginRequest_SelectorByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(2)
  @$pb.TagNumber(3)
  @$pb.TagNumber(4)
  void clearSelector() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(1)
  $4.ProfileRef get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile($4.ProfileRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ProfileRef ensureProfile() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.String get attemptId => $_getSZ(1);
  @$pb.TagNumber(2)
  set attemptId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAttemptId() => $_has(1);
  @$pb.TagNumber(2)
  void clearAttemptId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get requestId => $_getSZ(2);
  @$pb.TagNumber(3)
  set requestId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRequestId() => $_has(2);
  @$pb.TagNumber(3)
  void clearRequestId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get current => $_getBF(3);
  @$pb.TagNumber(4)
  set current($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasCurrent() => $_has(3);
  @$pb.TagNumber(4)
  void clearCurrent() => $_clearField(4);
}

class GetSessionLoginResponse extends $pb.GeneratedMessage {
  factory GetSessionLoginResponse({
    $5.SessionLoginAttempt? attempt,
  }) {
    final result = create();
    if (attempt != null) result.attempt = attempt;
    return result;
  }

  GetSessionLoginResponse._();

  factory GetSessionLoginResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetSessionLoginResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetSessionLoginResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$5.SessionLoginAttempt>(1, _omitFieldNames ? '' : 'attempt',
        subBuilder: $5.SessionLoginAttempt.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSessionLoginResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSessionLoginResponse copyWith(
          void Function(GetSessionLoginResponse) updates) =>
      super.copyWith((message) => updates(message as GetSessionLoginResponse))
          as GetSessionLoginResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetSessionLoginResponse create() => GetSessionLoginResponse._();
  @$core.override
  GetSessionLoginResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetSessionLoginResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetSessionLoginResponse>(create);
  static GetSessionLoginResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $5.SessionLoginAttempt get attempt => $_getN(0);
  @$pb.TagNumber(1)
  set attempt($5.SessionLoginAttempt value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasAttempt() => $_has(0);
  @$pb.TagNumber(1)
  void clearAttempt() => $_clearField(1);
  @$pb.TagNumber(1)
  $5.SessionLoginAttempt ensureAttempt() => $_ensure(0);
}

class ListExitNodesRequest extends $pb.GeneratedMessage {
  factory ListExitNodesRequest({
    $4.ProfileRef? profile,
    $4.PageRequest? page,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (page != null) result.page = page;
    return result;
  }

  ListExitNodesRequest._();

  factory ListExitNodesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListExitNodesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListExitNodesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aOM<$4.PageRequest>(2, _omitFieldNames ? '' : 'page',
        subBuilder: $4.PageRequest.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListExitNodesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListExitNodesRequest copyWith(void Function(ListExitNodesRequest) updates) =>
      super.copyWith((message) => updates(message as ListExitNodesRequest))
          as ListExitNodesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListExitNodesRequest create() => ListExitNodesRequest._();
  @$core.override
  ListExitNodesRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListExitNodesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListExitNodesRequest>(create);
  static ListExitNodesRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.ProfileRef get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile($4.ProfileRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ProfileRef ensureProfile() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.PageRequest get page => $_getN(1);
  @$pb.TagNumber(2)
  set page($4.PageRequest value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasPage() => $_has(1);
  @$pb.TagNumber(2)
  void clearPage() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.PageRequest ensurePage() => $_ensure(1);
}

class ListExitNodesResponse extends $pb.GeneratedMessage {
  factory ListExitNodesResponse({
    $core.Iterable<$6.ExitNode>? exitNodes,
    $4.PageResponse? page,
  }) {
    final result = create();
    if (exitNodes != null) result.exitNodes.addAll(exitNodes);
    if (page != null) result.page = page;
    return result;
  }

  ListExitNodesResponse._();

  factory ListExitNodesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListExitNodesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListExitNodesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..pPM<$6.ExitNode>(1, _omitFieldNames ? '' : 'exitNodes',
        subBuilder: $6.ExitNode.create)
    ..aOM<$4.PageResponse>(2, _omitFieldNames ? '' : 'page',
        subBuilder: $4.PageResponse.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListExitNodesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListExitNodesResponse copyWith(
          void Function(ListExitNodesResponse) updates) =>
      super.copyWith((message) => updates(message as ListExitNodesResponse))
          as ListExitNodesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListExitNodesResponse create() => ListExitNodesResponse._();
  @$core.override
  ListExitNodesResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListExitNodesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListExitNodesResponse>(create);
  static ListExitNodesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$6.ExitNode> get exitNodes => $_getList(0);

  @$pb.TagNumber(2)
  $4.PageResponse get page => $_getN(1);
  @$pb.TagNumber(2)
  set page($4.PageResponse value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasPage() => $_has(1);
  @$pb.TagNumber(2)
  void clearPage() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.PageResponse ensurePage() => $_ensure(1);
}

class GetExitNodeRequest extends $pb.GeneratedMessage {
  factory GetExitNodeRequest({
    $4.ProfileRef? profile,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    return result;
  }

  GetExitNodeRequest._();

  factory GetExitNodeRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetExitNodeRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetExitNodeRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetExitNodeRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetExitNodeRequest copyWith(void Function(GetExitNodeRequest) updates) =>
      super.copyWith((message) => updates(message as GetExitNodeRequest))
          as GetExitNodeRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetExitNodeRequest create() => GetExitNodeRequest._();
  @$core.override
  GetExitNodeRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetExitNodeRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetExitNodeRequest>(create);
  static GetExitNodeRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.ProfileRef get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile($4.ProfileRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ProfileRef ensureProfile() => $_ensure(0);
}

class GetExitNodeResponse extends $pb.GeneratedMessage {
  factory GetExitNodeResponse({
    $6.ExitNodeStatus? status,
  }) {
    final result = create();
    if (status != null) result.status = status;
    return result;
  }

  GetExitNodeResponse._();

  factory GetExitNodeResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetExitNodeResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetExitNodeResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$6.ExitNodeStatus>(1, _omitFieldNames ? '' : 'status',
        subBuilder: $6.ExitNodeStatus.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetExitNodeResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetExitNodeResponse copyWith(void Function(GetExitNodeResponse) updates) =>
      super.copyWith((message) => updates(message as GetExitNodeResponse))
          as GetExitNodeResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetExitNodeResponse create() => GetExitNodeResponse._();
  @$core.override
  GetExitNodeResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetExitNodeResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetExitNodeResponse>(create);
  static GetExitNodeResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $6.ExitNodeStatus get status => $_getN(0);
  @$pb.TagNumber(1)
  set status($6.ExitNodeStatus value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasStatus() => $_has(0);
  @$pb.TagNumber(1)
  void clearStatus() => $_clearField(1);
  @$pb.TagNumber(1)
  $6.ExitNodeStatus ensureStatus() => $_ensure(0);
}

class SelectExitNodeRequest extends $pb.GeneratedMessage {
  factory SelectExitNodeRequest({
    $4.MutationContext? mutation,
    $4.ProfileRef? profile,
    $core.String? exitNodeId,
    $6.LanAccess? lanAccess,
    $6.ExitFamilyMode? familyMode,
  }) {
    final result = create();
    if (mutation != null) result.mutation = mutation;
    if (profile != null) result.profile = profile;
    if (exitNodeId != null) result.exitNodeId = exitNodeId;
    if (lanAccess != null) result.lanAccess = lanAccess;
    if (familyMode != null) result.familyMode = familyMode;
    return result;
  }

  SelectExitNodeRequest._();

  factory SelectExitNodeRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory SelectExitNodeRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SelectExitNodeRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.MutationContext>(1, _omitFieldNames ? '' : 'mutation',
        subBuilder: $4.MutationContext.create)
    ..aOM<$4.ProfileRef>(2, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aOS(3, _omitFieldNames ? '' : 'exitNodeId')
    ..aE<$6.LanAccess>(4, _omitFieldNames ? '' : 'lanAccess',
        enumValues: $6.LanAccess.values)
    ..aE<$6.ExitFamilyMode>(5, _omitFieldNames ? '' : 'familyMode',
        enumValues: $6.ExitFamilyMode.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SelectExitNodeRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SelectExitNodeRequest copyWith(
          void Function(SelectExitNodeRequest) updates) =>
      super.copyWith((message) => updates(message as SelectExitNodeRequest))
          as SelectExitNodeRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static SelectExitNodeRequest create() => SelectExitNodeRequest._();
  @$core.override
  SelectExitNodeRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static SelectExitNodeRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SelectExitNodeRequest>(create);
  static SelectExitNodeRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.MutationContext get mutation => $_getN(0);
  @$pb.TagNumber(1)
  set mutation($4.MutationContext value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMutation() => $_has(0);
  @$pb.TagNumber(1)
  void clearMutation() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.MutationContext ensureMutation() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ProfileRef get profile => $_getN(1);
  @$pb.TagNumber(2)
  set profile($4.ProfileRef value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProfile() => $_has(1);
  @$pb.TagNumber(2)
  void clearProfile() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.ProfileRef ensureProfile() => $_ensure(1);

  @$pb.TagNumber(3)
  $core.String get exitNodeId => $_getSZ(2);
  @$pb.TagNumber(3)
  set exitNodeId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasExitNodeId() => $_has(2);
  @$pb.TagNumber(3)
  void clearExitNodeId() => $_clearField(3);

  @$pb.TagNumber(4)
  $6.LanAccess get lanAccess => $_getN(3);
  @$pb.TagNumber(4)
  set lanAccess($6.LanAccess value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasLanAccess() => $_has(3);
  @$pb.TagNumber(4)
  void clearLanAccess() => $_clearField(4);

  /// Must be explicitly listed in ExitNode.allowed_family_modes.
  /// UNSPECIFIED/NONE and unknown values fail INVALID_ARGUMENT; no downgrade.
  @$pb.TagNumber(5)
  $6.ExitFamilyMode get familyMode => $_getN(4);
  @$pb.TagNumber(5)
  set familyMode($6.ExitFamilyMode value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasFamilyMode() => $_has(4);
  @$pb.TagNumber(5)
  void clearFamilyMode() => $_clearField(5);
}

class SelectExitNodeResponse extends $pb.GeneratedMessage {
  factory SelectExitNodeResponse({
    $4.SelectionResult? selection,
    $4.ConnectionContinuity? continuity,
  }) {
    final result = create();
    if (selection != null) result.selection = selection;
    if (continuity != null) result.continuity = continuity;
    return result;
  }

  SelectExitNodeResponse._();

  factory SelectExitNodeResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory SelectExitNodeResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SelectExitNodeResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.SelectionResult>(1, _omitFieldNames ? '' : 'selection',
        subBuilder: $4.SelectionResult.create)
    ..aE<$4.ConnectionContinuity>(2, _omitFieldNames ? '' : 'continuity',
        enumValues: $4.ConnectionContinuity.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SelectExitNodeResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SelectExitNodeResponse copyWith(
          void Function(SelectExitNodeResponse) updates) =>
      super.copyWith((message) => updates(message as SelectExitNodeResponse))
          as SelectExitNodeResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static SelectExitNodeResponse create() => SelectExitNodeResponse._();
  @$core.override
  SelectExitNodeResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static SelectExitNodeResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SelectExitNodeResponse>(create);
  static SelectExitNodeResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $4.SelectionResult get selection => $_getN(0);
  @$pb.TagNumber(1)
  set selection($4.SelectionResult value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSelection() => $_has(0);
  @$pb.TagNumber(1)
  void clearSelection() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.SelectionResult ensureSelection() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ConnectionContinuity get continuity => $_getN(1);
  @$pb.TagNumber(2)
  set continuity($4.ConnectionContinuity value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasContinuity() => $_has(1);
  @$pb.TagNumber(2)
  void clearContinuity() => $_clearField(2);
}

class ClearExitNodeRequest extends $pb.GeneratedMessage {
  factory ClearExitNodeRequest({
    $4.MutationContext? mutation,
    $4.ProfileRef? profile,
  }) {
    final result = create();
    if (mutation != null) result.mutation = mutation;
    if (profile != null) result.profile = profile;
    return result;
  }

  ClearExitNodeRequest._();

  factory ClearExitNodeRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ClearExitNodeRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ClearExitNodeRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.MutationContext>(1, _omitFieldNames ? '' : 'mutation',
        subBuilder: $4.MutationContext.create)
    ..aOM<$4.ProfileRef>(2, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ClearExitNodeRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ClearExitNodeRequest copyWith(void Function(ClearExitNodeRequest) updates) =>
      super.copyWith((message) => updates(message as ClearExitNodeRequest))
          as ClearExitNodeRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ClearExitNodeRequest create() => ClearExitNodeRequest._();
  @$core.override
  ClearExitNodeRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ClearExitNodeRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ClearExitNodeRequest>(create);
  static ClearExitNodeRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.MutationContext get mutation => $_getN(0);
  @$pb.TagNumber(1)
  set mutation($4.MutationContext value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMutation() => $_has(0);
  @$pb.TagNumber(1)
  void clearMutation() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.MutationContext ensureMutation() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ProfileRef get profile => $_getN(1);
  @$pb.TagNumber(2)
  set profile($4.ProfileRef value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProfile() => $_has(1);
  @$pb.TagNumber(2)
  void clearProfile() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.ProfileRef ensureProfile() => $_ensure(1);
}

class ClearExitNodeResponse extends $pb.GeneratedMessage {
  factory ClearExitNodeResponse({
    $4.SelectionResult? selection,
    $4.ConnectionContinuity? continuity,
  }) {
    final result = create();
    if (selection != null) result.selection = selection;
    if (continuity != null) result.continuity = continuity;
    return result;
  }

  ClearExitNodeResponse._();

  factory ClearExitNodeResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ClearExitNodeResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ClearExitNodeResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.SelectionResult>(1, _omitFieldNames ? '' : 'selection',
        subBuilder: $4.SelectionResult.create)
    ..aE<$4.ConnectionContinuity>(2, _omitFieldNames ? '' : 'continuity',
        enumValues: $4.ConnectionContinuity.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ClearExitNodeResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ClearExitNodeResponse copyWith(
          void Function(ClearExitNodeResponse) updates) =>
      super.copyWith((message) => updates(message as ClearExitNodeResponse))
          as ClearExitNodeResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ClearExitNodeResponse create() => ClearExitNodeResponse._();
  @$core.override
  ClearExitNodeResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ClearExitNodeResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ClearExitNodeResponse>(create);
  static ClearExitNodeResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $4.SelectionResult get selection => $_getN(0);
  @$pb.TagNumber(1)
  set selection($4.SelectionResult value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSelection() => $_has(0);
  @$pb.TagNumber(1)
  void clearSelection() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.SelectionResult ensureSelection() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ConnectionContinuity get continuity => $_getN(1);
  @$pb.TagNumber(2)
  set continuity($4.ConnectionContinuity value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasContinuity() => $_has(1);
  @$pb.TagNumber(2)
  void clearContinuity() => $_clearField(2);
}

class GetPreferencesRequest extends $pb.GeneratedMessage {
  factory GetPreferencesRequest({
    $4.ProfileRef? profile,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    return result;
  }

  GetPreferencesRequest._();

  factory GetPreferencesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetPreferencesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetPreferencesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetPreferencesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetPreferencesRequest copyWith(
          void Function(GetPreferencesRequest) updates) =>
      super.copyWith((message) => updates(message as GetPreferencesRequest))
          as GetPreferencesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetPreferencesRequest create() => GetPreferencesRequest._();
  @$core.override
  GetPreferencesRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetPreferencesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetPreferencesRequest>(create);
  static GetPreferencesRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.ProfileRef get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile($4.ProfileRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ProfileRef ensureProfile() => $_ensure(0);
}

class GetPreferencesResponse extends $pb.GeneratedMessage {
  factory GetPreferencesResponse({
    $6.Preferences? preferences,
  }) {
    final result = create();
    if (preferences != null) result.preferences = preferences;
    return result;
  }

  GetPreferencesResponse._();

  factory GetPreferencesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetPreferencesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetPreferencesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$6.Preferences>(1, _omitFieldNames ? '' : 'preferences',
        subBuilder: $6.Preferences.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetPreferencesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetPreferencesResponse copyWith(
          void Function(GetPreferencesResponse) updates) =>
      super.copyWith((message) => updates(message as GetPreferencesResponse))
          as GetPreferencesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetPreferencesResponse create() => GetPreferencesResponse._();
  @$core.override
  GetPreferencesResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetPreferencesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetPreferencesResponse>(create);
  static GetPreferencesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $6.Preferences get preferences => $_getN(0);
  @$pb.TagNumber(1)
  set preferences($6.Preferences value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasPreferences() => $_has(0);
  @$pb.TagNumber(1)
  void clearPreferences() => $_clearField(1);
  @$pb.TagNumber(1)
  $6.Preferences ensurePreferences() => $_ensure(0);
}

class SetPreferencesRequest extends $pb.GeneratedMessage {
  factory SetPreferencesRequest({
    $4.MutationContext? mutation,
    $4.ProfileRef? profile,
    $6.PreferencesPatch? patch,
  }) {
    final result = create();
    if (mutation != null) result.mutation = mutation;
    if (profile != null) result.profile = profile;
    if (patch != null) result.patch = patch;
    return result;
  }

  SetPreferencesRequest._();

  factory SetPreferencesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory SetPreferencesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetPreferencesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.MutationContext>(1, _omitFieldNames ? '' : 'mutation',
        subBuilder: $4.MutationContext.create)
    ..aOM<$4.ProfileRef>(2, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aOM<$6.PreferencesPatch>(3, _omitFieldNames ? '' : 'patch',
        subBuilder: $6.PreferencesPatch.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetPreferencesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetPreferencesRequest copyWith(
          void Function(SetPreferencesRequest) updates) =>
      super.copyWith((message) => updates(message as SetPreferencesRequest))
          as SetPreferencesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static SetPreferencesRequest create() => SetPreferencesRequest._();
  @$core.override
  SetPreferencesRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static SetPreferencesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetPreferencesRequest>(create);
  static SetPreferencesRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.MutationContext get mutation => $_getN(0);
  @$pb.TagNumber(1)
  set mutation($4.MutationContext value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMutation() => $_has(0);
  @$pb.TagNumber(1)
  void clearMutation() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.MutationContext ensureMutation() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ProfileRef get profile => $_getN(1);
  @$pb.TagNumber(2)
  set profile($4.ProfileRef value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProfile() => $_has(1);
  @$pb.TagNumber(2)
  void clearProfile() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.ProfileRef ensureProfile() => $_ensure(1);

  @$pb.TagNumber(3)
  $6.PreferencesPatch get patch => $_getN(2);
  @$pb.TagNumber(3)
  set patch($6.PreferencesPatch value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasPatch() => $_has(2);
  @$pb.TagNumber(3)
  void clearPatch() => $_clearField(3);
  @$pb.TagNumber(3)
  $6.PreferencesPatch ensurePatch() => $_ensure(2);
}

class SetPreferencesResponse extends $pb.GeneratedMessage {
  factory SetPreferencesResponse({
    $4.ChangeResult? change,
  }) {
    final result = create();
    if (change != null) result.change = change;
    return result;
  }

  SetPreferencesResponse._();

  factory SetPreferencesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory SetPreferencesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetPreferencesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.ChangeResult>(1, _omitFieldNames ? '' : 'change',
        subBuilder: $4.ChangeResult.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetPreferencesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetPreferencesResponse copyWith(
          void Function(SetPreferencesResponse) updates) =>
      super.copyWith((message) => updates(message as SetPreferencesResponse))
          as SetPreferencesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static SetPreferencesResponse create() => SetPreferencesResponse._();
  @$core.override
  SetPreferencesResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static SetPreferencesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetPreferencesResponse>(create);
  static SetPreferencesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $4.ChangeResult get change => $_getN(0);
  @$pb.TagNumber(1)
  set change($4.ChangeResult value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasChange() => $_has(0);
  @$pb.TagNumber(1)
  void clearChange() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ChangeResult ensureChange() => $_ensure(0);
}

class ResetPreferencesRequest extends $pb.GeneratedMessage {
  factory ResetPreferencesRequest({
    $4.MutationContext? mutation,
    $4.ProfileRef? profile,
    $core.Iterable<$6.PreferenceKey>? keys,
  }) {
    final result = create();
    if (mutation != null) result.mutation = mutation;
    if (profile != null) result.profile = profile;
    if (keys != null) result.keys.addAll(keys);
    return result;
  }

  ResetPreferencesRequest._();

  factory ResetPreferencesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ResetPreferencesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ResetPreferencesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.MutationContext>(1, _omitFieldNames ? '' : 'mutation',
        subBuilder: $4.MutationContext.create)
    ..aOM<$4.ProfileRef>(2, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..pc<$6.PreferenceKey>(3, _omitFieldNames ? '' : 'keys', $pb.PbFieldType.KE,
        valueOf: $6.PreferenceKey.valueOf,
        enumValues: $6.PreferenceKey.values,
        defaultEnumValue: $6.PreferenceKey.PREFERENCE_KEY_UNSPECIFIED)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ResetPreferencesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ResetPreferencesRequest copyWith(
          void Function(ResetPreferencesRequest) updates) =>
      super.copyWith((message) => updates(message as ResetPreferencesRequest))
          as ResetPreferencesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ResetPreferencesRequest create() => ResetPreferencesRequest._();
  @$core.override
  ResetPreferencesRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ResetPreferencesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ResetPreferencesRequest>(create);
  static ResetPreferencesRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.MutationContext get mutation => $_getN(0);
  @$pb.TagNumber(1)
  set mutation($4.MutationContext value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMutation() => $_has(0);
  @$pb.TagNumber(1)
  void clearMutation() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.MutationContext ensureMutation() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ProfileRef get profile => $_getN(1);
  @$pb.TagNumber(2)
  set profile($4.ProfileRef value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProfile() => $_has(1);
  @$pb.TagNumber(2)
  void clearProfile() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.ProfileRef ensureProfile() => $_ensure(1);

  @$pb.TagNumber(3)
  $pb.PbList<$6.PreferenceKey> get keys => $_getList(2);
}

class ResetPreferencesResponse extends $pb.GeneratedMessage {
  factory ResetPreferencesResponse({
    $4.ChangeResult? change,
  }) {
    final result = create();
    if (change != null) result.change = change;
    return result;
  }

  ResetPreferencesResponse._();

  factory ResetPreferencesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ResetPreferencesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ResetPreferencesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.ChangeResult>(1, _omitFieldNames ? '' : 'change',
        subBuilder: $4.ChangeResult.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ResetPreferencesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ResetPreferencesResponse copyWith(
          void Function(ResetPreferencesResponse) updates) =>
      super.copyWith((message) => updates(message as ResetPreferencesResponse))
          as ResetPreferencesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ResetPreferencesResponse create() => ResetPreferencesResponse._();
  @$core.override
  ResetPreferencesResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ResetPreferencesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ResetPreferencesResponse>(create);
  static ResetPreferencesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $4.ChangeResult get change => $_getN(0);
  @$pb.TagNumber(1)
  set change($4.ChangeResult value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasChange() => $_has(0);
  @$pb.TagNumber(1)
  void clearChange() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ChangeResult ensureChange() => $_ensure(0);
}

class ListManagedSettingsRequest extends $pb.GeneratedMessage {
  factory ListManagedSettingsRequest({
    $4.ProfileRef? profile,
    $core.bool? refresh,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (refresh != null) result.refresh = refresh;
    return result;
  }

  ListManagedSettingsRequest._();

  factory ListManagedSettingsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListManagedSettingsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListManagedSettingsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aOB(2, _omitFieldNames ? '' : 'refresh')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListManagedSettingsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListManagedSettingsRequest copyWith(
          void Function(ListManagedSettingsRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ListManagedSettingsRequest))
          as ListManagedSettingsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListManagedSettingsRequest create() => ListManagedSettingsRequest._();
  @$core.override
  ListManagedSettingsRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListManagedSettingsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListManagedSettingsRequest>(create);
  static ListManagedSettingsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.ProfileRef get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile($4.ProfileRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ProfileRef ensureProfile() => $_ensure(0);

  /// Re-read the trusted OS store and reconcile the runtime before answering.
  @$pb.TagNumber(2)
  $core.bool get refresh => $_getBF(1);
  @$pb.TagNumber(2)
  set refresh($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRefresh() => $_has(1);
  @$pb.TagNumber(2)
  void clearRefresh() => $_clearField(2);
}

class ListManagedSettingsResponse extends $pb.GeneratedMessage {
  factory ListManagedSettingsResponse({
    $core.Iterable<$6.ManagedSetting>? settings,
    $4.SnapshotMetadata? metadata,
    $6.DevicePolicyObservation? observation,
  }) {
    final result = create();
    if (settings != null) result.settings.addAll(settings);
    if (metadata != null) result.metadata = metadata;
    if (observation != null) result.observation = observation;
    return result;
  }

  ListManagedSettingsResponse._();

  factory ListManagedSettingsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListManagedSettingsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListManagedSettingsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..pPM<$6.ManagedSetting>(1, _omitFieldNames ? '' : 'settings',
        subBuilder: $6.ManagedSetting.create)
    ..aOM<$4.SnapshotMetadata>(2, _omitFieldNames ? '' : 'metadata',
        subBuilder: $4.SnapshotMetadata.create)
    ..aOM<$6.DevicePolicyObservation>(3, _omitFieldNames ? '' : 'observation',
        subBuilder: $6.DevicePolicyObservation.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListManagedSettingsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListManagedSettingsResponse copyWith(
          void Function(ListManagedSettingsResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListManagedSettingsResponse))
          as ListManagedSettingsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListManagedSettingsResponse create() =>
      ListManagedSettingsResponse._();
  @$core.override
  ListManagedSettingsResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListManagedSettingsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListManagedSettingsResponse>(create);
  static ListManagedSettingsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$6.ManagedSetting> get settings => $_getList(0);

  @$pb.TagNumber(2)
  $4.SnapshotMetadata get metadata => $_getN(1);
  @$pb.TagNumber(2)
  set metadata($4.SnapshotMetadata value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasMetadata() => $_has(1);
  @$pb.TagNumber(2)
  void clearMetadata() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.SnapshotMetadata ensureMetadata() => $_ensure(1);

  @$pb.TagNumber(3)
  $6.DevicePolicyObservation get observation => $_getN(2);
  @$pb.TagNumber(3)
  set observation($6.DevicePolicyObservation value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasObservation() => $_has(2);
  @$pb.TagNumber(3)
  void clearObservation() => $_clearField(3);
  @$pb.TagNumber(3)
  $6.DevicePolicyObservation ensureObservation() => $_ensure(2);
}

class ListResourcesRequest extends $pb.GeneratedMessage {
  factory ListResourcesRequest({
    $4.ProfileRef? profile,
    $4.PageRequest? page,
    $core.String? search,
    $core.Iterable<$6.ResourceKind>? kinds,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (page != null) result.page = page;
    if (search != null) result.search = search;
    if (kinds != null) result.kinds.addAll(kinds);
    return result;
  }

  ListResourcesRequest._();

  factory ListResourcesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListResourcesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListResourcesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aOM<$4.PageRequest>(2, _omitFieldNames ? '' : 'page',
        subBuilder: $4.PageRequest.create)
    ..aOS(3, _omitFieldNames ? '' : 'search')
    ..pc<$6.ResourceKind>(4, _omitFieldNames ? '' : 'kinds', $pb.PbFieldType.KE,
        valueOf: $6.ResourceKind.valueOf,
        enumValues: $6.ResourceKind.values,
        defaultEnumValue: $6.ResourceKind.RESOURCE_KIND_UNSPECIFIED)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListResourcesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListResourcesRequest copyWith(void Function(ListResourcesRequest) updates) =>
      super.copyWith((message) => updates(message as ListResourcesRequest))
          as ListResourcesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListResourcesRequest create() => ListResourcesRequest._();
  @$core.override
  ListResourcesRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListResourcesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListResourcesRequest>(create);
  static ListResourcesRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.ProfileRef get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile($4.ProfileRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ProfileRef ensureProfile() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.PageRequest get page => $_getN(1);
  @$pb.TagNumber(2)
  set page($4.PageRequest value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasPage() => $_has(1);
  @$pb.TagNumber(2)
  void clearPage() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.PageRequest ensurePage() => $_ensure(1);

  @$pb.TagNumber(3)
  $core.String get search => $_getSZ(2);
  @$pb.TagNumber(3)
  set search($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSearch() => $_has(2);
  @$pb.TagNumber(3)
  void clearSearch() => $_clearField(3);

  @$pb.TagNumber(4)
  $pb.PbList<$6.ResourceKind> get kinds => $_getList(3);
}

class ListResourcesResponse extends $pb.GeneratedMessage {
  factory ListResourcesResponse({
    $core.Iterable<$6.Resource>? resources,
    $4.PageResponse? page,
  }) {
    final result = create();
    if (resources != null) result.resources.addAll(resources);
    if (page != null) result.page = page;
    return result;
  }

  ListResourcesResponse._();

  factory ListResourcesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListResourcesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListResourcesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..pPM<$6.Resource>(1, _omitFieldNames ? '' : 'resources',
        subBuilder: $6.Resource.create)
    ..aOM<$4.PageResponse>(2, _omitFieldNames ? '' : 'page',
        subBuilder: $4.PageResponse.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListResourcesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListResourcesResponse copyWith(
          void Function(ListResourcesResponse) updates) =>
      super.copyWith((message) => updates(message as ListResourcesResponse))
          as ListResourcesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListResourcesResponse create() => ListResourcesResponse._();
  @$core.override
  ListResourcesResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListResourcesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListResourcesResponse>(create);
  static ListResourcesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$6.Resource> get resources => $_getList(0);

  @$pb.TagNumber(2)
  $4.PageResponse get page => $_getN(1);
  @$pb.TagNumber(2)
  set page($4.PageResponse value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasPage() => $_has(1);
  @$pb.TagNumber(2)
  void clearPage() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.PageResponse ensurePage() => $_ensure(1);
}

class SetResourceEnabledRequest extends $pb.GeneratedMessage {
  factory SetResourceEnabledRequest({
    $4.MutationContext? mutation,
    $4.ProfileRef? profile,
    $core.String? resourceId,
    $core.bool? enabled,
  }) {
    final result = create();
    if (mutation != null) result.mutation = mutation;
    if (profile != null) result.profile = profile;
    if (resourceId != null) result.resourceId = resourceId;
    if (enabled != null) result.enabled = enabled;
    return result;
  }

  SetResourceEnabledRequest._();

  factory SetResourceEnabledRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory SetResourceEnabledRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetResourceEnabledRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.MutationContext>(1, _omitFieldNames ? '' : 'mutation',
        subBuilder: $4.MutationContext.create)
    ..aOM<$4.ProfileRef>(2, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aOS(3, _omitFieldNames ? '' : 'resourceId')
    ..aOB(4, _omitFieldNames ? '' : 'enabled')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetResourceEnabledRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetResourceEnabledRequest copyWith(
          void Function(SetResourceEnabledRequest) updates) =>
      super.copyWith((message) => updates(message as SetResourceEnabledRequest))
          as SetResourceEnabledRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static SetResourceEnabledRequest create() => SetResourceEnabledRequest._();
  @$core.override
  SetResourceEnabledRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static SetResourceEnabledRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetResourceEnabledRequest>(create);
  static SetResourceEnabledRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.MutationContext get mutation => $_getN(0);
  @$pb.TagNumber(1)
  set mutation($4.MutationContext value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMutation() => $_has(0);
  @$pb.TagNumber(1)
  void clearMutation() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.MutationContext ensureMutation() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ProfileRef get profile => $_getN(1);
  @$pb.TagNumber(2)
  set profile($4.ProfileRef value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProfile() => $_has(1);
  @$pb.TagNumber(2)
  void clearProfile() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.ProfileRef ensureProfile() => $_ensure(1);

  @$pb.TagNumber(3)
  $core.String get resourceId => $_getSZ(2);
  @$pb.TagNumber(3)
  set resourceId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasResourceId() => $_has(2);
  @$pb.TagNumber(3)
  void clearResourceId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get enabled => $_getBF(3);
  @$pb.TagNumber(4)
  set enabled($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasEnabled() => $_has(3);
  @$pb.TagNumber(4)
  void clearEnabled() => $_clearField(4);
}

class SetResourceEnabledResponse extends $pb.GeneratedMessage {
  factory SetResourceEnabledResponse({
    $4.ChangeResult? change,
  }) {
    final result = create();
    if (change != null) result.change = change;
    return result;
  }

  SetResourceEnabledResponse._();

  factory SetResourceEnabledResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory SetResourceEnabledResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetResourceEnabledResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.ChangeResult>(1, _omitFieldNames ? '' : 'change',
        subBuilder: $4.ChangeResult.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetResourceEnabledResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetResourceEnabledResponse copyWith(
          void Function(SetResourceEnabledResponse) updates) =>
      super.copyWith(
              (message) => updates(message as SetResourceEnabledResponse))
          as SetResourceEnabledResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static SetResourceEnabledResponse create() => SetResourceEnabledResponse._();
  @$core.override
  SetResourceEnabledResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static SetResourceEnabledResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetResourceEnabledResponse>(create);
  static SetResourceEnabledResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $4.ChangeResult get change => $_getN(0);
  @$pb.TagNumber(1)
  set change($4.ChangeResult value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasChange() => $_has(0);
  @$pb.TagNumber(1)
  void clearChange() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ChangeResult ensureChange() => $_ensure(0);
}

class NotifyLifecycleRequest extends $pb.GeneratedMessage {
  factory NotifyLifecycleRequest({
    $4.MutationContext? mutation,
    $4.ProfileRef? profile,
    $6.LifecycleEvent? event,
  }) {
    final result = create();
    if (mutation != null) result.mutation = mutation;
    if (profile != null) result.profile = profile;
    if (event != null) result.event = event;
    return result;
  }

  NotifyLifecycleRequest._();

  factory NotifyLifecycleRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory NotifyLifecycleRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'NotifyLifecycleRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.MutationContext>(1, _omitFieldNames ? '' : 'mutation',
        subBuilder: $4.MutationContext.create)
    ..aOM<$4.ProfileRef>(2, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aE<$6.LifecycleEvent>(3, _omitFieldNames ? '' : 'event',
        enumValues: $6.LifecycleEvent.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  NotifyLifecycleRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  NotifyLifecycleRequest copyWith(
          void Function(NotifyLifecycleRequest) updates) =>
      super.copyWith((message) => updates(message as NotifyLifecycleRequest))
          as NotifyLifecycleRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static NotifyLifecycleRequest create() => NotifyLifecycleRequest._();
  @$core.override
  NotifyLifecycleRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static NotifyLifecycleRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<NotifyLifecycleRequest>(create);
  static NotifyLifecycleRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.MutationContext get mutation => $_getN(0);
  @$pb.TagNumber(1)
  set mutation($4.MutationContext value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMutation() => $_has(0);
  @$pb.TagNumber(1)
  void clearMutation() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.MutationContext ensureMutation() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ProfileRef get profile => $_getN(1);
  @$pb.TagNumber(2)
  set profile($4.ProfileRef value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProfile() => $_has(1);
  @$pb.TagNumber(2)
  void clearProfile() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.ProfileRef ensureProfile() => $_ensure(1);

  @$pb.TagNumber(3)
  $6.LifecycleEvent get event => $_getN(2);
  @$pb.TagNumber(3)
  set event($6.LifecycleEvent value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasEvent() => $_has(2);
  @$pb.TagNumber(3)
  void clearEvent() => $_clearField(3);
}

class NotifyLifecycleResponse extends $pb.GeneratedMessage {
  factory NotifyLifecycleResponse({
    $4.ChangeResult? change,
  }) {
    final result = create();
    if (change != null) result.change = change;
    return result;
  }

  NotifyLifecycleResponse._();

  factory NotifyLifecycleResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory NotifyLifecycleResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'NotifyLifecycleResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.ChangeResult>(1, _omitFieldNames ? '' : 'change',
        subBuilder: $4.ChangeResult.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  NotifyLifecycleResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  NotifyLifecycleResponse copyWith(
          void Function(NotifyLifecycleResponse) updates) =>
      super.copyWith((message) => updates(message as NotifyLifecycleResponse))
          as NotifyLifecycleResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static NotifyLifecycleResponse create() => NotifyLifecycleResponse._();
  @$core.override
  NotifyLifecycleResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static NotifyLifecycleResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<NotifyLifecycleResponse>(create);
  static NotifyLifecycleResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $4.ChangeResult get change => $_getN(0);
  @$pb.TagNumber(1)
  set change($4.ChangeResult value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasChange() => $_has(0);
  @$pb.TagNumber(1)
  void clearChange() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ChangeResult ensureChange() => $_ensure(0);
}

class GetUpdateInfoRequest extends $pb.GeneratedMessage {
  factory GetUpdateInfoRequest({
    $4.BuildIdentity? reportedUi,
  }) {
    final result = create();
    if (reportedUi != null) result.reportedUi = reportedUi;
    return result;
  }

  GetUpdateInfoRequest._();

  factory GetUpdateInfoRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetUpdateInfoRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetUpdateInfoRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.BuildIdentity>(1, _omitFieldNames ? '' : 'reportedUi',
        subBuilder: $4.BuildIdentity.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetUpdateInfoRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetUpdateInfoRequest copyWith(void Function(GetUpdateInfoRequest) updates) =>
      super.copyWith((message) => updates(message as GetUpdateInfoRequest))
          as GetUpdateInfoRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetUpdateInfoRequest create() => GetUpdateInfoRequest._();
  @$core.override
  GetUpdateInfoRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetUpdateInfoRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetUpdateInfoRequest>(create);
  static GetUpdateInfoRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.BuildIdentity get reportedUi => $_getN(0);
  @$pb.TagNumber(1)
  set reportedUi($4.BuildIdentity value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasReportedUi() => $_has(0);
  @$pb.TagNumber(1)
  void clearReportedUi() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.BuildIdentity ensureReportedUi() => $_ensure(0);
}

class GetUpdateInfoResponse extends $pb.GeneratedMessage {
  factory GetUpdateInfoResponse({
    $6.UpdateInfo? info,
  }) {
    final result = create();
    if (info != null) result.info = info;
    return result;
  }

  GetUpdateInfoResponse._();

  factory GetUpdateInfoResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetUpdateInfoResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetUpdateInfoResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$6.UpdateInfo>(1, _omitFieldNames ? '' : 'info',
        subBuilder: $6.UpdateInfo.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetUpdateInfoResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetUpdateInfoResponse copyWith(
          void Function(GetUpdateInfoResponse) updates) =>
      super.copyWith((message) => updates(message as GetUpdateInfoResponse))
          as GetUpdateInfoResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetUpdateInfoResponse create() => GetUpdateInfoResponse._();
  @$core.override
  GetUpdateInfoResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetUpdateInfoResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetUpdateInfoResponse>(create);
  static GetUpdateInfoResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $6.UpdateInfo get info => $_getN(0);
  @$pb.TagNumber(1)
  set info($6.UpdateInfo value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasInfo() => $_has(0);
  @$pb.TagNumber(1)
  void clearInfo() => $_clearField(1);
  @$pb.TagNumber(1)
  $6.UpdateInfo ensureInfo() => $_ensure(0);
}

class GetSupportInfoRequest extends $pb.GeneratedMessage {
  factory GetSupportInfoRequest() => create();

  GetSupportInfoRequest._();

  factory GetSupportInfoRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetSupportInfoRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetSupportInfoRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSupportInfoRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSupportInfoRequest copyWith(
          void Function(GetSupportInfoRequest) updates) =>
      super.copyWith((message) => updates(message as GetSupportInfoRequest))
          as GetSupportInfoRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetSupportInfoRequest create() => GetSupportInfoRequest._();
  @$core.override
  GetSupportInfoRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetSupportInfoRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetSupportInfoRequest>(create);
  static GetSupportInfoRequest? _defaultInstance;
}

class GetSupportInfoResponse extends $pb.GeneratedMessage {
  factory GetSupportInfoResponse({
    $6.SupportInfo? info,
  }) {
    final result = create();
    if (info != null) result.info = info;
    return result;
  }

  GetSupportInfoResponse._();

  factory GetSupportInfoResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetSupportInfoResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetSupportInfoResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$6.SupportInfo>(1, _omitFieldNames ? '' : 'info',
        subBuilder: $6.SupportInfo.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSupportInfoResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSupportInfoResponse copyWith(
          void Function(GetSupportInfoResponse) updates) =>
      super.copyWith((message) => updates(message as GetSupportInfoResponse))
          as GetSupportInfoResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetSupportInfoResponse create() => GetSupportInfoResponse._();
  @$core.override
  GetSupportInfoResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetSupportInfoResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetSupportInfoResponse>(create);
  static GetSupportInfoResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $6.SupportInfo get info => $_getN(0);
  @$pb.TagNumber(1)
  set info($6.SupportInfo value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasInfo() => $_has(0);
  @$pb.TagNumber(1)
  void clearInfo() => $_clearField(1);
  @$pb.TagNumber(1)
  $6.SupportInfo ensureInfo() => $_ensure(0);
}

enum WatchEventsResponse_Event {
  snapshot,
  statusChanged,
  invalidated,
  failure,
  sessionChanged,
  notSet
}

/// First event is always SnapshotEvent. Sequence starts at 1 per connection.
/// Invalidation means fetch the named domain again; no unordered delta merge.
class WatchEventsResponse extends $pb.GeneratedMessage {
  factory WatchEventsResponse({
    $fixnum.Int64? sequence,
    $4.SnapshotMetadata? metadata,
    SnapshotEvent? snapshot,
    $5.Status? statusChanged,
    DomainInvalidated? invalidated,
    $4.Failure? failure,
    $5.Session? sessionChanged,
  }) {
    final result = create();
    if (sequence != null) result.sequence = sequence;
    if (metadata != null) result.metadata = metadata;
    if (snapshot != null) result.snapshot = snapshot;
    if (statusChanged != null) result.statusChanged = statusChanged;
    if (invalidated != null) result.invalidated = invalidated;
    if (failure != null) result.failure = failure;
    if (sessionChanged != null) result.sessionChanged = sessionChanged;
    return result;
  }

  WatchEventsResponse._();

  factory WatchEventsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory WatchEventsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, WatchEventsResponse_Event>
      _WatchEventsResponse_EventByTag = {
    3: WatchEventsResponse_Event.snapshot,
    4: WatchEventsResponse_Event.statusChanged,
    5: WatchEventsResponse_Event.invalidated,
    7: WatchEventsResponse_Event.failure,
    8: WatchEventsResponse_Event.sessionChanged,
    0: WatchEventsResponse_Event.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'WatchEventsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..oo(0, [3, 4, 5, 7, 8])
    ..a<$fixnum.Int64>(
        1, _omitFieldNames ? '' : 'sequence', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..aOM<$4.SnapshotMetadata>(2, _omitFieldNames ? '' : 'metadata',
        subBuilder: $4.SnapshotMetadata.create)
    ..aOM<SnapshotEvent>(3, _omitFieldNames ? '' : 'snapshot',
        subBuilder: SnapshotEvent.create)
    ..aOM<$5.Status>(4, _omitFieldNames ? '' : 'statusChanged',
        subBuilder: $5.Status.create)
    ..aOM<DomainInvalidated>(5, _omitFieldNames ? '' : 'invalidated',
        subBuilder: DomainInvalidated.create)
    ..aOM<$4.Failure>(7, _omitFieldNames ? '' : 'failure',
        subBuilder: $4.Failure.create)
    ..aOM<$5.Session>(8, _omitFieldNames ? '' : 'sessionChanged',
        subBuilder: $5.Session.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchEventsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchEventsResponse copyWith(void Function(WatchEventsResponse) updates) =>
      super.copyWith((message) => updates(message as WatchEventsResponse))
          as WatchEventsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static WatchEventsResponse create() => WatchEventsResponse._();
  @$core.override
  WatchEventsResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static WatchEventsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<WatchEventsResponse>(create);
  static WatchEventsResponse? _defaultInstance;

  @$pb.TagNumber(3)
  @$pb.TagNumber(4)
  @$pb.TagNumber(5)
  @$pb.TagNumber(7)
  @$pb.TagNumber(8)
  WatchEventsResponse_Event whichEvent() =>
      _WatchEventsResponse_EventByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(3)
  @$pb.TagNumber(4)
  @$pb.TagNumber(5)
  @$pb.TagNumber(7)
  @$pb.TagNumber(8)
  void clearEvent() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(1)
  $fixnum.Int64 get sequence => $_getI64(0);
  @$pb.TagNumber(1)
  set sequence($fixnum.Int64 value) => $_setInt64(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSequence() => $_has(0);
  @$pb.TagNumber(1)
  void clearSequence() => $_clearField(1);

  @$pb.TagNumber(2)
  $4.SnapshotMetadata get metadata => $_getN(1);
  @$pb.TagNumber(2)
  set metadata($4.SnapshotMetadata value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasMetadata() => $_has(1);
  @$pb.TagNumber(2)
  void clearMetadata() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.SnapshotMetadata ensureMetadata() => $_ensure(1);

  @$pb.TagNumber(3)
  SnapshotEvent get snapshot => $_getN(2);
  @$pb.TagNumber(3)
  set snapshot(SnapshotEvent value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasSnapshot() => $_has(2);
  @$pb.TagNumber(3)
  void clearSnapshot() => $_clearField(3);
  @$pb.TagNumber(3)
  SnapshotEvent ensureSnapshot() => $_ensure(2);

  @$pb.TagNumber(4)
  $5.Status get statusChanged => $_getN(3);
  @$pb.TagNumber(4)
  set statusChanged($5.Status value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasStatusChanged() => $_has(3);
  @$pb.TagNumber(4)
  void clearStatusChanged() => $_clearField(4);
  @$pb.TagNumber(4)
  $5.Status ensureStatusChanged() => $_ensure(3);

  @$pb.TagNumber(5)
  DomainInvalidated get invalidated => $_getN(4);
  @$pb.TagNumber(5)
  set invalidated(DomainInvalidated value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasInvalidated() => $_has(4);
  @$pb.TagNumber(5)
  void clearInvalidated() => $_clearField(5);
  @$pb.TagNumber(5)
  DomainInvalidated ensureInvalidated() => $_ensure(4);

  @$pb.TagNumber(7)
  $4.Failure get failure => $_getN(5);
  @$pb.TagNumber(7)
  set failure($4.Failure value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasFailure() => $_has(5);
  @$pb.TagNumber(7)
  void clearFailure() => $_clearField(7);
  @$pb.TagNumber(7)
  $4.Failure ensureFailure() => $_ensure(5);

  @$pb.TagNumber(8)
  $5.Session get sessionChanged => $_getN(6);
  @$pb.TagNumber(8)
  set sessionChanged($5.Session value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasSessionChanged() => $_has(6);
  @$pb.TagNumber(8)
  void clearSessionChanged() => $_clearField(8);
  @$pb.TagNumber(8)
  $5.Session ensureSessionChanged() => $_ensure(6);
}

class SnapshotEvent extends $pb.GeneratedMessage {
  factory SnapshotEvent({
    $4.RuntimeInfo? runtime,
    $5.Status? status,
  }) {
    final result = create();
    if (runtime != null) result.runtime = runtime;
    if (status != null) result.status = status;
    return result;
  }

  SnapshotEvent._();

  factory SnapshotEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory SnapshotEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SnapshotEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.RuntimeInfo>(1, _omitFieldNames ? '' : 'runtime',
        subBuilder: $4.RuntimeInfo.create)
    ..aOM<$5.Status>(2, _omitFieldNames ? '' : 'status',
        subBuilder: $5.Status.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SnapshotEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SnapshotEvent copyWith(void Function(SnapshotEvent) updates) =>
      super.copyWith((message) => updates(message as SnapshotEvent))
          as SnapshotEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static SnapshotEvent create() => SnapshotEvent._();
  @$core.override
  SnapshotEvent createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static SnapshotEvent getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SnapshotEvent>(create);
  static SnapshotEvent? _defaultInstance;

  @$pb.TagNumber(1)
  $4.RuntimeInfo get runtime => $_getN(0);
  @$pb.TagNumber(1)
  set runtime($4.RuntimeInfo value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasRuntime() => $_has(0);
  @$pb.TagNumber(1)
  void clearRuntime() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.RuntimeInfo ensureRuntime() => $_ensure(0);

  @$pb.TagNumber(2)
  $5.Status get status => $_getN(1);
  @$pb.TagNumber(2)
  set status($5.Status value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasStatus() => $_has(1);
  @$pb.TagNumber(2)
  void clearStatus() => $_clearField(2);
  @$pb.TagNumber(2)
  $5.Status ensureStatus() => $_ensure(1);
}

class DomainInvalidated extends $pb.GeneratedMessage {
  factory DomainInvalidated({
    Domain? domain,
    $core.String? profileId,
  }) {
    final result = create();
    if (domain != null) result.domain = domain;
    if (profileId != null) result.profileId = profileId;
    return result;
  }

  DomainInvalidated._();

  factory DomainInvalidated.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory DomainInvalidated.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DomainInvalidated',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aE<Domain>(1, _omitFieldNames ? '' : 'domain', enumValues: Domain.values)
    ..aOS(2, _omitFieldNames ? '' : 'profileId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DomainInvalidated clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DomainInvalidated copyWith(void Function(DomainInvalidated) updates) =>
      super.copyWith((message) => updates(message as DomainInvalidated))
          as DomainInvalidated;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static DomainInvalidated create() => DomainInvalidated._();
  @$core.override
  DomainInvalidated createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static DomainInvalidated getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DomainInvalidated>(create);
  static DomainInvalidated? _defaultInstance;

  @$pb.TagNumber(1)
  Domain get domain => $_getN(0);
  @$pb.TagNumber(1)
  set domain(Domain value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDomain() => $_has(0);
  @$pb.TagNumber(1)
  void clearDomain() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get profileId => $_getSZ(1);
  @$pb.TagNumber(2)
  set profileId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasProfileId() => $_has(1);
  @$pb.TagNumber(2)
  void clearProfileId() => $_clearField(2);
}

/// A stable registration in the active profile's selected Account/Network.
/// Hostname is display only; the owner reauthorizes every command and query.
class NodeRevocationTarget extends $pb.GeneratedMessage {
  factory NodeRevocationTarget({
    $core.String? accountId,
    $core.String? networkId,
    $core.String? nodeId,
    $core.String? hostname,
    $core.String? assignedIp,
    $core.String? status,
    $fixnum.Int64? networkRevision,
  }) {
    final result = create();
    if (accountId != null) result.accountId = accountId;
    if (networkId != null) result.networkId = networkId;
    if (nodeId != null) result.nodeId = nodeId;
    if (hostname != null) result.hostname = hostname;
    if (assignedIp != null) result.assignedIp = assignedIp;
    if (status != null) result.status = status;
    if (networkRevision != null) result.networkRevision = networkRevision;
    return result;
  }

  NodeRevocationTarget._();

  factory NodeRevocationTarget.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory NodeRevocationTarget.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'NodeRevocationTarget',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'accountId')
    ..aOS(2, _omitFieldNames ? '' : 'networkId')
    ..aOS(3, _omitFieldNames ? '' : 'nodeId')
    ..aOS(4, _omitFieldNames ? '' : 'hostname')
    ..aOS(5, _omitFieldNames ? '' : 'assignedIp')
    ..aOS(6, _omitFieldNames ? '' : 'status')
    ..a<$fixnum.Int64>(
        7, _omitFieldNames ? '' : 'networkRevision', $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  NodeRevocationTarget clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  NodeRevocationTarget copyWith(void Function(NodeRevocationTarget) updates) =>
      super.copyWith((message) => updates(message as NodeRevocationTarget))
          as NodeRevocationTarget;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static NodeRevocationTarget create() => NodeRevocationTarget._();
  @$core.override
  NodeRevocationTarget createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static NodeRevocationTarget getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<NodeRevocationTarget>(create);
  static NodeRevocationTarget? _defaultInstance;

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
  $core.String get hostname => $_getSZ(3);
  @$pb.TagNumber(4)
  set hostname($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasHostname() => $_has(3);
  @$pb.TagNumber(4)
  void clearHostname() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get assignedIp => $_getSZ(4);
  @$pb.TagNumber(5)
  set assignedIp($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasAssignedIp() => $_has(4);
  @$pb.TagNumber(5)
  void clearAssignedIp() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get status => $_getSZ(5);
  @$pb.TagNumber(6)
  set status($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasStatus() => $_has(5);
  @$pb.TagNumber(6)
  void clearStatus() => $_clearField(6);

  @$pb.TagNumber(7)
  $fixnum.Int64 get networkRevision => $_getI64(6);
  @$pb.TagNumber(7)
  set networkRevision($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasNetworkRevision() => $_has(6);
  @$pb.TagNumber(7)
  void clearNetworkRevision() => $_clearField(7);
}

/// Accepted is an authoritative receipt, never proof of stopped traffic or local
/// cleanup. No traffic-evidence provider is part of the 006 MVP. Expiry of
/// enforce_by, a map revision or an ACK cannot promote accepted to confirmed.
class NodeRevocationResult extends $pb.GeneratedMessage {
  factory NodeRevocationResult({
    $core.String? profileId,
    NodeRevocationTarget? target,
    $core.String? commandId,
    NodeRevocationPhase? phase,
    $7.Timestamp? acceptedAt,
    $7.Timestamp? enforceBy,
    $fixnum.Int64? committedNetworkRevision,
  }) {
    final result = create();
    if (profileId != null) result.profileId = profileId;
    if (target != null) result.target = target;
    if (commandId != null) result.commandId = commandId;
    if (phase != null) result.phase = phase;
    if (acceptedAt != null) result.acceptedAt = acceptedAt;
    if (enforceBy != null) result.enforceBy = enforceBy;
    if (committedNetworkRevision != null)
      result.committedNetworkRevision = committedNetworkRevision;
    return result;
  }

  NodeRevocationResult._();

  factory NodeRevocationResult.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory NodeRevocationResult.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'NodeRevocationResult',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'profileId')
    ..aOM<NodeRevocationTarget>(2, _omitFieldNames ? '' : 'target',
        subBuilder: NodeRevocationTarget.create)
    ..aOS(3, _omitFieldNames ? '' : 'commandId')
    ..aE<NodeRevocationPhase>(4, _omitFieldNames ? '' : 'phase',
        enumValues: NodeRevocationPhase.values)
    ..aOM<$7.Timestamp>(5, _omitFieldNames ? '' : 'acceptedAt',
        subBuilder: $7.Timestamp.create)
    ..aOM<$7.Timestamp>(6, _omitFieldNames ? '' : 'enforceBy',
        subBuilder: $7.Timestamp.create)
    ..a<$fixnum.Int64>(7, _omitFieldNames ? '' : 'committedNetworkRevision',
        $pb.PbFieldType.OU6,
        defaultOrMaker: $fixnum.Int64.ZERO)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  NodeRevocationResult clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  NodeRevocationResult copyWith(void Function(NodeRevocationResult) updates) =>
      super.copyWith((message) => updates(message as NodeRevocationResult))
          as NodeRevocationResult;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static NodeRevocationResult create() => NodeRevocationResult._();
  @$core.override
  NodeRevocationResult createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static NodeRevocationResult getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<NodeRevocationResult>(create);
  static NodeRevocationResult? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get profileId => $_getSZ(0);
  @$pb.TagNumber(1)
  set profileId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasProfileId() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfileId() => $_clearField(1);

  @$pb.TagNumber(2)
  NodeRevocationTarget get target => $_getN(1);
  @$pb.TagNumber(2)
  set target(NodeRevocationTarget value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasTarget() => $_has(1);
  @$pb.TagNumber(2)
  void clearTarget() => $_clearField(2);
  @$pb.TagNumber(2)
  NodeRevocationTarget ensureTarget() => $_ensure(1);

  @$pb.TagNumber(3)
  $core.String get commandId => $_getSZ(2);
  @$pb.TagNumber(3)
  set commandId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasCommandId() => $_has(2);
  @$pb.TagNumber(3)
  void clearCommandId() => $_clearField(3);

  @$pb.TagNumber(4)
  NodeRevocationPhase get phase => $_getN(3);
  @$pb.TagNumber(4)
  set phase(NodeRevocationPhase value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasPhase() => $_has(3);
  @$pb.TagNumber(4)
  void clearPhase() => $_clearField(4);

  @$pb.TagNumber(5)
  $7.Timestamp get acceptedAt => $_getN(4);
  @$pb.TagNumber(5)
  set acceptedAt($7.Timestamp value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasAcceptedAt() => $_has(4);
  @$pb.TagNumber(5)
  void clearAcceptedAt() => $_clearField(5);
  @$pb.TagNumber(5)
  $7.Timestamp ensureAcceptedAt() => $_ensure(4);

  @$pb.TagNumber(6)
  $7.Timestamp get enforceBy => $_getN(5);
  @$pb.TagNumber(6)
  set enforceBy($7.Timestamp value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasEnforceBy() => $_has(5);
  @$pb.TagNumber(6)
  void clearEnforceBy() => $_clearField(6);
  @$pb.TagNumber(6)
  $7.Timestamp ensureEnforceBy() => $_ensure(5);

  @$pb.TagNumber(7)
  $fixnum.Int64 get committedNetworkRevision => $_getI64(6);
  @$pb.TagNumber(7)
  set committedNetworkRevision($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasCommittedNetworkRevision() => $_has(6);
  @$pb.TagNumber(7)
  void clearCommittedNetworkRevision() => $_clearField(7);
}

class ListNodeRevocationTargetsRequest extends $pb.GeneratedMessage {
  factory ListNodeRevocationTargetsRequest({
    $4.ProfileRef? profile,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    return result;
  }

  ListNodeRevocationTargetsRequest._();

  factory ListNodeRevocationTargetsRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListNodeRevocationTargetsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListNodeRevocationTargetsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListNodeRevocationTargetsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListNodeRevocationTargetsRequest copyWith(
          void Function(ListNodeRevocationTargetsRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ListNodeRevocationTargetsRequest))
          as ListNodeRevocationTargetsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListNodeRevocationTargetsRequest create() =>
      ListNodeRevocationTargetsRequest._();
  @$core.override
  ListNodeRevocationTargetsRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListNodeRevocationTargetsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListNodeRevocationTargetsRequest>(
          create);
  static ListNodeRevocationTargetsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.ProfileRef get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile($4.ProfileRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ProfileRef ensureProfile() => $_ensure(0);
}

class ListNodeRevocationTargetsResponse extends $pb.GeneratedMessage {
  factory ListNodeRevocationTargetsResponse({
    $core.Iterable<NodeRevocationTarget>? targets,
    $4.SnapshotMetadata? metadata,
  }) {
    final result = create();
    if (targets != null) result.targets.addAll(targets);
    if (metadata != null) result.metadata = metadata;
    return result;
  }

  ListNodeRevocationTargetsResponse._();

  factory ListNodeRevocationTargetsResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory ListNodeRevocationTargetsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListNodeRevocationTargetsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..pPM<NodeRevocationTarget>(1, _omitFieldNames ? '' : 'targets',
        subBuilder: NodeRevocationTarget.create)
    ..aOM<$4.SnapshotMetadata>(2, _omitFieldNames ? '' : 'metadata',
        subBuilder: $4.SnapshotMetadata.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListNodeRevocationTargetsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListNodeRevocationTargetsResponse copyWith(
          void Function(ListNodeRevocationTargetsResponse) updates) =>
      super.copyWith((message) =>
              updates(message as ListNodeRevocationTargetsResponse))
          as ListNodeRevocationTargetsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static ListNodeRevocationTargetsResponse create() =>
      ListNodeRevocationTargetsResponse._();
  @$core.override
  ListNodeRevocationTargetsResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static ListNodeRevocationTargetsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListNodeRevocationTargetsResponse>(
          create);
  static ListNodeRevocationTargetsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<NodeRevocationTarget> get targets => $_getList(0);

  @$pb.TagNumber(2)
  $4.SnapshotMetadata get metadata => $_getN(1);
  @$pb.TagNumber(2)
  set metadata($4.SnapshotMetadata value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasMetadata() => $_has(1);
  @$pb.TagNumber(2)
  void clearMetadata() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.SnapshotMetadata ensureMetadata() => $_ensure(1);
}

class RevokeNodeAccessRequest extends $pb.GeneratedMessage {
  factory RevokeNodeAccessRequest({
    $4.MutationContext? mutation,
    $4.ProfileRef? profile,
    NodeRevocationTarget? target,
    $core.String? commandId,
  }) {
    final result = create();
    if (mutation != null) result.mutation = mutation;
    if (profile != null) result.profile = profile;
    if (target != null) result.target = target;
    if (commandId != null) result.commandId = commandId;
    return result;
  }

  RevokeNodeAccessRequest._();

  factory RevokeNodeAccessRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory RevokeNodeAccessRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RevokeNodeAccessRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.MutationContext>(1, _omitFieldNames ? '' : 'mutation',
        subBuilder: $4.MutationContext.create)
    ..aOM<$4.ProfileRef>(2, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aOM<NodeRevocationTarget>(3, _omitFieldNames ? '' : 'target',
        subBuilder: NodeRevocationTarget.create)
    ..aOS(4, _omitFieldNames ? '' : 'commandId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeNodeAccessRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeNodeAccessRequest copyWith(
          void Function(RevokeNodeAccessRequest) updates) =>
      super.copyWith((message) => updates(message as RevokeNodeAccessRequest))
          as RevokeNodeAccessRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static RevokeNodeAccessRequest create() => RevokeNodeAccessRequest._();
  @$core.override
  RevokeNodeAccessRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static RevokeNodeAccessRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RevokeNodeAccessRequest>(create);
  static RevokeNodeAccessRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.MutationContext get mutation => $_getN(0);
  @$pb.TagNumber(1)
  set mutation($4.MutationContext value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMutation() => $_has(0);
  @$pb.TagNumber(1)
  void clearMutation() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.MutationContext ensureMutation() => $_ensure(0);

  @$pb.TagNumber(2)
  $4.ProfileRef get profile => $_getN(1);
  @$pb.TagNumber(2)
  set profile($4.ProfileRef value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProfile() => $_has(1);
  @$pb.TagNumber(2)
  void clearProfile() => $_clearField(2);
  @$pb.TagNumber(2)
  $4.ProfileRef ensureProfile() => $_ensure(1);

  @$pb.TagNumber(3)
  NodeRevocationTarget get target => $_getN(2);
  @$pb.TagNumber(3)
  set target(NodeRevocationTarget value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasTarget() => $_has(2);
  @$pb.TagNumber(3)
  void clearTarget() => $_clearField(3);
  @$pb.TagNumber(3)
  NodeRevocationTarget ensureTarget() => $_ensure(2);

  /// Canonical UUID persisted by UI before first dispatch. Changed input with
  /// the same command_id conflicts; timeout must not mint a new command.
  @$pb.TagNumber(4)
  $core.String get commandId => $_getSZ(3);
  @$pb.TagNumber(4)
  set commandId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasCommandId() => $_has(3);
  @$pb.TagNumber(4)
  void clearCommandId() => $_clearField(4);
}

class RevokeNodeAccessResponse extends $pb.GeneratedMessage {
  factory RevokeNodeAccessResponse({
    NodeRevocationResult? result,
  }) {
    final result$ = create();
    if (result != null) result$.result = result;
    return result$;
  }

  RevokeNodeAccessResponse._();

  factory RevokeNodeAccessResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory RevokeNodeAccessResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RevokeNodeAccessResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<NodeRevocationResult>(1, _omitFieldNames ? '' : 'result',
        subBuilder: NodeRevocationResult.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeNodeAccessResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeNodeAccessResponse copyWith(
          void Function(RevokeNodeAccessResponse) updates) =>
      super.copyWith((message) => updates(message as RevokeNodeAccessResponse))
          as RevokeNodeAccessResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static RevokeNodeAccessResponse create() => RevokeNodeAccessResponse._();
  @$core.override
  RevokeNodeAccessResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static RevokeNodeAccessResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RevokeNodeAccessResponse>(create);
  static RevokeNodeAccessResponse? _defaultInstance;

  @$pb.TagNumber(1)
  NodeRevocationResult get result => $_getN(0);
  @$pb.TagNumber(1)
  set result(NodeRevocationResult value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasResult() => $_has(0);
  @$pb.TagNumber(1)
  void clearResult() => $_clearField(1);
  @$pb.TagNumber(1)
  NodeRevocationResult ensureResult() => $_ensure(0);
}

class GetNodeRevocationRequest extends $pb.GeneratedMessage {
  factory GetNodeRevocationRequest({
    $4.ProfileRef? profile,
    $core.String? commandId,
  }) {
    final result = create();
    if (profile != null) result.profile = profile;
    if (commandId != null) result.commandId = commandId;
    return result;
  }

  GetNodeRevocationRequest._();

  factory GetNodeRevocationRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetNodeRevocationRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetNodeRevocationRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<$4.ProfileRef>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: $4.ProfileRef.create)
    ..aOS(2, _omitFieldNames ? '' : 'commandId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetNodeRevocationRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetNodeRevocationRequest copyWith(
          void Function(GetNodeRevocationRequest) updates) =>
      super.copyWith((message) => updates(message as GetNodeRevocationRequest))
          as GetNodeRevocationRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetNodeRevocationRequest create() => GetNodeRevocationRequest._();
  @$core.override
  GetNodeRevocationRequest createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetNodeRevocationRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetNodeRevocationRequest>(create);
  static GetNodeRevocationRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $4.ProfileRef get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile($4.ProfileRef value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  $4.ProfileRef ensureProfile() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.String get commandId => $_getSZ(1);
  @$pb.TagNumber(2)
  set commandId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCommandId() => $_has(1);
  @$pb.TagNumber(2)
  void clearCommandId() => $_clearField(2);
}

class GetNodeRevocationResponse extends $pb.GeneratedMessage {
  factory GetNodeRevocationResponse({
    NodeRevocationResult? result,
  }) {
    final result$ = create();
    if (result != null) result$.result = result;
    return result$;
  }

  GetNodeRevocationResponse._();

  factory GetNodeRevocationResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory GetNodeRevocationResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetNodeRevocationResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOM<NodeRevocationResult>(1, _omitFieldNames ? '' : 'result',
        subBuilder: NodeRevocationResult.create)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetNodeRevocationResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetNodeRevocationResponse copyWith(
          void Function(GetNodeRevocationResponse) updates) =>
      super.copyWith((message) => updates(message as GetNodeRevocationResponse))
          as GetNodeRevocationResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static GetNodeRevocationResponse create() => GetNodeRevocationResponse._();
  @$core.override
  GetNodeRevocationResponse createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static GetNodeRevocationResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetNodeRevocationResponse>(create);
  static GetNodeRevocationResponse? _defaultInstance;

  @$pb.TagNumber(1)
  NodeRevocationResult get result => $_getN(0);
  @$pb.TagNumber(1)
  set result(NodeRevocationResult value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasResult() => $_has(0);
  @$pb.TagNumber(1)
  void clearResult() => $_clearField(1);
  @$pb.TagNumber(1)
  NodeRevocationResult ensureResult() => $_ensure(0);
}

/// Write-only local input. The daemon signs the target and the key binding with
/// the device identity. Status, events, attempts and errors must omit the key.
class JoinTokenEnrollment extends $pb.GeneratedMessage {
  factory JoinTokenEnrollment({
    $core.String? accountId,
    $core.String? networkId,
    $core.String? joinToken,
  }) {
    final result = create();
    if (accountId != null) result.accountId = accountId;
    if (networkId != null) result.networkId = networkId;
    if (joinToken != null) result.joinToken = joinToken;
    return result;
  }

  JoinTokenEnrollment._();

  factory JoinTokenEnrollment.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromBuffer(data, registry);
  factory JoinTokenEnrollment.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      create()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'JoinTokenEnrollment',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'client.v0'),
      createEmptyInstance: create)
    ..aOS(1, _omitFieldNames ? '' : 'accountId')
    ..aOS(2, _omitFieldNames ? '' : 'networkId')
    ..aOS(3, _omitFieldNames ? '' : 'joinToken')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  JoinTokenEnrollment clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  JoinTokenEnrollment copyWith(void Function(JoinTokenEnrollment) updates) =>
      super.copyWith((message) => updates(message as JoinTokenEnrollment))
          as JoinTokenEnrollment;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  static JoinTokenEnrollment create() => JoinTokenEnrollment._();
  @$core.override
  JoinTokenEnrollment createEmptyInstance() => create();
  @$core.pragma('dart2js:noInline')
  static JoinTokenEnrollment getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<JoinTokenEnrollment>(create);
  static JoinTokenEnrollment? _defaultInstance;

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
  $core.String get joinToken => $_getSZ(2);
  @$pb.TagNumber(3)
  set joinToken($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasJoinToken() => $_has(2);
  @$pb.TagNumber(3)
  void clearJoinToken() => $_clearField(3);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');

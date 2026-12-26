// This is a generated file - do not edit.
//
// Generated from client/v0/service.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:async' as $async;
import 'dart:core' as $core;

import 'package:grpc/service_api.dart' as $grpc;
import 'package:protobuf/protobuf.dart' as $pb;

import 'dashboard.pb.dart' as $2;
import 'files.pb.dart' as $0;
import 'service.pb.dart' as $1;

export 'service.pb.dart';

@$pb.GrpcServiceName('client.v0.ClientService')
class ClientServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  ClientServiceClient(super.channel, {super.options, super.interceptors});

  /// File operations are always bound to the local OS owner and current profile.
  $grpc.ResponseFuture<$0.StartFileTransferResponse> startFileTransfer(
    $0.StartFileTransferRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$startFileTransfer, request, options: options);
  }

  $grpc.ResponseFuture<$0.AcceptFileTransferResponse> acceptFileTransfer(
    $0.AcceptFileTransferRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$acceptFileTransfer, request, options: options);
  }

  $grpc.ResponseFuture<$0.GetFileTransferResponse> getFileTransfer(
    $0.GetFileTransferRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getFileTransfer, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListFileTransfersResponse> listFileTransfers(
    $0.ListFileTransfersRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listFileTransfers, request, options: options);
  }

  $grpc.ResponseFuture<$0.CancelFileTransferResponse> cancelFileTransfer(
    $0.CancelFileTransferRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$cancelFileTransfer, request, options: options);
  }

  $grpc.ResponseFuture<$0.SetSharedFolderGrantResponse> setSharedFolderGrant(
    $0.SetSharedFolderGrantRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$setSharedFolderGrant, request, options: options);
  }

  $grpc.ResponseFuture<$0.RevokeSharedFolderGrantResponse>
      revokeSharedFolderGrant(
    $0.RevokeSharedFolderGrantRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$revokeSharedFolderGrant, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.ListSharedFolderGrantsResponse>
      listSharedFolderGrants(
    $0.ListSharedFolderGrantsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listSharedFolderGrants, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.ListSharedFolderEntriesResponse>
      listSharedFolderEntries(
    $0.ListSharedFolderEntriesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listSharedFolderEntries, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.StartSharedFileOperationResponse>
      startSharedFileOperation(
    $0.StartSharedFileOperationRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$startSharedFileOperation, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.GetSharedFileResultResponse> getSharedFileResult(
    $0.GetSharedFileResultRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getSharedFileResult, request, options: options);
  }

  /// 006: native human session, active profile Network; listing is not a grant.
  $grpc.ResponseFuture<$1.ListNodeRevocationTargetsResponse>
      listNodeRevocationTargets(
    $1.ListNodeRevocationTargetsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listNodeRevocationTargets, request,
        options: options);
  }

  /// Persist the caller's command/target before dispatch. Exact replay keeps both.
  $grpc.ResponseFuture<$1.RevokeNodeAccessResponse> revokeNodeAccess(
    $1.RevokeNodeAccessRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$revokeNodeAccess, request, options: options);
  }

  /// Query the original caller-bound command, including after timeout/reopen.
  $grpc.ResponseFuture<$1.GetNodeRevocationResponse> getNodeRevocation(
    $1.GetNodeRevocationRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getNodeRevocation, request, options: options);
  }

  /// UF-04, UF-20, UF-22, UF-23: installed identity and caller-filtered capabilities.
  $grpc.ResponseFuture<$1.GetRuntimeInfoResponse> getRuntimeInfo(
    $1.GetRuntimeInfoRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getRuntimeInfo, request, options: options);
  }

  /// UF-04, UF-09: authoritative active-context snapshot.
  $grpc.ResponseFuture<$1.GetStatusResponse> getStatus(
    $1.GetStatusRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getStatus, request, options: options);
  }

  /// UF-04, UF-09, UF-15: snapshot first, then typed changes; no replay cursor.
  $grpc.ResponseStream<$1.WatchEventsResponse> watchEvents(
    $1.WatchEventsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createStreamingCall(
        _$watchEvents, $async.Stream.fromIterable([request]),
        options: options);
  }

  /// UF-03: initial unowned installation uses the ownership-claim exception.
  $grpc.ResponseFuture<$1.EnrollResponse> enroll(
    $1.EnrollRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$enroll, request, options: options);
  }

  /// 003: caller-bound persisted attempt; read by exactly one public selector.
  $grpc.ResponseFuture<$1.GetEnrollmentAttemptResponse> getEnrollmentAttempt(
    $1.GetEnrollmentAttemptRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getEnrollmentAttempt, request, options: options);
  }

  /// Only native-session-authorized Account/Network targets; listing is not a grant.
  $grpc.ResponseFuture<$1.ListEnrollmentTargetsResponse> listEnrollmentTargets(
    $1.ListEnrollmentTargetsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listEnrollmentTargets, request, options: options);
  }

  /// Reauthorize selected Account/Network before registration; no caller role field.
  $grpc.ResponseFuture<$1.SelectEnrollmentTargetResponse>
      selectEnrollmentTarget(
    $1.SelectEnrollmentTargetRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$selectEnrollmentTarget, request,
        options: options);
  }

  /// Stops waiting, not remote Node revocation; committed result wins a race.
  $grpc.ResponseFuture<$1.CancelEnrollmentAttemptResponse>
      cancelEnrollmentAttempt(
    $1.CancelEnrollmentAttemptRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$cancelEnrollmentAttempt, request,
        options: options);
  }

  /// UF-05: persist connected intent, then reconcile runtime.
  $grpc.ResponseFuture<$1.ConnectResponse> connect(
    $1.ConnectRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$connect, request, options: options);
  }

  /// UF-05: persist disconnected intent; retain registration.
  $grpc.ResponseFuture<$1.DisconnectResponse> disconnect(
    $1.DisconnectRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$disconnect, request, options: options);
  }

  /// UF-10: review announced and trusted identity for a profile.
  $grpc.ResponseFuture<$1.GetServerIdentityResponse> getServerIdentity(
    $1.GetServerIdentityRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getServerIdentity, request, options: options);
  }

  /// UF-10: fixed-purpose privileged trust, matching the current announcement.
  $grpc.ResponseFuture<$1.TrustServerIdentityResponse> trustServerIdentity(
    $1.TrustServerIdentityRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$trustServerIdentity, request, options: options);
  }

  /// UF-12: remote confirmation is required before deleting local registration.
  $grpc.ResponseFuture<$1.LogoutResponse> logout(
    $1.LogoutRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$logout, request, options: options);
  }

  /// UF-12: explicit local-only cleanup; never claims remote revocation.
  $grpc.ResponseFuture<$1.ForgetLocalEnrollmentResponse> forgetLocalEnrollment(
    $1.ForgetLocalEnrollmentRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$forgetLocalEnrollment, request, options: options);
  }

  /// UF-07: only already granted networks for this profile.
  $grpc.ResponseFuture<$1.ListNetworksResponse> listNetworks(
    $1.ListNetworksRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listNetworks, request, options: options);
  }

  /// UF-07: select an enrolled network by stable ID.
  $grpc.ResponseFuture<$1.SelectNetworkResponse> selectNetwork(
    $1.SelectNetworkRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$selectNetwork, request, options: options);
  }

  /// UF-06, UF-19: filtered peer search and path inspection.
  $grpc.ResponseFuture<$1.ListPeersResponse> listPeers(
    $1.ListPeersRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listPeers, request, options: options);
  }

  /// UF-11: bounded producer-redacted snapshot.
  $grpc.ResponseFuture<$1.GetDiagnosticsResponse> getDiagnostics(
    $1.GetDiagnosticsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getDiagnostics, request, options: options);
  }

  /// UF-11: local-only redacted archive, no upload or packet capture.
  $grpc.ResponseFuture<$1.CreateDiagnosticsBundleResponse>
      createDiagnosticsBundle(
    $1.CreateDiagnosticsBundleRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$createDiagnosticsBundle, request,
        options: options);
  }

  /// UF-11: caller-bound handle; bounded chunks, no filesystem path input.
  $grpc.ResponseFuture<$1.ReadDiagnosticsBundleResponse> readDiagnosticsBundle(
    $1.ReadDiagnosticsBundleRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$readDiagnosticsBundle, request, options: options);
  }

  /// UF-11: bounded redacted log entries.
  $grpc.ResponseFuture<$1.ListRecentLogsResponse> listRecentLogs(
    $1.ListRecentLogsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listRecentLogs, request, options: options);
  }

  /// UF-16: local owner profiles, one active at most.
  $grpc.ResponseFuture<$1.ListProfilesResponse> listProfiles(
    $1.ListProfilesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listProfiles, request, options: options);
  }

  /// UF-16: create empty context; enrollment is a separate explicit action.
  $grpc.ResponseFuture<$1.CreateProfileResponse> createProfile(
    $1.CreateProfileRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$createProfile, request, options: options);
  }

  /// UF-16: atomic context switch, report actual connection interruption.
  $grpc.ResponseFuture<$1.SelectProfileResponse> selectProfile(
    $1.SelectProfileRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$selectProfile, request, options: options);
  }

  /// UF-16: change display name only; identity and origin are immutable.
  $grpc.ResponseFuture<$1.RenameProfileResponse> renameProfile(
    $1.RenameProfileRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$renameProfile, request, options: options);
  }

  /// UF-16: only inactive profiles with no remaining registration/session.
  $grpc.ResponseFuture<$1.RemoveProfileResponse> removeProfile(
    $1.RemoveProfileRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$removeProfile, request, options: options);
  }

  /// UF-17: expiry, warning deadline and renewal availability.
  $grpc.ResponseFuture<$1.GetSessionResponse> getSession(
    $1.GetSessionRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getSession, request, options: options);
  }

  /// Explicit native reauthentication of the original registered user.
  /// Identity migration and recovery of a former registration are not supported.
  /// Never Enroll/Connect. Persist UUID and purpose before dispatch; an exact
  /// retry keeps one attempt, while a changed purpose conflicts.
  $grpc.ResponseFuture<$1.StartSessionLoginResponse> startSessionLogin(
    $1.StartSessionLoginRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$startSessionLogin, request, options: options);
  }

  /// Pure owner snapshot: no claim, mutation, remote I/O or worker wake.
  $grpc.ResponseFuture<$1.GetSessionLoginResponse> getSessionLogin(
    $1.GetSessionLoginRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getSessionLogin, request, options: options);
  }

  /// UF-08: list authorized consumer-side egress choices.
  $grpc.ResponseFuture<$1.ListExitNodesResponse> listExitNodes(
    $1.ListExitNodesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listExitNodes, request, options: options);
  }

  /// UF-08: requested/effective selection, LAN policy and apply outcome.
  $grpc.ResponseFuture<$1.GetExitNodeResponse> getExitNode(
    $1.GetExitNodeRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getExitNode, request, options: options);
  }

  /// UF-08: only an authorized catalog ID; never arbitrary routes.
  $grpc.ResponseFuture<$1.SelectExitNodeResponse> selectExitNode(
    $1.SelectExitNodeRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$selectExitNode, request, options: options);
  }

  /// UF-08: explicit removal of consumer-side egress selection.
  $grpc.ResponseFuture<$1.ClearExitNodeResponse> clearExitNode(
    $1.ClearExitNodeRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$clearExitNode, request, options: options);
  }

  /// UF-18, UF-21: effective values, user overrides and locks.
  $grpc.ResponseFuture<$1.GetPreferencesResponse> getPreferences(
    $1.GetPreferencesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getPreferences, request, options: options);
  }

  /// UF-18, UF-21: nonempty typed patch, all-or-nothing validation.
  $grpc.ResponseFuture<$1.SetPreferencesResponse> setPreferences(
    $1.SetPreferencesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$setPreferences, request, options: options);
  }

  /// UF-18, UF-21: remove named user overrides; managed values remain.
  $grpc.ResponseFuture<$1.ResetPreferencesResponse> resetPreferences(
    $1.ResetPreferencesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$resetPreferences, request, options: options);
  }

  /// UF-20: read-only effective runtime policy and next-action owner.
  $grpc.ResponseFuture<$1.ListManagedSettingsResponse> listManagedSettings(
    $1.ListManagedSettingsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listManagedSettings, request, options: options);
  }

  /// UF-19: granted catalog, availability, overlaps and local selection.
  $grpc.ResponseFuture<$1.ListResourcesResponse> listResources(
    $1.ListResourcesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listResources, request, options: options);
  }

  /// UF-19: local subset selection cannot expand backend authorization.
  $grpc.ResponseFuture<$1.SetResourceEnabledResponse> setResourceEnabled(
    $1.SetResourceEnabledRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$setResourceEnabled, request, options: options);
  }

  /// UF-21: explicit graceful UI quit only; OS lifecycle comes from runtime adapters.
  $grpc.ResponseFuture<$1.NotifyLifecycleResponse> notifyLifecycle(
    $1.NotifyLifecycleRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$notifyLifecycle, request, options: options);
  }

  /// UF-22: verified distribution projection and installed-pair compatibility.
  $grpc.ResponseFuture<$1.GetUpdateInfoResponse> getUpdateInfo(
    $1.GetUpdateInfoRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getUpdateInfo, request, options: options);
  }

  /// UF-23: validated product links and offline-help key.
  $grpc.ResponseFuture<$1.GetSupportInfoResponse> getSupportInfo(
    $1.GetSupportInfoRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getSupportInfo, request, options: options);
  }

  /// 016: OS owner and an existing native user session. No tunnel changes.
  $grpc.ResponseFuture<$2.ListDashboardSpacesResponse> listDashboardSpaces(
    $2.ListDashboardSpacesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listDashboardSpaces, request, options: options);
  }

  $grpc.ResponseFuture<$2.GetDashboardBoardResponse> getDashboardBoard(
    $2.GetDashboardBoardRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getDashboardBoard, request, options: options);
  }

  /// Server authorizes this Account and applies a single revision-bound replace.
  $grpc.ResponseFuture<$2.ReplaceDashboardBoardResponse> replaceDashboardBoard(
    $2.ReplaceDashboardBoardRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$replaceDashboardBoard, request, options: options);
  }

  // method descriptors

  static final _$startFileTransfer = $grpc.ClientMethod<
          $0.StartFileTransferRequest, $0.StartFileTransferResponse>(
      '/client.v0.ClientService/StartFileTransfer',
      ($0.StartFileTransferRequest value) => value.writeToBuffer(),
      $0.StartFileTransferResponse.fromBuffer);
  static final _$acceptFileTransfer = $grpc.ClientMethod<
          $0.AcceptFileTransferRequest, $0.AcceptFileTransferResponse>(
      '/client.v0.ClientService/AcceptFileTransfer',
      ($0.AcceptFileTransferRequest value) => value.writeToBuffer(),
      $0.AcceptFileTransferResponse.fromBuffer);
  static final _$getFileTransfer =
      $grpc.ClientMethod<$0.GetFileTransferRequest, $0.GetFileTransferResponse>(
          '/client.v0.ClientService/GetFileTransfer',
          ($0.GetFileTransferRequest value) => value.writeToBuffer(),
          $0.GetFileTransferResponse.fromBuffer);
  static final _$listFileTransfers = $grpc.ClientMethod<
          $0.ListFileTransfersRequest, $0.ListFileTransfersResponse>(
      '/client.v0.ClientService/ListFileTransfers',
      ($0.ListFileTransfersRequest value) => value.writeToBuffer(),
      $0.ListFileTransfersResponse.fromBuffer);
  static final _$cancelFileTransfer = $grpc.ClientMethod<
          $0.CancelFileTransferRequest, $0.CancelFileTransferResponse>(
      '/client.v0.ClientService/CancelFileTransfer',
      ($0.CancelFileTransferRequest value) => value.writeToBuffer(),
      $0.CancelFileTransferResponse.fromBuffer);
  static final _$setSharedFolderGrant = $grpc.ClientMethod<
          $0.SetSharedFolderGrantRequest, $0.SetSharedFolderGrantResponse>(
      '/client.v0.ClientService/SetSharedFolderGrant',
      ($0.SetSharedFolderGrantRequest value) => value.writeToBuffer(),
      $0.SetSharedFolderGrantResponse.fromBuffer);
  static final _$revokeSharedFolderGrant = $grpc.ClientMethod<
          $0.RevokeSharedFolderGrantRequest,
          $0.RevokeSharedFolderGrantResponse>(
      '/client.v0.ClientService/RevokeSharedFolderGrant',
      ($0.RevokeSharedFolderGrantRequest value) => value.writeToBuffer(),
      $0.RevokeSharedFolderGrantResponse.fromBuffer);
  static final _$listSharedFolderGrants = $grpc.ClientMethod<
          $0.ListSharedFolderGrantsRequest, $0.ListSharedFolderGrantsResponse>(
      '/client.v0.ClientService/ListSharedFolderGrants',
      ($0.ListSharedFolderGrantsRequest value) => value.writeToBuffer(),
      $0.ListSharedFolderGrantsResponse.fromBuffer);
  static final _$listSharedFolderEntries = $grpc.ClientMethod<
          $0.ListSharedFolderEntriesRequest,
          $0.ListSharedFolderEntriesResponse>(
      '/client.v0.ClientService/ListSharedFolderEntries',
      ($0.ListSharedFolderEntriesRequest value) => value.writeToBuffer(),
      $0.ListSharedFolderEntriesResponse.fromBuffer);
  static final _$startSharedFileOperation = $grpc.ClientMethod<
          $0.StartSharedFileOperationRequest,
          $0.StartSharedFileOperationResponse>(
      '/client.v0.ClientService/StartSharedFileOperation',
      ($0.StartSharedFileOperationRequest value) => value.writeToBuffer(),
      $0.StartSharedFileOperationResponse.fromBuffer);
  static final _$getSharedFileResult = $grpc.ClientMethod<
          $0.GetSharedFileResultRequest, $0.GetSharedFileResultResponse>(
      '/client.v0.ClientService/GetSharedFileResult',
      ($0.GetSharedFileResultRequest value) => value.writeToBuffer(),
      $0.GetSharedFileResultResponse.fromBuffer);
  static final _$listNodeRevocationTargets = $grpc.ClientMethod<
          $1.ListNodeRevocationTargetsRequest,
          $1.ListNodeRevocationTargetsResponse>(
      '/client.v0.ClientService/ListNodeRevocationTargets',
      ($1.ListNodeRevocationTargetsRequest value) => value.writeToBuffer(),
      $1.ListNodeRevocationTargetsResponse.fromBuffer);
  static final _$revokeNodeAccess = $grpc.ClientMethod<
          $1.RevokeNodeAccessRequest, $1.RevokeNodeAccessResponse>(
      '/client.v0.ClientService/RevokeNodeAccess',
      ($1.RevokeNodeAccessRequest value) => value.writeToBuffer(),
      $1.RevokeNodeAccessResponse.fromBuffer);
  static final _$getNodeRevocation = $grpc.ClientMethod<
          $1.GetNodeRevocationRequest, $1.GetNodeRevocationResponse>(
      '/client.v0.ClientService/GetNodeRevocation',
      ($1.GetNodeRevocationRequest value) => value.writeToBuffer(),
      $1.GetNodeRevocationResponse.fromBuffer);
  static final _$getRuntimeInfo =
      $grpc.ClientMethod<$1.GetRuntimeInfoRequest, $1.GetRuntimeInfoResponse>(
          '/client.v0.ClientService/GetRuntimeInfo',
          ($1.GetRuntimeInfoRequest value) => value.writeToBuffer(),
          $1.GetRuntimeInfoResponse.fromBuffer);
  static final _$getStatus =
      $grpc.ClientMethod<$1.GetStatusRequest, $1.GetStatusResponse>(
          '/client.v0.ClientService/GetStatus',
          ($1.GetStatusRequest value) => value.writeToBuffer(),
          $1.GetStatusResponse.fromBuffer);
  static final _$watchEvents =
      $grpc.ClientMethod<$1.WatchEventsRequest, $1.WatchEventsResponse>(
          '/client.v0.ClientService/WatchEvents',
          ($1.WatchEventsRequest value) => value.writeToBuffer(),
          $1.WatchEventsResponse.fromBuffer);
  static final _$enroll =
      $grpc.ClientMethod<$1.EnrollRequest, $1.EnrollResponse>(
          '/client.v0.ClientService/Enroll',
          ($1.EnrollRequest value) => value.writeToBuffer(),
          $1.EnrollResponse.fromBuffer);
  static final _$getEnrollmentAttempt = $grpc.ClientMethod<
          $1.GetEnrollmentAttemptRequest, $1.GetEnrollmentAttemptResponse>(
      '/client.v0.ClientService/GetEnrollmentAttempt',
      ($1.GetEnrollmentAttemptRequest value) => value.writeToBuffer(),
      $1.GetEnrollmentAttemptResponse.fromBuffer);
  static final _$listEnrollmentTargets = $grpc.ClientMethod<
          $1.ListEnrollmentTargetsRequest, $1.ListEnrollmentTargetsResponse>(
      '/client.v0.ClientService/ListEnrollmentTargets',
      ($1.ListEnrollmentTargetsRequest value) => value.writeToBuffer(),
      $1.ListEnrollmentTargetsResponse.fromBuffer);
  static final _$selectEnrollmentTarget = $grpc.ClientMethod<
          $1.SelectEnrollmentTargetRequest, $1.SelectEnrollmentTargetResponse>(
      '/client.v0.ClientService/SelectEnrollmentTarget',
      ($1.SelectEnrollmentTargetRequest value) => value.writeToBuffer(),
      $1.SelectEnrollmentTargetResponse.fromBuffer);
  static final _$cancelEnrollmentAttempt = $grpc.ClientMethod<
          $1.CancelEnrollmentAttemptRequest,
          $1.CancelEnrollmentAttemptResponse>(
      '/client.v0.ClientService/CancelEnrollmentAttempt',
      ($1.CancelEnrollmentAttemptRequest value) => value.writeToBuffer(),
      $1.CancelEnrollmentAttemptResponse.fromBuffer);
  static final _$connect =
      $grpc.ClientMethod<$1.ConnectRequest, $1.ConnectResponse>(
          '/client.v0.ClientService/Connect',
          ($1.ConnectRequest value) => value.writeToBuffer(),
          $1.ConnectResponse.fromBuffer);
  static final _$disconnect =
      $grpc.ClientMethod<$1.DisconnectRequest, $1.DisconnectResponse>(
          '/client.v0.ClientService/Disconnect',
          ($1.DisconnectRequest value) => value.writeToBuffer(),
          $1.DisconnectResponse.fromBuffer);
  static final _$getServerIdentity = $grpc.ClientMethod<
          $1.GetServerIdentityRequest, $1.GetServerIdentityResponse>(
      '/client.v0.ClientService/GetServerIdentity',
      ($1.GetServerIdentityRequest value) => value.writeToBuffer(),
      $1.GetServerIdentityResponse.fromBuffer);
  static final _$trustServerIdentity = $grpc.ClientMethod<
          $1.TrustServerIdentityRequest, $1.TrustServerIdentityResponse>(
      '/client.v0.ClientService/TrustServerIdentity',
      ($1.TrustServerIdentityRequest value) => value.writeToBuffer(),
      $1.TrustServerIdentityResponse.fromBuffer);
  static final _$logout =
      $grpc.ClientMethod<$1.LogoutRequest, $1.LogoutResponse>(
          '/client.v0.ClientService/Logout',
          ($1.LogoutRequest value) => value.writeToBuffer(),
          $1.LogoutResponse.fromBuffer);
  static final _$forgetLocalEnrollment = $grpc.ClientMethod<
          $1.ForgetLocalEnrollmentRequest, $1.ForgetLocalEnrollmentResponse>(
      '/client.v0.ClientService/ForgetLocalEnrollment',
      ($1.ForgetLocalEnrollmentRequest value) => value.writeToBuffer(),
      $1.ForgetLocalEnrollmentResponse.fromBuffer);
  static final _$listNetworks =
      $grpc.ClientMethod<$1.ListNetworksRequest, $1.ListNetworksResponse>(
          '/client.v0.ClientService/ListNetworks',
          ($1.ListNetworksRequest value) => value.writeToBuffer(),
          $1.ListNetworksResponse.fromBuffer);
  static final _$selectNetwork =
      $grpc.ClientMethod<$1.SelectNetworkRequest, $1.SelectNetworkResponse>(
          '/client.v0.ClientService/SelectNetwork',
          ($1.SelectNetworkRequest value) => value.writeToBuffer(),
          $1.SelectNetworkResponse.fromBuffer);
  static final _$listPeers =
      $grpc.ClientMethod<$1.ListPeersRequest, $1.ListPeersResponse>(
          '/client.v0.ClientService/ListPeers',
          ($1.ListPeersRequest value) => value.writeToBuffer(),
          $1.ListPeersResponse.fromBuffer);
  static final _$getDiagnostics =
      $grpc.ClientMethod<$1.GetDiagnosticsRequest, $1.GetDiagnosticsResponse>(
          '/client.v0.ClientService/GetDiagnostics',
          ($1.GetDiagnosticsRequest value) => value.writeToBuffer(),
          $1.GetDiagnosticsResponse.fromBuffer);
  static final _$createDiagnosticsBundle = $grpc.ClientMethod<
          $1.CreateDiagnosticsBundleRequest,
          $1.CreateDiagnosticsBundleResponse>(
      '/client.v0.ClientService/CreateDiagnosticsBundle',
      ($1.CreateDiagnosticsBundleRequest value) => value.writeToBuffer(),
      $1.CreateDiagnosticsBundleResponse.fromBuffer);
  static final _$readDiagnosticsBundle = $grpc.ClientMethod<
          $1.ReadDiagnosticsBundleRequest, $1.ReadDiagnosticsBundleResponse>(
      '/client.v0.ClientService/ReadDiagnosticsBundle',
      ($1.ReadDiagnosticsBundleRequest value) => value.writeToBuffer(),
      $1.ReadDiagnosticsBundleResponse.fromBuffer);
  static final _$listRecentLogs =
      $grpc.ClientMethod<$1.ListRecentLogsRequest, $1.ListRecentLogsResponse>(
          '/client.v0.ClientService/ListRecentLogs',
          ($1.ListRecentLogsRequest value) => value.writeToBuffer(),
          $1.ListRecentLogsResponse.fromBuffer);
  static final _$listProfiles =
      $grpc.ClientMethod<$1.ListProfilesRequest, $1.ListProfilesResponse>(
          '/client.v0.ClientService/ListProfiles',
          ($1.ListProfilesRequest value) => value.writeToBuffer(),
          $1.ListProfilesResponse.fromBuffer);
  static final _$createProfile =
      $grpc.ClientMethod<$1.CreateProfileRequest, $1.CreateProfileResponse>(
          '/client.v0.ClientService/CreateProfile',
          ($1.CreateProfileRequest value) => value.writeToBuffer(),
          $1.CreateProfileResponse.fromBuffer);
  static final _$selectProfile =
      $grpc.ClientMethod<$1.SelectProfileRequest, $1.SelectProfileResponse>(
          '/client.v0.ClientService/SelectProfile',
          ($1.SelectProfileRequest value) => value.writeToBuffer(),
          $1.SelectProfileResponse.fromBuffer);
  static final _$renameProfile =
      $grpc.ClientMethod<$1.RenameProfileRequest, $1.RenameProfileResponse>(
          '/client.v0.ClientService/RenameProfile',
          ($1.RenameProfileRequest value) => value.writeToBuffer(),
          $1.RenameProfileResponse.fromBuffer);
  static final _$removeProfile =
      $grpc.ClientMethod<$1.RemoveProfileRequest, $1.RemoveProfileResponse>(
          '/client.v0.ClientService/RemoveProfile',
          ($1.RemoveProfileRequest value) => value.writeToBuffer(),
          $1.RemoveProfileResponse.fromBuffer);
  static final _$getSession =
      $grpc.ClientMethod<$1.GetSessionRequest, $1.GetSessionResponse>(
          '/client.v0.ClientService/GetSession',
          ($1.GetSessionRequest value) => value.writeToBuffer(),
          $1.GetSessionResponse.fromBuffer);
  static final _$startSessionLogin = $grpc.ClientMethod<
          $1.StartSessionLoginRequest, $1.StartSessionLoginResponse>(
      '/client.v0.ClientService/StartSessionLogin',
      ($1.StartSessionLoginRequest value) => value.writeToBuffer(),
      $1.StartSessionLoginResponse.fromBuffer);
  static final _$getSessionLogin =
      $grpc.ClientMethod<$1.GetSessionLoginRequest, $1.GetSessionLoginResponse>(
          '/client.v0.ClientService/GetSessionLogin',
          ($1.GetSessionLoginRequest value) => value.writeToBuffer(),
          $1.GetSessionLoginResponse.fromBuffer);
  static final _$listExitNodes =
      $grpc.ClientMethod<$1.ListExitNodesRequest, $1.ListExitNodesResponse>(
          '/client.v0.ClientService/ListExitNodes',
          ($1.ListExitNodesRequest value) => value.writeToBuffer(),
          $1.ListExitNodesResponse.fromBuffer);
  static final _$getExitNode =
      $grpc.ClientMethod<$1.GetExitNodeRequest, $1.GetExitNodeResponse>(
          '/client.v0.ClientService/GetExitNode',
          ($1.GetExitNodeRequest value) => value.writeToBuffer(),
          $1.GetExitNodeResponse.fromBuffer);
  static final _$selectExitNode =
      $grpc.ClientMethod<$1.SelectExitNodeRequest, $1.SelectExitNodeResponse>(
          '/client.v0.ClientService/SelectExitNode',
          ($1.SelectExitNodeRequest value) => value.writeToBuffer(),
          $1.SelectExitNodeResponse.fromBuffer);
  static final _$clearExitNode =
      $grpc.ClientMethod<$1.ClearExitNodeRequest, $1.ClearExitNodeResponse>(
          '/client.v0.ClientService/ClearExitNode',
          ($1.ClearExitNodeRequest value) => value.writeToBuffer(),
          $1.ClearExitNodeResponse.fromBuffer);
  static final _$getPreferences =
      $grpc.ClientMethod<$1.GetPreferencesRequest, $1.GetPreferencesResponse>(
          '/client.v0.ClientService/GetPreferences',
          ($1.GetPreferencesRequest value) => value.writeToBuffer(),
          $1.GetPreferencesResponse.fromBuffer);
  static final _$setPreferences =
      $grpc.ClientMethod<$1.SetPreferencesRequest, $1.SetPreferencesResponse>(
          '/client.v0.ClientService/SetPreferences',
          ($1.SetPreferencesRequest value) => value.writeToBuffer(),
          $1.SetPreferencesResponse.fromBuffer);
  static final _$resetPreferences = $grpc.ClientMethod<
          $1.ResetPreferencesRequest, $1.ResetPreferencesResponse>(
      '/client.v0.ClientService/ResetPreferences',
      ($1.ResetPreferencesRequest value) => value.writeToBuffer(),
      $1.ResetPreferencesResponse.fromBuffer);
  static final _$listManagedSettings = $grpc.ClientMethod<
          $1.ListManagedSettingsRequest, $1.ListManagedSettingsResponse>(
      '/client.v0.ClientService/ListManagedSettings',
      ($1.ListManagedSettingsRequest value) => value.writeToBuffer(),
      $1.ListManagedSettingsResponse.fromBuffer);
  static final _$listResources =
      $grpc.ClientMethod<$1.ListResourcesRequest, $1.ListResourcesResponse>(
          '/client.v0.ClientService/ListResources',
          ($1.ListResourcesRequest value) => value.writeToBuffer(),
          $1.ListResourcesResponse.fromBuffer);
  static final _$setResourceEnabled = $grpc.ClientMethod<
          $1.SetResourceEnabledRequest, $1.SetResourceEnabledResponse>(
      '/client.v0.ClientService/SetResourceEnabled',
      ($1.SetResourceEnabledRequest value) => value.writeToBuffer(),
      $1.SetResourceEnabledResponse.fromBuffer);
  static final _$notifyLifecycle =
      $grpc.ClientMethod<$1.NotifyLifecycleRequest, $1.NotifyLifecycleResponse>(
          '/client.v0.ClientService/NotifyLifecycle',
          ($1.NotifyLifecycleRequest value) => value.writeToBuffer(),
          $1.NotifyLifecycleResponse.fromBuffer);
  static final _$getUpdateInfo =
      $grpc.ClientMethod<$1.GetUpdateInfoRequest, $1.GetUpdateInfoResponse>(
          '/client.v0.ClientService/GetUpdateInfo',
          ($1.GetUpdateInfoRequest value) => value.writeToBuffer(),
          $1.GetUpdateInfoResponse.fromBuffer);
  static final _$getSupportInfo =
      $grpc.ClientMethod<$1.GetSupportInfoRequest, $1.GetSupportInfoResponse>(
          '/client.v0.ClientService/GetSupportInfo',
          ($1.GetSupportInfoRequest value) => value.writeToBuffer(),
          $1.GetSupportInfoResponse.fromBuffer);
  static final _$listDashboardSpaces = $grpc.ClientMethod<
          $2.ListDashboardSpacesRequest, $2.ListDashboardSpacesResponse>(
      '/client.v0.ClientService/ListDashboardSpaces',
      ($2.ListDashboardSpacesRequest value) => value.writeToBuffer(),
      $2.ListDashboardSpacesResponse.fromBuffer);
  static final _$getDashboardBoard = $grpc.ClientMethod<
          $2.GetDashboardBoardRequest, $2.GetDashboardBoardResponse>(
      '/client.v0.ClientService/GetDashboardBoard',
      ($2.GetDashboardBoardRequest value) => value.writeToBuffer(),
      $2.GetDashboardBoardResponse.fromBuffer);
  static final _$replaceDashboardBoard = $grpc.ClientMethod<
          $2.ReplaceDashboardBoardRequest, $2.ReplaceDashboardBoardResponse>(
      '/client.v0.ClientService/ReplaceDashboardBoard',
      ($2.ReplaceDashboardBoardRequest value) => value.writeToBuffer(),
      $2.ReplaceDashboardBoardResponse.fromBuffer);
}

@$pb.GrpcServiceName('client.v0.ClientService')
abstract class ClientServiceBase extends $grpc.Service {
  $core.String get $name => 'client.v0.ClientService';

  ClientServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.StartFileTransferRequest,
            $0.StartFileTransferResponse>(
        'StartFileTransfer',
        startFileTransfer_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.StartFileTransferRequest.fromBuffer(value),
        ($0.StartFileTransferResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.AcceptFileTransferRequest,
            $0.AcceptFileTransferResponse>(
        'AcceptFileTransfer',
        acceptFileTransfer_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.AcceptFileTransferRequest.fromBuffer(value),
        ($0.AcceptFileTransferResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.GetFileTransferRequest,
            $0.GetFileTransferResponse>(
        'GetFileTransfer',
        getFileTransfer_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.GetFileTransferRequest.fromBuffer(value),
        ($0.GetFileTransferResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListFileTransfersRequest,
            $0.ListFileTransfersResponse>(
        'ListFileTransfers',
        listFileTransfers_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListFileTransfersRequest.fromBuffer(value),
        ($0.ListFileTransfersResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.CancelFileTransferRequest,
            $0.CancelFileTransferResponse>(
        'CancelFileTransfer',
        cancelFileTransfer_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.CancelFileTransferRequest.fromBuffer(value),
        ($0.CancelFileTransferResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.SetSharedFolderGrantRequest,
            $0.SetSharedFolderGrantResponse>(
        'SetSharedFolderGrant',
        setSharedFolderGrant_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.SetSharedFolderGrantRequest.fromBuffer(value),
        ($0.SetSharedFolderGrantResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RevokeSharedFolderGrantRequest,
            $0.RevokeSharedFolderGrantResponse>(
        'RevokeSharedFolderGrant',
        revokeSharedFolderGrant_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RevokeSharedFolderGrantRequest.fromBuffer(value),
        ($0.RevokeSharedFolderGrantResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListSharedFolderGrantsRequest,
            $0.ListSharedFolderGrantsResponse>(
        'ListSharedFolderGrants',
        listSharedFolderGrants_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListSharedFolderGrantsRequest.fromBuffer(value),
        ($0.ListSharedFolderGrantsResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListSharedFolderEntriesRequest,
            $0.ListSharedFolderEntriesResponse>(
        'ListSharedFolderEntries',
        listSharedFolderEntries_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListSharedFolderEntriesRequest.fromBuffer(value),
        ($0.ListSharedFolderEntriesResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.StartSharedFileOperationRequest,
            $0.StartSharedFileOperationResponse>(
        'StartSharedFileOperation',
        startSharedFileOperation_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.StartSharedFileOperationRequest.fromBuffer(value),
        ($0.StartSharedFileOperationResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.GetSharedFileResultRequest,
            $0.GetSharedFileResultResponse>(
        'GetSharedFileResult',
        getSharedFileResult_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.GetSharedFileResultRequest.fromBuffer(value),
        ($0.GetSharedFileResultResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.ListNodeRevocationTargetsRequest,
            $1.ListNodeRevocationTargetsResponse>(
        'ListNodeRevocationTargets',
        listNodeRevocationTargets_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.ListNodeRevocationTargetsRequest.fromBuffer(value),
        ($1.ListNodeRevocationTargetsResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.RevokeNodeAccessRequest,
            $1.RevokeNodeAccessResponse>(
        'RevokeNodeAccess',
        revokeNodeAccess_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.RevokeNodeAccessRequest.fromBuffer(value),
        ($1.RevokeNodeAccessResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.GetNodeRevocationRequest,
            $1.GetNodeRevocationResponse>(
        'GetNodeRevocation',
        getNodeRevocation_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.GetNodeRevocationRequest.fromBuffer(value),
        ($1.GetNodeRevocationResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.GetRuntimeInfoRequest,
            $1.GetRuntimeInfoResponse>(
        'GetRuntimeInfo',
        getRuntimeInfo_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.GetRuntimeInfoRequest.fromBuffer(value),
        ($1.GetRuntimeInfoResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.GetStatusRequest, $1.GetStatusResponse>(
        'GetStatus',
        getStatus_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $1.GetStatusRequest.fromBuffer(value),
        ($1.GetStatusResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$1.WatchEventsRequest, $1.WatchEventsResponse>(
            'WatchEvents',
            watchEvents_Pre,
            false,
            true,
            ($core.List<$core.int> value) =>
                $1.WatchEventsRequest.fromBuffer(value),
            ($1.WatchEventsResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.EnrollRequest, $1.EnrollResponse>(
        'Enroll',
        enroll_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $1.EnrollRequest.fromBuffer(value),
        ($1.EnrollResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.GetEnrollmentAttemptRequest,
            $1.GetEnrollmentAttemptResponse>(
        'GetEnrollmentAttempt',
        getEnrollmentAttempt_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.GetEnrollmentAttemptRequest.fromBuffer(value),
        ($1.GetEnrollmentAttemptResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.ListEnrollmentTargetsRequest,
            $1.ListEnrollmentTargetsResponse>(
        'ListEnrollmentTargets',
        listEnrollmentTargets_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.ListEnrollmentTargetsRequest.fromBuffer(value),
        ($1.ListEnrollmentTargetsResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.SelectEnrollmentTargetRequest,
            $1.SelectEnrollmentTargetResponse>(
        'SelectEnrollmentTarget',
        selectEnrollmentTarget_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.SelectEnrollmentTargetRequest.fromBuffer(value),
        ($1.SelectEnrollmentTargetResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.CancelEnrollmentAttemptRequest,
            $1.CancelEnrollmentAttemptResponse>(
        'CancelEnrollmentAttempt',
        cancelEnrollmentAttempt_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.CancelEnrollmentAttemptRequest.fromBuffer(value),
        ($1.CancelEnrollmentAttemptResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.ConnectRequest, $1.ConnectResponse>(
        'Connect',
        connect_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $1.ConnectRequest.fromBuffer(value),
        ($1.ConnectResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.DisconnectRequest, $1.DisconnectResponse>(
        'Disconnect',
        disconnect_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $1.DisconnectRequest.fromBuffer(value),
        ($1.DisconnectResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.GetServerIdentityRequest,
            $1.GetServerIdentityResponse>(
        'GetServerIdentity',
        getServerIdentity_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.GetServerIdentityRequest.fromBuffer(value),
        ($1.GetServerIdentityResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.TrustServerIdentityRequest,
            $1.TrustServerIdentityResponse>(
        'TrustServerIdentity',
        trustServerIdentity_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.TrustServerIdentityRequest.fromBuffer(value),
        ($1.TrustServerIdentityResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.LogoutRequest, $1.LogoutResponse>(
        'Logout',
        logout_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $1.LogoutRequest.fromBuffer(value),
        ($1.LogoutResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.ForgetLocalEnrollmentRequest,
            $1.ForgetLocalEnrollmentResponse>(
        'ForgetLocalEnrollment',
        forgetLocalEnrollment_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.ForgetLocalEnrollmentRequest.fromBuffer(value),
        ($1.ForgetLocalEnrollmentResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$1.ListNetworksRequest, $1.ListNetworksResponse>(
            'ListNetworks',
            listNetworks_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $1.ListNetworksRequest.fromBuffer(value),
            ($1.ListNetworksResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$1.SelectNetworkRequest, $1.SelectNetworkResponse>(
            'SelectNetwork',
            selectNetwork_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $1.SelectNetworkRequest.fromBuffer(value),
            ($1.SelectNetworkResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.ListPeersRequest, $1.ListPeersResponse>(
        'ListPeers',
        listPeers_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $1.ListPeersRequest.fromBuffer(value),
        ($1.ListPeersResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.GetDiagnosticsRequest,
            $1.GetDiagnosticsResponse>(
        'GetDiagnostics',
        getDiagnostics_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.GetDiagnosticsRequest.fromBuffer(value),
        ($1.GetDiagnosticsResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.CreateDiagnosticsBundleRequest,
            $1.CreateDiagnosticsBundleResponse>(
        'CreateDiagnosticsBundle',
        createDiagnosticsBundle_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.CreateDiagnosticsBundleRequest.fromBuffer(value),
        ($1.CreateDiagnosticsBundleResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.ReadDiagnosticsBundleRequest,
            $1.ReadDiagnosticsBundleResponse>(
        'ReadDiagnosticsBundle',
        readDiagnosticsBundle_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.ReadDiagnosticsBundleRequest.fromBuffer(value),
        ($1.ReadDiagnosticsBundleResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.ListRecentLogsRequest,
            $1.ListRecentLogsResponse>(
        'ListRecentLogs',
        listRecentLogs_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.ListRecentLogsRequest.fromBuffer(value),
        ($1.ListRecentLogsResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$1.ListProfilesRequest, $1.ListProfilesResponse>(
            'ListProfiles',
            listProfiles_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $1.ListProfilesRequest.fromBuffer(value),
            ($1.ListProfilesResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$1.CreateProfileRequest, $1.CreateProfileResponse>(
            'CreateProfile',
            createProfile_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $1.CreateProfileRequest.fromBuffer(value),
            ($1.CreateProfileResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$1.SelectProfileRequest, $1.SelectProfileResponse>(
            'SelectProfile',
            selectProfile_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $1.SelectProfileRequest.fromBuffer(value),
            ($1.SelectProfileResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$1.RenameProfileRequest, $1.RenameProfileResponse>(
            'RenameProfile',
            renameProfile_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $1.RenameProfileRequest.fromBuffer(value),
            ($1.RenameProfileResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$1.RemoveProfileRequest, $1.RemoveProfileResponse>(
            'RemoveProfile',
            removeProfile_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $1.RemoveProfileRequest.fromBuffer(value),
            ($1.RemoveProfileResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.GetSessionRequest, $1.GetSessionResponse>(
        'GetSession',
        getSession_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $1.GetSessionRequest.fromBuffer(value),
        ($1.GetSessionResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.StartSessionLoginRequest,
            $1.StartSessionLoginResponse>(
        'StartSessionLogin',
        startSessionLogin_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.StartSessionLoginRequest.fromBuffer(value),
        ($1.StartSessionLoginResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.GetSessionLoginRequest,
            $1.GetSessionLoginResponse>(
        'GetSessionLogin',
        getSessionLogin_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.GetSessionLoginRequest.fromBuffer(value),
        ($1.GetSessionLoginResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$1.ListExitNodesRequest, $1.ListExitNodesResponse>(
            'ListExitNodes',
            listExitNodes_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $1.ListExitNodesRequest.fromBuffer(value),
            ($1.ListExitNodesResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$1.GetExitNodeRequest, $1.GetExitNodeResponse>(
            'GetExitNode',
            getExitNode_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $1.GetExitNodeRequest.fromBuffer(value),
            ($1.GetExitNodeResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.SelectExitNodeRequest,
            $1.SelectExitNodeResponse>(
        'SelectExitNode',
        selectExitNode_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.SelectExitNodeRequest.fromBuffer(value),
        ($1.SelectExitNodeResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$1.ClearExitNodeRequest, $1.ClearExitNodeResponse>(
            'ClearExitNode',
            clearExitNode_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $1.ClearExitNodeRequest.fromBuffer(value),
            ($1.ClearExitNodeResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.GetPreferencesRequest,
            $1.GetPreferencesResponse>(
        'GetPreferences',
        getPreferences_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.GetPreferencesRequest.fromBuffer(value),
        ($1.GetPreferencesResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.SetPreferencesRequest,
            $1.SetPreferencesResponse>(
        'SetPreferences',
        setPreferences_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.SetPreferencesRequest.fromBuffer(value),
        ($1.SetPreferencesResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.ResetPreferencesRequest,
            $1.ResetPreferencesResponse>(
        'ResetPreferences',
        resetPreferences_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.ResetPreferencesRequest.fromBuffer(value),
        ($1.ResetPreferencesResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.ListManagedSettingsRequest,
            $1.ListManagedSettingsResponse>(
        'ListManagedSettings',
        listManagedSettings_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.ListManagedSettingsRequest.fromBuffer(value),
        ($1.ListManagedSettingsResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$1.ListResourcesRequest, $1.ListResourcesResponse>(
            'ListResources',
            listResources_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $1.ListResourcesRequest.fromBuffer(value),
            ($1.ListResourcesResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.SetResourceEnabledRequest,
            $1.SetResourceEnabledResponse>(
        'SetResourceEnabled',
        setResourceEnabled_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.SetResourceEnabledRequest.fromBuffer(value),
        ($1.SetResourceEnabledResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.NotifyLifecycleRequest,
            $1.NotifyLifecycleResponse>(
        'NotifyLifecycle',
        notifyLifecycle_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.NotifyLifecycleRequest.fromBuffer(value),
        ($1.NotifyLifecycleResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$1.GetUpdateInfoRequest, $1.GetUpdateInfoResponse>(
            'GetUpdateInfo',
            getUpdateInfo_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $1.GetUpdateInfoRequest.fromBuffer(value),
            ($1.GetUpdateInfoResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.GetSupportInfoRequest,
            $1.GetSupportInfoResponse>(
        'GetSupportInfo',
        getSupportInfo_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.GetSupportInfoRequest.fromBuffer(value),
        ($1.GetSupportInfoResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.ListDashboardSpacesRequest,
            $2.ListDashboardSpacesResponse>(
        'ListDashboardSpaces',
        listDashboardSpaces_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.ListDashboardSpacesRequest.fromBuffer(value),
        ($2.ListDashboardSpacesResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.GetDashboardBoardRequest,
            $2.GetDashboardBoardResponse>(
        'GetDashboardBoard',
        getDashboardBoard_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.GetDashboardBoardRequest.fromBuffer(value),
        ($2.GetDashboardBoardResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.ReplaceDashboardBoardRequest,
            $2.ReplaceDashboardBoardResponse>(
        'ReplaceDashboardBoard',
        replaceDashboardBoard_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.ReplaceDashboardBoardRequest.fromBuffer(value),
        ($2.ReplaceDashboardBoardResponse value) => value.writeToBuffer()));
  }

  $async.Future<$0.StartFileTransferResponse> startFileTransfer_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.StartFileTransferRequest> $request) async {
    return startFileTransfer($call, await $request);
  }

  $async.Future<$0.StartFileTransferResponse> startFileTransfer(
      $grpc.ServiceCall call, $0.StartFileTransferRequest request);

  $async.Future<$0.AcceptFileTransferResponse> acceptFileTransfer_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.AcceptFileTransferRequest> $request) async {
    return acceptFileTransfer($call, await $request);
  }

  $async.Future<$0.AcceptFileTransferResponse> acceptFileTransfer(
      $grpc.ServiceCall call, $0.AcceptFileTransferRequest request);

  $async.Future<$0.GetFileTransferResponse> getFileTransfer_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.GetFileTransferRequest> $request) async {
    return getFileTransfer($call, await $request);
  }

  $async.Future<$0.GetFileTransferResponse> getFileTransfer(
      $grpc.ServiceCall call, $0.GetFileTransferRequest request);

  $async.Future<$0.ListFileTransfersResponse> listFileTransfers_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListFileTransfersRequest> $request) async {
    return listFileTransfers($call, await $request);
  }

  $async.Future<$0.ListFileTransfersResponse> listFileTransfers(
      $grpc.ServiceCall call, $0.ListFileTransfersRequest request);

  $async.Future<$0.CancelFileTransferResponse> cancelFileTransfer_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.CancelFileTransferRequest> $request) async {
    return cancelFileTransfer($call, await $request);
  }

  $async.Future<$0.CancelFileTransferResponse> cancelFileTransfer(
      $grpc.ServiceCall call, $0.CancelFileTransferRequest request);

  $async.Future<$0.SetSharedFolderGrantResponse> setSharedFolderGrant_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.SetSharedFolderGrantRequest> $request) async {
    return setSharedFolderGrant($call, await $request);
  }

  $async.Future<$0.SetSharedFolderGrantResponse> setSharedFolderGrant(
      $grpc.ServiceCall call, $0.SetSharedFolderGrantRequest request);

  $async.Future<$0.RevokeSharedFolderGrantResponse> revokeSharedFolderGrant_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.RevokeSharedFolderGrantRequest> $request) async {
    return revokeSharedFolderGrant($call, await $request);
  }

  $async.Future<$0.RevokeSharedFolderGrantResponse> revokeSharedFolderGrant(
      $grpc.ServiceCall call, $0.RevokeSharedFolderGrantRequest request);

  $async.Future<$0.ListSharedFolderGrantsResponse> listSharedFolderGrants_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListSharedFolderGrantsRequest> $request) async {
    return listSharedFolderGrants($call, await $request);
  }

  $async.Future<$0.ListSharedFolderGrantsResponse> listSharedFolderGrants(
      $grpc.ServiceCall call, $0.ListSharedFolderGrantsRequest request);

  $async.Future<$0.ListSharedFolderEntriesResponse> listSharedFolderEntries_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListSharedFolderEntriesRequest> $request) async {
    return listSharedFolderEntries($call, await $request);
  }

  $async.Future<$0.ListSharedFolderEntriesResponse> listSharedFolderEntries(
      $grpc.ServiceCall call, $0.ListSharedFolderEntriesRequest request);

  $async.Future<$0.StartSharedFileOperationResponse>
      startSharedFileOperation_Pre($grpc.ServiceCall $call,
          $async.Future<$0.StartSharedFileOperationRequest> $request) async {
    return startSharedFileOperation($call, await $request);
  }

  $async.Future<$0.StartSharedFileOperationResponse> startSharedFileOperation(
      $grpc.ServiceCall call, $0.StartSharedFileOperationRequest request);

  $async.Future<$0.GetSharedFileResultResponse> getSharedFileResult_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.GetSharedFileResultRequest> $request) async {
    return getSharedFileResult($call, await $request);
  }

  $async.Future<$0.GetSharedFileResultResponse> getSharedFileResult(
      $grpc.ServiceCall call, $0.GetSharedFileResultRequest request);

  $async.Future<$1.ListNodeRevocationTargetsResponse>
      listNodeRevocationTargets_Pre($grpc.ServiceCall $call,
          $async.Future<$1.ListNodeRevocationTargetsRequest> $request) async {
    return listNodeRevocationTargets($call, await $request);
  }

  $async.Future<$1.ListNodeRevocationTargetsResponse> listNodeRevocationTargets(
      $grpc.ServiceCall call, $1.ListNodeRevocationTargetsRequest request);

  $async.Future<$1.RevokeNodeAccessResponse> revokeNodeAccess_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.RevokeNodeAccessRequest> $request) async {
    return revokeNodeAccess($call, await $request);
  }

  $async.Future<$1.RevokeNodeAccessResponse> revokeNodeAccess(
      $grpc.ServiceCall call, $1.RevokeNodeAccessRequest request);

  $async.Future<$1.GetNodeRevocationResponse> getNodeRevocation_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.GetNodeRevocationRequest> $request) async {
    return getNodeRevocation($call, await $request);
  }

  $async.Future<$1.GetNodeRevocationResponse> getNodeRevocation(
      $grpc.ServiceCall call, $1.GetNodeRevocationRequest request);

  $async.Future<$1.GetRuntimeInfoResponse> getRuntimeInfo_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.GetRuntimeInfoRequest> $request) async {
    return getRuntimeInfo($call, await $request);
  }

  $async.Future<$1.GetRuntimeInfoResponse> getRuntimeInfo(
      $grpc.ServiceCall call, $1.GetRuntimeInfoRequest request);

  $async.Future<$1.GetStatusResponse> getStatus_Pre($grpc.ServiceCall $call,
      $async.Future<$1.GetStatusRequest> $request) async {
    return getStatus($call, await $request);
  }

  $async.Future<$1.GetStatusResponse> getStatus(
      $grpc.ServiceCall call, $1.GetStatusRequest request);

  $async.Stream<$1.WatchEventsResponse> watchEvents_Pre($grpc.ServiceCall $call,
      $async.Future<$1.WatchEventsRequest> $request) async* {
    yield* watchEvents($call, await $request);
  }

  $async.Stream<$1.WatchEventsResponse> watchEvents(
      $grpc.ServiceCall call, $1.WatchEventsRequest request);

  $async.Future<$1.EnrollResponse> enroll_Pre(
      $grpc.ServiceCall $call, $async.Future<$1.EnrollRequest> $request) async {
    return enroll($call, await $request);
  }

  $async.Future<$1.EnrollResponse> enroll(
      $grpc.ServiceCall call, $1.EnrollRequest request);

  $async.Future<$1.GetEnrollmentAttemptResponse> getEnrollmentAttempt_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.GetEnrollmentAttemptRequest> $request) async {
    return getEnrollmentAttempt($call, await $request);
  }

  $async.Future<$1.GetEnrollmentAttemptResponse> getEnrollmentAttempt(
      $grpc.ServiceCall call, $1.GetEnrollmentAttemptRequest request);

  $async.Future<$1.ListEnrollmentTargetsResponse> listEnrollmentTargets_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.ListEnrollmentTargetsRequest> $request) async {
    return listEnrollmentTargets($call, await $request);
  }

  $async.Future<$1.ListEnrollmentTargetsResponse> listEnrollmentTargets(
      $grpc.ServiceCall call, $1.ListEnrollmentTargetsRequest request);

  $async.Future<$1.SelectEnrollmentTargetResponse> selectEnrollmentTarget_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.SelectEnrollmentTargetRequest> $request) async {
    return selectEnrollmentTarget($call, await $request);
  }

  $async.Future<$1.SelectEnrollmentTargetResponse> selectEnrollmentTarget(
      $grpc.ServiceCall call, $1.SelectEnrollmentTargetRequest request);

  $async.Future<$1.CancelEnrollmentAttemptResponse> cancelEnrollmentAttempt_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.CancelEnrollmentAttemptRequest> $request) async {
    return cancelEnrollmentAttempt($call, await $request);
  }

  $async.Future<$1.CancelEnrollmentAttemptResponse> cancelEnrollmentAttempt(
      $grpc.ServiceCall call, $1.CancelEnrollmentAttemptRequest request);

  $async.Future<$1.ConnectResponse> connect_Pre($grpc.ServiceCall $call,
      $async.Future<$1.ConnectRequest> $request) async {
    return connect($call, await $request);
  }

  $async.Future<$1.ConnectResponse> connect(
      $grpc.ServiceCall call, $1.ConnectRequest request);

  $async.Future<$1.DisconnectResponse> disconnect_Pre($grpc.ServiceCall $call,
      $async.Future<$1.DisconnectRequest> $request) async {
    return disconnect($call, await $request);
  }

  $async.Future<$1.DisconnectResponse> disconnect(
      $grpc.ServiceCall call, $1.DisconnectRequest request);

  $async.Future<$1.GetServerIdentityResponse> getServerIdentity_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.GetServerIdentityRequest> $request) async {
    return getServerIdentity($call, await $request);
  }

  $async.Future<$1.GetServerIdentityResponse> getServerIdentity(
      $grpc.ServiceCall call, $1.GetServerIdentityRequest request);

  $async.Future<$1.TrustServerIdentityResponse> trustServerIdentity_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.TrustServerIdentityRequest> $request) async {
    return trustServerIdentity($call, await $request);
  }

  $async.Future<$1.TrustServerIdentityResponse> trustServerIdentity(
      $grpc.ServiceCall call, $1.TrustServerIdentityRequest request);

  $async.Future<$1.LogoutResponse> logout_Pre(
      $grpc.ServiceCall $call, $async.Future<$1.LogoutRequest> $request) async {
    return logout($call, await $request);
  }

  $async.Future<$1.LogoutResponse> logout(
      $grpc.ServiceCall call, $1.LogoutRequest request);

  $async.Future<$1.ForgetLocalEnrollmentResponse> forgetLocalEnrollment_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.ForgetLocalEnrollmentRequest> $request) async {
    return forgetLocalEnrollment($call, await $request);
  }

  $async.Future<$1.ForgetLocalEnrollmentResponse> forgetLocalEnrollment(
      $grpc.ServiceCall call, $1.ForgetLocalEnrollmentRequest request);

  $async.Future<$1.ListNetworksResponse> listNetworks_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.ListNetworksRequest> $request) async {
    return listNetworks($call, await $request);
  }

  $async.Future<$1.ListNetworksResponse> listNetworks(
      $grpc.ServiceCall call, $1.ListNetworksRequest request);

  $async.Future<$1.SelectNetworkResponse> selectNetwork_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.SelectNetworkRequest> $request) async {
    return selectNetwork($call, await $request);
  }

  $async.Future<$1.SelectNetworkResponse> selectNetwork(
      $grpc.ServiceCall call, $1.SelectNetworkRequest request);

  $async.Future<$1.ListPeersResponse> listPeers_Pre($grpc.ServiceCall $call,
      $async.Future<$1.ListPeersRequest> $request) async {
    return listPeers($call, await $request);
  }

  $async.Future<$1.ListPeersResponse> listPeers(
      $grpc.ServiceCall call, $1.ListPeersRequest request);

  $async.Future<$1.GetDiagnosticsResponse> getDiagnostics_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.GetDiagnosticsRequest> $request) async {
    return getDiagnostics($call, await $request);
  }

  $async.Future<$1.GetDiagnosticsResponse> getDiagnostics(
      $grpc.ServiceCall call, $1.GetDiagnosticsRequest request);

  $async.Future<$1.CreateDiagnosticsBundleResponse> createDiagnosticsBundle_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.CreateDiagnosticsBundleRequest> $request) async {
    return createDiagnosticsBundle($call, await $request);
  }

  $async.Future<$1.CreateDiagnosticsBundleResponse> createDiagnosticsBundle(
      $grpc.ServiceCall call, $1.CreateDiagnosticsBundleRequest request);

  $async.Future<$1.ReadDiagnosticsBundleResponse> readDiagnosticsBundle_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.ReadDiagnosticsBundleRequest> $request) async {
    return readDiagnosticsBundle($call, await $request);
  }

  $async.Future<$1.ReadDiagnosticsBundleResponse> readDiagnosticsBundle(
      $grpc.ServiceCall call, $1.ReadDiagnosticsBundleRequest request);

  $async.Future<$1.ListRecentLogsResponse> listRecentLogs_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.ListRecentLogsRequest> $request) async {
    return listRecentLogs($call, await $request);
  }

  $async.Future<$1.ListRecentLogsResponse> listRecentLogs(
      $grpc.ServiceCall call, $1.ListRecentLogsRequest request);

  $async.Future<$1.ListProfilesResponse> listProfiles_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.ListProfilesRequest> $request) async {
    return listProfiles($call, await $request);
  }

  $async.Future<$1.ListProfilesResponse> listProfiles(
      $grpc.ServiceCall call, $1.ListProfilesRequest request);

  $async.Future<$1.CreateProfileResponse> createProfile_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.CreateProfileRequest> $request) async {
    return createProfile($call, await $request);
  }

  $async.Future<$1.CreateProfileResponse> createProfile(
      $grpc.ServiceCall call, $1.CreateProfileRequest request);

  $async.Future<$1.SelectProfileResponse> selectProfile_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.SelectProfileRequest> $request) async {
    return selectProfile($call, await $request);
  }

  $async.Future<$1.SelectProfileResponse> selectProfile(
      $grpc.ServiceCall call, $1.SelectProfileRequest request);

  $async.Future<$1.RenameProfileResponse> renameProfile_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.RenameProfileRequest> $request) async {
    return renameProfile($call, await $request);
  }

  $async.Future<$1.RenameProfileResponse> renameProfile(
      $grpc.ServiceCall call, $1.RenameProfileRequest request);

  $async.Future<$1.RemoveProfileResponse> removeProfile_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.RemoveProfileRequest> $request) async {
    return removeProfile($call, await $request);
  }

  $async.Future<$1.RemoveProfileResponse> removeProfile(
      $grpc.ServiceCall call, $1.RemoveProfileRequest request);

  $async.Future<$1.GetSessionResponse> getSession_Pre($grpc.ServiceCall $call,
      $async.Future<$1.GetSessionRequest> $request) async {
    return getSession($call, await $request);
  }

  $async.Future<$1.GetSessionResponse> getSession(
      $grpc.ServiceCall call, $1.GetSessionRequest request);

  $async.Future<$1.StartSessionLoginResponse> startSessionLogin_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.StartSessionLoginRequest> $request) async {
    return startSessionLogin($call, await $request);
  }

  $async.Future<$1.StartSessionLoginResponse> startSessionLogin(
      $grpc.ServiceCall call, $1.StartSessionLoginRequest request);

  $async.Future<$1.GetSessionLoginResponse> getSessionLogin_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.GetSessionLoginRequest> $request) async {
    return getSessionLogin($call, await $request);
  }

  $async.Future<$1.GetSessionLoginResponse> getSessionLogin(
      $grpc.ServiceCall call, $1.GetSessionLoginRequest request);

  $async.Future<$1.ListExitNodesResponse> listExitNodes_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.ListExitNodesRequest> $request) async {
    return listExitNodes($call, await $request);
  }

  $async.Future<$1.ListExitNodesResponse> listExitNodes(
      $grpc.ServiceCall call, $1.ListExitNodesRequest request);

  $async.Future<$1.GetExitNodeResponse> getExitNode_Pre($grpc.ServiceCall $call,
      $async.Future<$1.GetExitNodeRequest> $request) async {
    return getExitNode($call, await $request);
  }

  $async.Future<$1.GetExitNodeResponse> getExitNode(
      $grpc.ServiceCall call, $1.GetExitNodeRequest request);

  $async.Future<$1.SelectExitNodeResponse> selectExitNode_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.SelectExitNodeRequest> $request) async {
    return selectExitNode($call, await $request);
  }

  $async.Future<$1.SelectExitNodeResponse> selectExitNode(
      $grpc.ServiceCall call, $1.SelectExitNodeRequest request);

  $async.Future<$1.ClearExitNodeResponse> clearExitNode_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.ClearExitNodeRequest> $request) async {
    return clearExitNode($call, await $request);
  }

  $async.Future<$1.ClearExitNodeResponse> clearExitNode(
      $grpc.ServiceCall call, $1.ClearExitNodeRequest request);

  $async.Future<$1.GetPreferencesResponse> getPreferences_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.GetPreferencesRequest> $request) async {
    return getPreferences($call, await $request);
  }

  $async.Future<$1.GetPreferencesResponse> getPreferences(
      $grpc.ServiceCall call, $1.GetPreferencesRequest request);

  $async.Future<$1.SetPreferencesResponse> setPreferences_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.SetPreferencesRequest> $request) async {
    return setPreferences($call, await $request);
  }

  $async.Future<$1.SetPreferencesResponse> setPreferences(
      $grpc.ServiceCall call, $1.SetPreferencesRequest request);

  $async.Future<$1.ResetPreferencesResponse> resetPreferences_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.ResetPreferencesRequest> $request) async {
    return resetPreferences($call, await $request);
  }

  $async.Future<$1.ResetPreferencesResponse> resetPreferences(
      $grpc.ServiceCall call, $1.ResetPreferencesRequest request);

  $async.Future<$1.ListManagedSettingsResponse> listManagedSettings_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.ListManagedSettingsRequest> $request) async {
    return listManagedSettings($call, await $request);
  }

  $async.Future<$1.ListManagedSettingsResponse> listManagedSettings(
      $grpc.ServiceCall call, $1.ListManagedSettingsRequest request);

  $async.Future<$1.ListResourcesResponse> listResources_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.ListResourcesRequest> $request) async {
    return listResources($call, await $request);
  }

  $async.Future<$1.ListResourcesResponse> listResources(
      $grpc.ServiceCall call, $1.ListResourcesRequest request);

  $async.Future<$1.SetResourceEnabledResponse> setResourceEnabled_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.SetResourceEnabledRequest> $request) async {
    return setResourceEnabled($call, await $request);
  }

  $async.Future<$1.SetResourceEnabledResponse> setResourceEnabled(
      $grpc.ServiceCall call, $1.SetResourceEnabledRequest request);

  $async.Future<$1.NotifyLifecycleResponse> notifyLifecycle_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.NotifyLifecycleRequest> $request) async {
    return notifyLifecycle($call, await $request);
  }

  $async.Future<$1.NotifyLifecycleResponse> notifyLifecycle(
      $grpc.ServiceCall call, $1.NotifyLifecycleRequest request);

  $async.Future<$1.GetUpdateInfoResponse> getUpdateInfo_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.GetUpdateInfoRequest> $request) async {
    return getUpdateInfo($call, await $request);
  }

  $async.Future<$1.GetUpdateInfoResponse> getUpdateInfo(
      $grpc.ServiceCall call, $1.GetUpdateInfoRequest request);

  $async.Future<$1.GetSupportInfoResponse> getSupportInfo_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.GetSupportInfoRequest> $request) async {
    return getSupportInfo($call, await $request);
  }

  $async.Future<$1.GetSupportInfoResponse> getSupportInfo(
      $grpc.ServiceCall call, $1.GetSupportInfoRequest request);

  $async.Future<$2.ListDashboardSpacesResponse> listDashboardSpaces_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.ListDashboardSpacesRequest> $request) async {
    return listDashboardSpaces($call, await $request);
  }

  $async.Future<$2.ListDashboardSpacesResponse> listDashboardSpaces(
      $grpc.ServiceCall call, $2.ListDashboardSpacesRequest request);

  $async.Future<$2.GetDashboardBoardResponse> getDashboardBoard_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.GetDashboardBoardRequest> $request) async {
    return getDashboardBoard($call, await $request);
  }

  $async.Future<$2.GetDashboardBoardResponse> getDashboardBoard(
      $grpc.ServiceCall call, $2.GetDashboardBoardRequest request);

  $async.Future<$2.ReplaceDashboardBoardResponse> replaceDashboardBoard_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.ReplaceDashboardBoardRequest> $request) async {
    return replaceDashboardBoard($call, await $request);
  }

  $async.Future<$2.ReplaceDashboardBoardResponse> replaceDashboardBoard(
      $grpc.ServiceCall call, $2.ReplaceDashboardBoardRequest request);
}

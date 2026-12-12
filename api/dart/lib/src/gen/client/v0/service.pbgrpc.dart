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

import 'dashboard.pb.dart' as $3;
import 'files.pb.dart' as $1;
import 'remote_access.pb.dart' as $0;
import 'service.pb.dart' as $2;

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

  $grpc.ResponseFuture<$0.ListRemoteAccessOptionsResponse>
      listRemoteAccessOptions(
    $0.ListRemoteAccessOptionsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listRemoteAccessOptions, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.PrepareRemoteAccessResponse> prepareRemoteAccess(
    $0.PrepareRemoteAccessRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$prepareRemoteAccess, request, options: options);
  }

  $grpc.ResponseFuture<$0.SubmitRemoteAccessCodeResponse>
      submitRemoteAccessCode(
    $0.SubmitRemoteAccessCodeRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$submitRemoteAccessCode, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.ActivateRemoteAccessResponse> activateRemoteAccess(
    $0.ActivateRemoteAccessRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$activateRemoteAccess, request, options: options);
  }

  $grpc.ResponseFuture<$0.GetRemoteAccessStateResponse> getRemoteAccessState(
    $0.GetRemoteAccessStateRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getRemoteAccessState, request, options: options);
  }

  $grpc.ResponseStream<$0.WatchRemoteAssistanceResponse> watchRemoteAssistance(
    $async.Stream<$0.WatchRemoteAssistanceRequest> request, {
    $grpc.CallOptions? options,
  }) {
    return $createStreamingCall(_$watchRemoteAssistance, request,
        options: options);
  }

  $grpc.ResponseStream<$0.OpenRemoteAccessStreamResponse>
      openRemoteAccessStream(
    $async.Stream<$0.OpenRemoteAccessStreamRequest> request, {
    $grpc.CallOptions? options,
  }) {
    return $createStreamingCall(_$openRemoteAccessStream, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.CloseRemoteAccessResponse> closeRemoteAccess(
    $0.CloseRemoteAccessRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$closeRemoteAccess, request, options: options);
  }

  /// File operations are always bound to the local OS owner and current profile.
  $grpc.ResponseFuture<$1.StartFileTransferResponse> startFileTransfer(
    $1.StartFileTransferRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$startFileTransfer, request, options: options);
  }

  $grpc.ResponseFuture<$1.AcceptFileTransferResponse> acceptFileTransfer(
    $1.AcceptFileTransferRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$acceptFileTransfer, request, options: options);
  }

  $grpc.ResponseFuture<$1.GetFileTransferResponse> getFileTransfer(
    $1.GetFileTransferRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getFileTransfer, request, options: options);
  }

  $grpc.ResponseFuture<$1.ListFileTransfersResponse> listFileTransfers(
    $1.ListFileTransfersRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listFileTransfers, request, options: options);
  }

  $grpc.ResponseFuture<$1.CancelFileTransferResponse> cancelFileTransfer(
    $1.CancelFileTransferRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$cancelFileTransfer, request, options: options);
  }

  $grpc.ResponseFuture<$1.SetSharedFolderGrantResponse> setSharedFolderGrant(
    $1.SetSharedFolderGrantRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$setSharedFolderGrant, request, options: options);
  }

  $grpc.ResponseFuture<$1.RevokeSharedFolderGrantResponse>
      revokeSharedFolderGrant(
    $1.RevokeSharedFolderGrantRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$revokeSharedFolderGrant, request,
        options: options);
  }

  $grpc.ResponseFuture<$1.ListSharedFolderGrantsResponse>
      listSharedFolderGrants(
    $1.ListSharedFolderGrantsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listSharedFolderGrants, request,
        options: options);
  }

  $grpc.ResponseFuture<$1.ListSharedFolderEntriesResponse>
      listSharedFolderEntries(
    $1.ListSharedFolderEntriesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listSharedFolderEntries, request,
        options: options);
  }

  $grpc.ResponseFuture<$1.StartSharedFileOperationResponse>
      startSharedFileOperation(
    $1.StartSharedFileOperationRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$startSharedFileOperation, request,
        options: options);
  }

  $grpc.ResponseFuture<$1.GetSharedFileResultResponse> getSharedFileResult(
    $1.GetSharedFileResultRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getSharedFileResult, request, options: options);
  }

  /// 006: native human session, active profile Network; listing is not a grant.
  $grpc.ResponseFuture<$2.ListNodeRevocationTargetsResponse>
      listNodeRevocationTargets(
    $2.ListNodeRevocationTargetsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listNodeRevocationTargets, request,
        options: options);
  }

  /// Persist the caller's command/target before dispatch. Exact replay keeps both.
  $grpc.ResponseFuture<$2.RevokeNodeAccessResponse> revokeNodeAccess(
    $2.RevokeNodeAccessRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$revokeNodeAccess, request, options: options);
  }

  /// Query the original caller-bound command, including after timeout/reopen.
  $grpc.ResponseFuture<$2.GetNodeRevocationResponse> getNodeRevocation(
    $2.GetNodeRevocationRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getNodeRevocation, request, options: options);
  }

  /// UF-04, UF-20, UF-22, UF-23: installed identity and caller-filtered capabilities.
  $grpc.ResponseFuture<$2.GetRuntimeInfoResponse> getRuntimeInfo(
    $2.GetRuntimeInfoRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getRuntimeInfo, request, options: options);
  }

  /// UF-04, UF-09: authoritative active-context snapshot.
  $grpc.ResponseFuture<$2.GetStatusResponse> getStatus(
    $2.GetStatusRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getStatus, request, options: options);
  }

  /// UF-04, UF-09, UF-15: snapshot first, then typed changes; no replay cursor.
  $grpc.ResponseStream<$2.WatchEventsResponse> watchEvents(
    $2.WatchEventsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createStreamingCall(
        _$watchEvents, $async.Stream.fromIterable([request]),
        options: options);
  }

  /// UF-03: initial unowned installation uses the ownership-claim exception.
  $grpc.ResponseFuture<$2.EnrollResponse> enroll(
    $2.EnrollRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$enroll, request, options: options);
  }

  /// 003: caller-bound persisted attempt; read by exactly one public selector.
  $grpc.ResponseFuture<$2.GetEnrollmentAttemptResponse> getEnrollmentAttempt(
    $2.GetEnrollmentAttemptRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getEnrollmentAttempt, request, options: options);
  }

  /// Only native-session-authorized Account/Network targets; listing is not a grant.
  $grpc.ResponseFuture<$2.ListEnrollmentTargetsResponse> listEnrollmentTargets(
    $2.ListEnrollmentTargetsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listEnrollmentTargets, request, options: options);
  }

  /// Reauthorize selected Account/Network before registration; no caller role field.
  $grpc.ResponseFuture<$2.SelectEnrollmentTargetResponse>
      selectEnrollmentTarget(
    $2.SelectEnrollmentTargetRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$selectEnrollmentTarget, request,
        options: options);
  }

  /// Stops waiting, not remote Node revocation; committed result wins a race.
  $grpc.ResponseFuture<$2.CancelEnrollmentAttemptResponse>
      cancelEnrollmentAttempt(
    $2.CancelEnrollmentAttemptRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$cancelEnrollmentAttempt, request,
        options: options);
  }

  /// UF-05: persist connected intent, then reconcile runtime.
  $grpc.ResponseFuture<$2.ConnectResponse> connect(
    $2.ConnectRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$connect, request, options: options);
  }

  /// UF-05: persist disconnected intent; retain registration.
  $grpc.ResponseFuture<$2.DisconnectResponse> disconnect(
    $2.DisconnectRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$disconnect, request, options: options);
  }

  /// UF-10: review announced and trusted identity for a profile.
  $grpc.ResponseFuture<$2.GetServerIdentityResponse> getServerIdentity(
    $2.GetServerIdentityRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getServerIdentity, request, options: options);
  }

  /// UF-10: fixed-purpose privileged trust, matching the current announcement.
  $grpc.ResponseFuture<$2.TrustServerIdentityResponse> trustServerIdentity(
    $2.TrustServerIdentityRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$trustServerIdentity, request, options: options);
  }

  /// UF-12: remote confirmation is required before deleting local registration.
  $grpc.ResponseFuture<$2.LogoutResponse> logout(
    $2.LogoutRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$logout, request, options: options);
  }

  /// UF-12: explicit local-only cleanup; never claims remote revocation.
  $grpc.ResponseFuture<$2.ForgetLocalEnrollmentResponse> forgetLocalEnrollment(
    $2.ForgetLocalEnrollmentRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$forgetLocalEnrollment, request, options: options);
  }

  /// UF-07: only already granted networks for this profile.
  $grpc.ResponseFuture<$2.ListNetworksResponse> listNetworks(
    $2.ListNetworksRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listNetworks, request, options: options);
  }

  /// UF-07: select an enrolled network by stable ID.
  $grpc.ResponseFuture<$2.SelectNetworkResponse> selectNetwork(
    $2.SelectNetworkRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$selectNetwork, request, options: options);
  }

  /// UF-06, UF-19: filtered peer search and path inspection.
  $grpc.ResponseFuture<$2.ListPeersResponse> listPeers(
    $2.ListPeersRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listPeers, request, options: options);
  }

  /// UF-11: bounded producer-redacted snapshot.
  $grpc.ResponseFuture<$2.GetDiagnosticsResponse> getDiagnostics(
    $2.GetDiagnosticsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getDiagnostics, request, options: options);
  }

  /// UF-11: local-only redacted archive, no upload or packet capture.
  $grpc.ResponseFuture<$2.CreateDiagnosticsBundleResponse>
      createDiagnosticsBundle(
    $2.CreateDiagnosticsBundleRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$createDiagnosticsBundle, request,
        options: options);
  }

  /// UF-11: caller-bound handle; bounded chunks, no filesystem path input.
  $grpc.ResponseFuture<$2.ReadDiagnosticsBundleResponse> readDiagnosticsBundle(
    $2.ReadDiagnosticsBundleRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$readDiagnosticsBundle, request, options: options);
  }

  /// UF-11: bounded redacted log entries.
  $grpc.ResponseFuture<$2.ListRecentLogsResponse> listRecentLogs(
    $2.ListRecentLogsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listRecentLogs, request, options: options);
  }

  /// UF-16: local owner profiles, one active at most.
  $grpc.ResponseFuture<$2.ListProfilesResponse> listProfiles(
    $2.ListProfilesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listProfiles, request, options: options);
  }

  /// UF-16: create empty context; enrollment is a separate explicit action.
  $grpc.ResponseFuture<$2.CreateProfileResponse> createProfile(
    $2.CreateProfileRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$createProfile, request, options: options);
  }

  /// UF-16: atomic context switch, report actual connection interruption.
  $grpc.ResponseFuture<$2.SelectProfileResponse> selectProfile(
    $2.SelectProfileRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$selectProfile, request, options: options);
  }

  /// UF-16: change display name only; identity and origin are immutable.
  $grpc.ResponseFuture<$2.RenameProfileResponse> renameProfile(
    $2.RenameProfileRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$renameProfile, request, options: options);
  }

  /// UF-16: only inactive profiles with no remaining registration/session.
  $grpc.ResponseFuture<$2.RemoveProfileResponse> removeProfile(
    $2.RemoveProfileRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$removeProfile, request, options: options);
  }

  /// UF-17: expiry, warning deadline and renewal availability.
  $grpc.ResponseFuture<$2.GetSessionResponse> getSession(
    $2.GetSessionRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getSession, request, options: options);
  }

  /// Explicit native reauthentication of the original registered user.
  /// Identity migration and recovery of a former registration are not supported.
  /// Never Enroll/Connect. Persist UUID and purpose before dispatch; an exact
  /// retry keeps one attempt, while a changed purpose conflicts.
  $grpc.ResponseFuture<$2.StartSessionLoginResponse> startSessionLogin(
    $2.StartSessionLoginRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$startSessionLogin, request, options: options);
  }

  /// Pure owner snapshot: no claim, mutation, remote I/O or worker wake.
  $grpc.ResponseFuture<$2.GetSessionLoginResponse> getSessionLogin(
    $2.GetSessionLoginRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getSessionLogin, request, options: options);
  }

  /// UF-08: list authorized consumer-side egress choices.
  $grpc.ResponseFuture<$2.ListExitNodesResponse> listExitNodes(
    $2.ListExitNodesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listExitNodes, request, options: options);
  }

  /// UF-08: requested/effective selection, LAN policy and apply outcome.
  $grpc.ResponseFuture<$2.GetExitNodeResponse> getExitNode(
    $2.GetExitNodeRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getExitNode, request, options: options);
  }

  /// UF-08: only an authorized catalog ID; never arbitrary routes.
  $grpc.ResponseFuture<$2.SelectExitNodeResponse> selectExitNode(
    $2.SelectExitNodeRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$selectExitNode, request, options: options);
  }

  /// UF-08: explicit removal of consumer-side egress selection.
  $grpc.ResponseFuture<$2.ClearExitNodeResponse> clearExitNode(
    $2.ClearExitNodeRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$clearExitNode, request, options: options);
  }

  /// UF-18, UF-21: effective values, user overrides and locks.
  $grpc.ResponseFuture<$2.GetPreferencesResponse> getPreferences(
    $2.GetPreferencesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getPreferences, request, options: options);
  }

  /// UF-18, UF-21: nonempty typed patch, all-or-nothing validation.
  $grpc.ResponseFuture<$2.SetPreferencesResponse> setPreferences(
    $2.SetPreferencesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$setPreferences, request, options: options);
  }

  /// UF-18, UF-21: remove named user overrides; managed values remain.
  $grpc.ResponseFuture<$2.ResetPreferencesResponse> resetPreferences(
    $2.ResetPreferencesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$resetPreferences, request, options: options);
  }

  /// UF-20: read-only effective runtime policy and next-action owner.
  $grpc.ResponseFuture<$2.ListManagedSettingsResponse> listManagedSettings(
    $2.ListManagedSettingsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listManagedSettings, request, options: options);
  }

  /// UF-19: granted catalog, availability, overlaps and local selection.
  $grpc.ResponseFuture<$2.ListResourcesResponse> listResources(
    $2.ListResourcesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listResources, request, options: options);
  }

  /// UF-19: local subset selection cannot expand backend authorization.
  $grpc.ResponseFuture<$2.SetResourceEnabledResponse> setResourceEnabled(
    $2.SetResourceEnabledRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$setResourceEnabled, request, options: options);
  }

  /// UF-21: explicit graceful UI quit only; OS lifecycle comes from runtime adapters.
  $grpc.ResponseFuture<$2.NotifyLifecycleResponse> notifyLifecycle(
    $2.NotifyLifecycleRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$notifyLifecycle, request, options: options);
  }

  /// UF-22: verified distribution projection and installed-pair compatibility.
  $grpc.ResponseFuture<$2.GetUpdateInfoResponse> getUpdateInfo(
    $2.GetUpdateInfoRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getUpdateInfo, request, options: options);
  }

  /// UF-23: validated product links and offline-help key.
  $grpc.ResponseFuture<$2.GetSupportInfoResponse> getSupportInfo(
    $2.GetSupportInfoRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getSupportInfo, request, options: options);
  }

  /// 016: OS owner and an existing native user session. No tunnel changes.
  $grpc.ResponseFuture<$3.ListDashboardSpacesResponse> listDashboardSpaces(
    $3.ListDashboardSpacesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listDashboardSpaces, request, options: options);
  }

  $grpc.ResponseFuture<$3.GetDashboardBoardResponse> getDashboardBoard(
    $3.GetDashboardBoardRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getDashboardBoard, request, options: options);
  }

  /// Server authorizes this Account and applies a single revision-bound replace.
  $grpc.ResponseFuture<$3.ReplaceDashboardBoardResponse> replaceDashboardBoard(
    $3.ReplaceDashboardBoardRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$replaceDashboardBoard, request, options: options);
  }

  // method descriptors

  static final _$listRemoteAccessOptions = $grpc.ClientMethod<
          $0.ListRemoteAccessOptionsRequest,
          $0.ListRemoteAccessOptionsResponse>(
      '/client.v0.ClientService/ListRemoteAccessOptions',
      ($0.ListRemoteAccessOptionsRequest value) => value.writeToBuffer(),
      $0.ListRemoteAccessOptionsResponse.fromBuffer);
  static final _$prepareRemoteAccess = $grpc.ClientMethod<
          $0.PrepareRemoteAccessRequest, $0.PrepareRemoteAccessResponse>(
      '/client.v0.ClientService/PrepareRemoteAccess',
      ($0.PrepareRemoteAccessRequest value) => value.writeToBuffer(),
      $0.PrepareRemoteAccessResponse.fromBuffer);
  static final _$submitRemoteAccessCode = $grpc.ClientMethod<
          $0.SubmitRemoteAccessCodeRequest, $0.SubmitRemoteAccessCodeResponse>(
      '/client.v0.ClientService/SubmitRemoteAccessCode',
      ($0.SubmitRemoteAccessCodeRequest value) => value.writeToBuffer(),
      $0.SubmitRemoteAccessCodeResponse.fromBuffer);
  static final _$activateRemoteAccess = $grpc.ClientMethod<
          $0.ActivateRemoteAccessRequest, $0.ActivateRemoteAccessResponse>(
      '/client.v0.ClientService/ActivateRemoteAccess',
      ($0.ActivateRemoteAccessRequest value) => value.writeToBuffer(),
      $0.ActivateRemoteAccessResponse.fromBuffer);
  static final _$getRemoteAccessState = $grpc.ClientMethod<
          $0.GetRemoteAccessStateRequest, $0.GetRemoteAccessStateResponse>(
      '/client.v0.ClientService/GetRemoteAccessState',
      ($0.GetRemoteAccessStateRequest value) => value.writeToBuffer(),
      $0.GetRemoteAccessStateResponse.fromBuffer);
  static final _$watchRemoteAssistance = $grpc.ClientMethod<
          $0.WatchRemoteAssistanceRequest, $0.WatchRemoteAssistanceResponse>(
      '/client.v0.ClientService/WatchRemoteAssistance',
      ($0.WatchRemoteAssistanceRequest value) => value.writeToBuffer(),
      $0.WatchRemoteAssistanceResponse.fromBuffer);
  static final _$openRemoteAccessStream = $grpc.ClientMethod<
          $0.OpenRemoteAccessStreamRequest, $0.OpenRemoteAccessStreamResponse>(
      '/client.v0.ClientService/OpenRemoteAccessStream',
      ($0.OpenRemoteAccessStreamRequest value) => value.writeToBuffer(),
      $0.OpenRemoteAccessStreamResponse.fromBuffer);
  static final _$closeRemoteAccess = $grpc.ClientMethod<
          $0.CloseRemoteAccessRequest, $0.CloseRemoteAccessResponse>(
      '/client.v0.ClientService/CloseRemoteAccess',
      ($0.CloseRemoteAccessRequest value) => value.writeToBuffer(),
      $0.CloseRemoteAccessResponse.fromBuffer);
  static final _$startFileTransfer = $grpc.ClientMethod<
          $1.StartFileTransferRequest, $1.StartFileTransferResponse>(
      '/client.v0.ClientService/StartFileTransfer',
      ($1.StartFileTransferRequest value) => value.writeToBuffer(),
      $1.StartFileTransferResponse.fromBuffer);
  static final _$acceptFileTransfer = $grpc.ClientMethod<
          $1.AcceptFileTransferRequest, $1.AcceptFileTransferResponse>(
      '/client.v0.ClientService/AcceptFileTransfer',
      ($1.AcceptFileTransferRequest value) => value.writeToBuffer(),
      $1.AcceptFileTransferResponse.fromBuffer);
  static final _$getFileTransfer =
      $grpc.ClientMethod<$1.GetFileTransferRequest, $1.GetFileTransferResponse>(
          '/client.v0.ClientService/GetFileTransfer',
          ($1.GetFileTransferRequest value) => value.writeToBuffer(),
          $1.GetFileTransferResponse.fromBuffer);
  static final _$listFileTransfers = $grpc.ClientMethod<
          $1.ListFileTransfersRequest, $1.ListFileTransfersResponse>(
      '/client.v0.ClientService/ListFileTransfers',
      ($1.ListFileTransfersRequest value) => value.writeToBuffer(),
      $1.ListFileTransfersResponse.fromBuffer);
  static final _$cancelFileTransfer = $grpc.ClientMethod<
          $1.CancelFileTransferRequest, $1.CancelFileTransferResponse>(
      '/client.v0.ClientService/CancelFileTransfer',
      ($1.CancelFileTransferRequest value) => value.writeToBuffer(),
      $1.CancelFileTransferResponse.fromBuffer);
  static final _$setSharedFolderGrant = $grpc.ClientMethod<
          $1.SetSharedFolderGrantRequest, $1.SetSharedFolderGrantResponse>(
      '/client.v0.ClientService/SetSharedFolderGrant',
      ($1.SetSharedFolderGrantRequest value) => value.writeToBuffer(),
      $1.SetSharedFolderGrantResponse.fromBuffer);
  static final _$revokeSharedFolderGrant = $grpc.ClientMethod<
          $1.RevokeSharedFolderGrantRequest,
          $1.RevokeSharedFolderGrantResponse>(
      '/client.v0.ClientService/RevokeSharedFolderGrant',
      ($1.RevokeSharedFolderGrantRequest value) => value.writeToBuffer(),
      $1.RevokeSharedFolderGrantResponse.fromBuffer);
  static final _$listSharedFolderGrants = $grpc.ClientMethod<
          $1.ListSharedFolderGrantsRequest, $1.ListSharedFolderGrantsResponse>(
      '/client.v0.ClientService/ListSharedFolderGrants',
      ($1.ListSharedFolderGrantsRequest value) => value.writeToBuffer(),
      $1.ListSharedFolderGrantsResponse.fromBuffer);
  static final _$listSharedFolderEntries = $grpc.ClientMethod<
          $1.ListSharedFolderEntriesRequest,
          $1.ListSharedFolderEntriesResponse>(
      '/client.v0.ClientService/ListSharedFolderEntries',
      ($1.ListSharedFolderEntriesRequest value) => value.writeToBuffer(),
      $1.ListSharedFolderEntriesResponse.fromBuffer);
  static final _$startSharedFileOperation = $grpc.ClientMethod<
          $1.StartSharedFileOperationRequest,
          $1.StartSharedFileOperationResponse>(
      '/client.v0.ClientService/StartSharedFileOperation',
      ($1.StartSharedFileOperationRequest value) => value.writeToBuffer(),
      $1.StartSharedFileOperationResponse.fromBuffer);
  static final _$getSharedFileResult = $grpc.ClientMethod<
          $1.GetSharedFileResultRequest, $1.GetSharedFileResultResponse>(
      '/client.v0.ClientService/GetSharedFileResult',
      ($1.GetSharedFileResultRequest value) => value.writeToBuffer(),
      $1.GetSharedFileResultResponse.fromBuffer);
  static final _$listNodeRevocationTargets = $grpc.ClientMethod<
          $2.ListNodeRevocationTargetsRequest,
          $2.ListNodeRevocationTargetsResponse>(
      '/client.v0.ClientService/ListNodeRevocationTargets',
      ($2.ListNodeRevocationTargetsRequest value) => value.writeToBuffer(),
      $2.ListNodeRevocationTargetsResponse.fromBuffer);
  static final _$revokeNodeAccess = $grpc.ClientMethod<
          $2.RevokeNodeAccessRequest, $2.RevokeNodeAccessResponse>(
      '/client.v0.ClientService/RevokeNodeAccess',
      ($2.RevokeNodeAccessRequest value) => value.writeToBuffer(),
      $2.RevokeNodeAccessResponse.fromBuffer);
  static final _$getNodeRevocation = $grpc.ClientMethod<
          $2.GetNodeRevocationRequest, $2.GetNodeRevocationResponse>(
      '/client.v0.ClientService/GetNodeRevocation',
      ($2.GetNodeRevocationRequest value) => value.writeToBuffer(),
      $2.GetNodeRevocationResponse.fromBuffer);
  static final _$getRuntimeInfo =
      $grpc.ClientMethod<$2.GetRuntimeInfoRequest, $2.GetRuntimeInfoResponse>(
          '/client.v0.ClientService/GetRuntimeInfo',
          ($2.GetRuntimeInfoRequest value) => value.writeToBuffer(),
          $2.GetRuntimeInfoResponse.fromBuffer);
  static final _$getStatus =
      $grpc.ClientMethod<$2.GetStatusRequest, $2.GetStatusResponse>(
          '/client.v0.ClientService/GetStatus',
          ($2.GetStatusRequest value) => value.writeToBuffer(),
          $2.GetStatusResponse.fromBuffer);
  static final _$watchEvents =
      $grpc.ClientMethod<$2.WatchEventsRequest, $2.WatchEventsResponse>(
          '/client.v0.ClientService/WatchEvents',
          ($2.WatchEventsRequest value) => value.writeToBuffer(),
          $2.WatchEventsResponse.fromBuffer);
  static final _$enroll =
      $grpc.ClientMethod<$2.EnrollRequest, $2.EnrollResponse>(
          '/client.v0.ClientService/Enroll',
          ($2.EnrollRequest value) => value.writeToBuffer(),
          $2.EnrollResponse.fromBuffer);
  static final _$getEnrollmentAttempt = $grpc.ClientMethod<
          $2.GetEnrollmentAttemptRequest, $2.GetEnrollmentAttemptResponse>(
      '/client.v0.ClientService/GetEnrollmentAttempt',
      ($2.GetEnrollmentAttemptRequest value) => value.writeToBuffer(),
      $2.GetEnrollmentAttemptResponse.fromBuffer);
  static final _$listEnrollmentTargets = $grpc.ClientMethod<
          $2.ListEnrollmentTargetsRequest, $2.ListEnrollmentTargetsResponse>(
      '/client.v0.ClientService/ListEnrollmentTargets',
      ($2.ListEnrollmentTargetsRequest value) => value.writeToBuffer(),
      $2.ListEnrollmentTargetsResponse.fromBuffer);
  static final _$selectEnrollmentTarget = $grpc.ClientMethod<
          $2.SelectEnrollmentTargetRequest, $2.SelectEnrollmentTargetResponse>(
      '/client.v0.ClientService/SelectEnrollmentTarget',
      ($2.SelectEnrollmentTargetRequest value) => value.writeToBuffer(),
      $2.SelectEnrollmentTargetResponse.fromBuffer);
  static final _$cancelEnrollmentAttempt = $grpc.ClientMethod<
          $2.CancelEnrollmentAttemptRequest,
          $2.CancelEnrollmentAttemptResponse>(
      '/client.v0.ClientService/CancelEnrollmentAttempt',
      ($2.CancelEnrollmentAttemptRequest value) => value.writeToBuffer(),
      $2.CancelEnrollmentAttemptResponse.fromBuffer);
  static final _$connect =
      $grpc.ClientMethod<$2.ConnectRequest, $2.ConnectResponse>(
          '/client.v0.ClientService/Connect',
          ($2.ConnectRequest value) => value.writeToBuffer(),
          $2.ConnectResponse.fromBuffer);
  static final _$disconnect =
      $grpc.ClientMethod<$2.DisconnectRequest, $2.DisconnectResponse>(
          '/client.v0.ClientService/Disconnect',
          ($2.DisconnectRequest value) => value.writeToBuffer(),
          $2.DisconnectResponse.fromBuffer);
  static final _$getServerIdentity = $grpc.ClientMethod<
          $2.GetServerIdentityRequest, $2.GetServerIdentityResponse>(
      '/client.v0.ClientService/GetServerIdentity',
      ($2.GetServerIdentityRequest value) => value.writeToBuffer(),
      $2.GetServerIdentityResponse.fromBuffer);
  static final _$trustServerIdentity = $grpc.ClientMethod<
          $2.TrustServerIdentityRequest, $2.TrustServerIdentityResponse>(
      '/client.v0.ClientService/TrustServerIdentity',
      ($2.TrustServerIdentityRequest value) => value.writeToBuffer(),
      $2.TrustServerIdentityResponse.fromBuffer);
  static final _$logout =
      $grpc.ClientMethod<$2.LogoutRequest, $2.LogoutResponse>(
          '/client.v0.ClientService/Logout',
          ($2.LogoutRequest value) => value.writeToBuffer(),
          $2.LogoutResponse.fromBuffer);
  static final _$forgetLocalEnrollment = $grpc.ClientMethod<
          $2.ForgetLocalEnrollmentRequest, $2.ForgetLocalEnrollmentResponse>(
      '/client.v0.ClientService/ForgetLocalEnrollment',
      ($2.ForgetLocalEnrollmentRequest value) => value.writeToBuffer(),
      $2.ForgetLocalEnrollmentResponse.fromBuffer);
  static final _$listNetworks =
      $grpc.ClientMethod<$2.ListNetworksRequest, $2.ListNetworksResponse>(
          '/client.v0.ClientService/ListNetworks',
          ($2.ListNetworksRequest value) => value.writeToBuffer(),
          $2.ListNetworksResponse.fromBuffer);
  static final _$selectNetwork =
      $grpc.ClientMethod<$2.SelectNetworkRequest, $2.SelectNetworkResponse>(
          '/client.v0.ClientService/SelectNetwork',
          ($2.SelectNetworkRequest value) => value.writeToBuffer(),
          $2.SelectNetworkResponse.fromBuffer);
  static final _$listPeers =
      $grpc.ClientMethod<$2.ListPeersRequest, $2.ListPeersResponse>(
          '/client.v0.ClientService/ListPeers',
          ($2.ListPeersRequest value) => value.writeToBuffer(),
          $2.ListPeersResponse.fromBuffer);
  static final _$getDiagnostics =
      $grpc.ClientMethod<$2.GetDiagnosticsRequest, $2.GetDiagnosticsResponse>(
          '/client.v0.ClientService/GetDiagnostics',
          ($2.GetDiagnosticsRequest value) => value.writeToBuffer(),
          $2.GetDiagnosticsResponse.fromBuffer);
  static final _$createDiagnosticsBundle = $grpc.ClientMethod<
          $2.CreateDiagnosticsBundleRequest,
          $2.CreateDiagnosticsBundleResponse>(
      '/client.v0.ClientService/CreateDiagnosticsBundle',
      ($2.CreateDiagnosticsBundleRequest value) => value.writeToBuffer(),
      $2.CreateDiagnosticsBundleResponse.fromBuffer);
  static final _$readDiagnosticsBundle = $grpc.ClientMethod<
          $2.ReadDiagnosticsBundleRequest, $2.ReadDiagnosticsBundleResponse>(
      '/client.v0.ClientService/ReadDiagnosticsBundle',
      ($2.ReadDiagnosticsBundleRequest value) => value.writeToBuffer(),
      $2.ReadDiagnosticsBundleResponse.fromBuffer);
  static final _$listRecentLogs =
      $grpc.ClientMethod<$2.ListRecentLogsRequest, $2.ListRecentLogsResponse>(
          '/client.v0.ClientService/ListRecentLogs',
          ($2.ListRecentLogsRequest value) => value.writeToBuffer(),
          $2.ListRecentLogsResponse.fromBuffer);
  static final _$listProfiles =
      $grpc.ClientMethod<$2.ListProfilesRequest, $2.ListProfilesResponse>(
          '/client.v0.ClientService/ListProfiles',
          ($2.ListProfilesRequest value) => value.writeToBuffer(),
          $2.ListProfilesResponse.fromBuffer);
  static final _$createProfile =
      $grpc.ClientMethod<$2.CreateProfileRequest, $2.CreateProfileResponse>(
          '/client.v0.ClientService/CreateProfile',
          ($2.CreateProfileRequest value) => value.writeToBuffer(),
          $2.CreateProfileResponse.fromBuffer);
  static final _$selectProfile =
      $grpc.ClientMethod<$2.SelectProfileRequest, $2.SelectProfileResponse>(
          '/client.v0.ClientService/SelectProfile',
          ($2.SelectProfileRequest value) => value.writeToBuffer(),
          $2.SelectProfileResponse.fromBuffer);
  static final _$renameProfile =
      $grpc.ClientMethod<$2.RenameProfileRequest, $2.RenameProfileResponse>(
          '/client.v0.ClientService/RenameProfile',
          ($2.RenameProfileRequest value) => value.writeToBuffer(),
          $2.RenameProfileResponse.fromBuffer);
  static final _$removeProfile =
      $grpc.ClientMethod<$2.RemoveProfileRequest, $2.RemoveProfileResponse>(
          '/client.v0.ClientService/RemoveProfile',
          ($2.RemoveProfileRequest value) => value.writeToBuffer(),
          $2.RemoveProfileResponse.fromBuffer);
  static final _$getSession =
      $grpc.ClientMethod<$2.GetSessionRequest, $2.GetSessionResponse>(
          '/client.v0.ClientService/GetSession',
          ($2.GetSessionRequest value) => value.writeToBuffer(),
          $2.GetSessionResponse.fromBuffer);
  static final _$startSessionLogin = $grpc.ClientMethod<
          $2.StartSessionLoginRequest, $2.StartSessionLoginResponse>(
      '/client.v0.ClientService/StartSessionLogin',
      ($2.StartSessionLoginRequest value) => value.writeToBuffer(),
      $2.StartSessionLoginResponse.fromBuffer);
  static final _$getSessionLogin =
      $grpc.ClientMethod<$2.GetSessionLoginRequest, $2.GetSessionLoginResponse>(
          '/client.v0.ClientService/GetSessionLogin',
          ($2.GetSessionLoginRequest value) => value.writeToBuffer(),
          $2.GetSessionLoginResponse.fromBuffer);
  static final _$listExitNodes =
      $grpc.ClientMethod<$2.ListExitNodesRequest, $2.ListExitNodesResponse>(
          '/client.v0.ClientService/ListExitNodes',
          ($2.ListExitNodesRequest value) => value.writeToBuffer(),
          $2.ListExitNodesResponse.fromBuffer);
  static final _$getExitNode =
      $grpc.ClientMethod<$2.GetExitNodeRequest, $2.GetExitNodeResponse>(
          '/client.v0.ClientService/GetExitNode',
          ($2.GetExitNodeRequest value) => value.writeToBuffer(),
          $2.GetExitNodeResponse.fromBuffer);
  static final _$selectExitNode =
      $grpc.ClientMethod<$2.SelectExitNodeRequest, $2.SelectExitNodeResponse>(
          '/client.v0.ClientService/SelectExitNode',
          ($2.SelectExitNodeRequest value) => value.writeToBuffer(),
          $2.SelectExitNodeResponse.fromBuffer);
  static final _$clearExitNode =
      $grpc.ClientMethod<$2.ClearExitNodeRequest, $2.ClearExitNodeResponse>(
          '/client.v0.ClientService/ClearExitNode',
          ($2.ClearExitNodeRequest value) => value.writeToBuffer(),
          $2.ClearExitNodeResponse.fromBuffer);
  static final _$getPreferences =
      $grpc.ClientMethod<$2.GetPreferencesRequest, $2.GetPreferencesResponse>(
          '/client.v0.ClientService/GetPreferences',
          ($2.GetPreferencesRequest value) => value.writeToBuffer(),
          $2.GetPreferencesResponse.fromBuffer);
  static final _$setPreferences =
      $grpc.ClientMethod<$2.SetPreferencesRequest, $2.SetPreferencesResponse>(
          '/client.v0.ClientService/SetPreferences',
          ($2.SetPreferencesRequest value) => value.writeToBuffer(),
          $2.SetPreferencesResponse.fromBuffer);
  static final _$resetPreferences = $grpc.ClientMethod<
          $2.ResetPreferencesRequest, $2.ResetPreferencesResponse>(
      '/client.v0.ClientService/ResetPreferences',
      ($2.ResetPreferencesRequest value) => value.writeToBuffer(),
      $2.ResetPreferencesResponse.fromBuffer);
  static final _$listManagedSettings = $grpc.ClientMethod<
          $2.ListManagedSettingsRequest, $2.ListManagedSettingsResponse>(
      '/client.v0.ClientService/ListManagedSettings',
      ($2.ListManagedSettingsRequest value) => value.writeToBuffer(),
      $2.ListManagedSettingsResponse.fromBuffer);
  static final _$listResources =
      $grpc.ClientMethod<$2.ListResourcesRequest, $2.ListResourcesResponse>(
          '/client.v0.ClientService/ListResources',
          ($2.ListResourcesRequest value) => value.writeToBuffer(),
          $2.ListResourcesResponse.fromBuffer);
  static final _$setResourceEnabled = $grpc.ClientMethod<
          $2.SetResourceEnabledRequest, $2.SetResourceEnabledResponse>(
      '/client.v0.ClientService/SetResourceEnabled',
      ($2.SetResourceEnabledRequest value) => value.writeToBuffer(),
      $2.SetResourceEnabledResponse.fromBuffer);
  static final _$notifyLifecycle =
      $grpc.ClientMethod<$2.NotifyLifecycleRequest, $2.NotifyLifecycleResponse>(
          '/client.v0.ClientService/NotifyLifecycle',
          ($2.NotifyLifecycleRequest value) => value.writeToBuffer(),
          $2.NotifyLifecycleResponse.fromBuffer);
  static final _$getUpdateInfo =
      $grpc.ClientMethod<$2.GetUpdateInfoRequest, $2.GetUpdateInfoResponse>(
          '/client.v0.ClientService/GetUpdateInfo',
          ($2.GetUpdateInfoRequest value) => value.writeToBuffer(),
          $2.GetUpdateInfoResponse.fromBuffer);
  static final _$getSupportInfo =
      $grpc.ClientMethod<$2.GetSupportInfoRequest, $2.GetSupportInfoResponse>(
          '/client.v0.ClientService/GetSupportInfo',
          ($2.GetSupportInfoRequest value) => value.writeToBuffer(),
          $2.GetSupportInfoResponse.fromBuffer);
  static final _$listDashboardSpaces = $grpc.ClientMethod<
          $3.ListDashboardSpacesRequest, $3.ListDashboardSpacesResponse>(
      '/client.v0.ClientService/ListDashboardSpaces',
      ($3.ListDashboardSpacesRequest value) => value.writeToBuffer(),
      $3.ListDashboardSpacesResponse.fromBuffer);
  static final _$getDashboardBoard = $grpc.ClientMethod<
          $3.GetDashboardBoardRequest, $3.GetDashboardBoardResponse>(
      '/client.v0.ClientService/GetDashboardBoard',
      ($3.GetDashboardBoardRequest value) => value.writeToBuffer(),
      $3.GetDashboardBoardResponse.fromBuffer);
  static final _$replaceDashboardBoard = $grpc.ClientMethod<
          $3.ReplaceDashboardBoardRequest, $3.ReplaceDashboardBoardResponse>(
      '/client.v0.ClientService/ReplaceDashboardBoard',
      ($3.ReplaceDashboardBoardRequest value) => value.writeToBuffer(),
      $3.ReplaceDashboardBoardResponse.fromBuffer);
}

@$pb.GrpcServiceName('client.v0.ClientService')
abstract class ClientServiceBase extends $grpc.Service {
  $core.String get $name => 'client.v0.ClientService';

  ClientServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.ListRemoteAccessOptionsRequest,
            $0.ListRemoteAccessOptionsResponse>(
        'ListRemoteAccessOptions',
        listRemoteAccessOptions_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListRemoteAccessOptionsRequest.fromBuffer(value),
        ($0.ListRemoteAccessOptionsResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.PrepareRemoteAccessRequest,
            $0.PrepareRemoteAccessResponse>(
        'PrepareRemoteAccess',
        prepareRemoteAccess_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.PrepareRemoteAccessRequest.fromBuffer(value),
        ($0.PrepareRemoteAccessResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.SubmitRemoteAccessCodeRequest,
            $0.SubmitRemoteAccessCodeResponse>(
        'SubmitRemoteAccessCode',
        submitRemoteAccessCode_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.SubmitRemoteAccessCodeRequest.fromBuffer(value),
        ($0.SubmitRemoteAccessCodeResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ActivateRemoteAccessRequest,
            $0.ActivateRemoteAccessResponse>(
        'ActivateRemoteAccess',
        activateRemoteAccess_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ActivateRemoteAccessRequest.fromBuffer(value),
        ($0.ActivateRemoteAccessResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.GetRemoteAccessStateRequest,
            $0.GetRemoteAccessStateResponse>(
        'GetRemoteAccessState',
        getRemoteAccessState_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.GetRemoteAccessStateRequest.fromBuffer(value),
        ($0.GetRemoteAccessStateResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.WatchRemoteAssistanceRequest,
            $0.WatchRemoteAssistanceResponse>(
        'WatchRemoteAssistance',
        watchRemoteAssistance,
        true,
        true,
        ($core.List<$core.int> value) =>
            $0.WatchRemoteAssistanceRequest.fromBuffer(value),
        ($0.WatchRemoteAssistanceResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.OpenRemoteAccessStreamRequest,
            $0.OpenRemoteAccessStreamResponse>(
        'OpenRemoteAccessStream',
        openRemoteAccessStream,
        true,
        true,
        ($core.List<$core.int> value) =>
            $0.OpenRemoteAccessStreamRequest.fromBuffer(value),
        ($0.OpenRemoteAccessStreamResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.CloseRemoteAccessRequest,
            $0.CloseRemoteAccessResponse>(
        'CloseRemoteAccess',
        closeRemoteAccess_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.CloseRemoteAccessRequest.fromBuffer(value),
        ($0.CloseRemoteAccessResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.StartFileTransferRequest,
            $1.StartFileTransferResponse>(
        'StartFileTransfer',
        startFileTransfer_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.StartFileTransferRequest.fromBuffer(value),
        ($1.StartFileTransferResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.AcceptFileTransferRequest,
            $1.AcceptFileTransferResponse>(
        'AcceptFileTransfer',
        acceptFileTransfer_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.AcceptFileTransferRequest.fromBuffer(value),
        ($1.AcceptFileTransferResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.GetFileTransferRequest,
            $1.GetFileTransferResponse>(
        'GetFileTransfer',
        getFileTransfer_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.GetFileTransferRequest.fromBuffer(value),
        ($1.GetFileTransferResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.ListFileTransfersRequest,
            $1.ListFileTransfersResponse>(
        'ListFileTransfers',
        listFileTransfers_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.ListFileTransfersRequest.fromBuffer(value),
        ($1.ListFileTransfersResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.CancelFileTransferRequest,
            $1.CancelFileTransferResponse>(
        'CancelFileTransfer',
        cancelFileTransfer_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.CancelFileTransferRequest.fromBuffer(value),
        ($1.CancelFileTransferResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.SetSharedFolderGrantRequest,
            $1.SetSharedFolderGrantResponse>(
        'SetSharedFolderGrant',
        setSharedFolderGrant_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.SetSharedFolderGrantRequest.fromBuffer(value),
        ($1.SetSharedFolderGrantResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.RevokeSharedFolderGrantRequest,
            $1.RevokeSharedFolderGrantResponse>(
        'RevokeSharedFolderGrant',
        revokeSharedFolderGrant_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.RevokeSharedFolderGrantRequest.fromBuffer(value),
        ($1.RevokeSharedFolderGrantResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.ListSharedFolderGrantsRequest,
            $1.ListSharedFolderGrantsResponse>(
        'ListSharedFolderGrants',
        listSharedFolderGrants_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.ListSharedFolderGrantsRequest.fromBuffer(value),
        ($1.ListSharedFolderGrantsResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.ListSharedFolderEntriesRequest,
            $1.ListSharedFolderEntriesResponse>(
        'ListSharedFolderEntries',
        listSharedFolderEntries_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.ListSharedFolderEntriesRequest.fromBuffer(value),
        ($1.ListSharedFolderEntriesResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.StartSharedFileOperationRequest,
            $1.StartSharedFileOperationResponse>(
        'StartSharedFileOperation',
        startSharedFileOperation_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.StartSharedFileOperationRequest.fromBuffer(value),
        ($1.StartSharedFileOperationResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$1.GetSharedFileResultRequest,
            $1.GetSharedFileResultResponse>(
        'GetSharedFileResult',
        getSharedFileResult_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $1.GetSharedFileResultRequest.fromBuffer(value),
        ($1.GetSharedFileResultResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.ListNodeRevocationTargetsRequest,
            $2.ListNodeRevocationTargetsResponse>(
        'ListNodeRevocationTargets',
        listNodeRevocationTargets_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.ListNodeRevocationTargetsRequest.fromBuffer(value),
        ($2.ListNodeRevocationTargetsResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.RevokeNodeAccessRequest,
            $2.RevokeNodeAccessResponse>(
        'RevokeNodeAccess',
        revokeNodeAccess_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.RevokeNodeAccessRequest.fromBuffer(value),
        ($2.RevokeNodeAccessResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.GetNodeRevocationRequest,
            $2.GetNodeRevocationResponse>(
        'GetNodeRevocation',
        getNodeRevocation_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.GetNodeRevocationRequest.fromBuffer(value),
        ($2.GetNodeRevocationResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.GetRuntimeInfoRequest,
            $2.GetRuntimeInfoResponse>(
        'GetRuntimeInfo',
        getRuntimeInfo_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.GetRuntimeInfoRequest.fromBuffer(value),
        ($2.GetRuntimeInfoResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.GetStatusRequest, $2.GetStatusResponse>(
        'GetStatus',
        getStatus_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $2.GetStatusRequest.fromBuffer(value),
        ($2.GetStatusResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$2.WatchEventsRequest, $2.WatchEventsResponse>(
            'WatchEvents',
            watchEvents_Pre,
            false,
            true,
            ($core.List<$core.int> value) =>
                $2.WatchEventsRequest.fromBuffer(value),
            ($2.WatchEventsResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.EnrollRequest, $2.EnrollResponse>(
        'Enroll',
        enroll_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $2.EnrollRequest.fromBuffer(value),
        ($2.EnrollResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.GetEnrollmentAttemptRequest,
            $2.GetEnrollmentAttemptResponse>(
        'GetEnrollmentAttempt',
        getEnrollmentAttempt_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.GetEnrollmentAttemptRequest.fromBuffer(value),
        ($2.GetEnrollmentAttemptResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.ListEnrollmentTargetsRequest,
            $2.ListEnrollmentTargetsResponse>(
        'ListEnrollmentTargets',
        listEnrollmentTargets_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.ListEnrollmentTargetsRequest.fromBuffer(value),
        ($2.ListEnrollmentTargetsResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.SelectEnrollmentTargetRequest,
            $2.SelectEnrollmentTargetResponse>(
        'SelectEnrollmentTarget',
        selectEnrollmentTarget_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.SelectEnrollmentTargetRequest.fromBuffer(value),
        ($2.SelectEnrollmentTargetResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.CancelEnrollmentAttemptRequest,
            $2.CancelEnrollmentAttemptResponse>(
        'CancelEnrollmentAttempt',
        cancelEnrollmentAttempt_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.CancelEnrollmentAttemptRequest.fromBuffer(value),
        ($2.CancelEnrollmentAttemptResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.ConnectRequest, $2.ConnectResponse>(
        'Connect',
        connect_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $2.ConnectRequest.fromBuffer(value),
        ($2.ConnectResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.DisconnectRequest, $2.DisconnectResponse>(
        'Disconnect',
        disconnect_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $2.DisconnectRequest.fromBuffer(value),
        ($2.DisconnectResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.GetServerIdentityRequest,
            $2.GetServerIdentityResponse>(
        'GetServerIdentity',
        getServerIdentity_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.GetServerIdentityRequest.fromBuffer(value),
        ($2.GetServerIdentityResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.TrustServerIdentityRequest,
            $2.TrustServerIdentityResponse>(
        'TrustServerIdentity',
        trustServerIdentity_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.TrustServerIdentityRequest.fromBuffer(value),
        ($2.TrustServerIdentityResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.LogoutRequest, $2.LogoutResponse>(
        'Logout',
        logout_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $2.LogoutRequest.fromBuffer(value),
        ($2.LogoutResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.ForgetLocalEnrollmentRequest,
            $2.ForgetLocalEnrollmentResponse>(
        'ForgetLocalEnrollment',
        forgetLocalEnrollment_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.ForgetLocalEnrollmentRequest.fromBuffer(value),
        ($2.ForgetLocalEnrollmentResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$2.ListNetworksRequest, $2.ListNetworksResponse>(
            'ListNetworks',
            listNetworks_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $2.ListNetworksRequest.fromBuffer(value),
            ($2.ListNetworksResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$2.SelectNetworkRequest, $2.SelectNetworkResponse>(
            'SelectNetwork',
            selectNetwork_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $2.SelectNetworkRequest.fromBuffer(value),
            ($2.SelectNetworkResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.ListPeersRequest, $2.ListPeersResponse>(
        'ListPeers',
        listPeers_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $2.ListPeersRequest.fromBuffer(value),
        ($2.ListPeersResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.GetDiagnosticsRequest,
            $2.GetDiagnosticsResponse>(
        'GetDiagnostics',
        getDiagnostics_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.GetDiagnosticsRequest.fromBuffer(value),
        ($2.GetDiagnosticsResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.CreateDiagnosticsBundleRequest,
            $2.CreateDiagnosticsBundleResponse>(
        'CreateDiagnosticsBundle',
        createDiagnosticsBundle_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.CreateDiagnosticsBundleRequest.fromBuffer(value),
        ($2.CreateDiagnosticsBundleResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.ReadDiagnosticsBundleRequest,
            $2.ReadDiagnosticsBundleResponse>(
        'ReadDiagnosticsBundle',
        readDiagnosticsBundle_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.ReadDiagnosticsBundleRequest.fromBuffer(value),
        ($2.ReadDiagnosticsBundleResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.ListRecentLogsRequest,
            $2.ListRecentLogsResponse>(
        'ListRecentLogs',
        listRecentLogs_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.ListRecentLogsRequest.fromBuffer(value),
        ($2.ListRecentLogsResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$2.ListProfilesRequest, $2.ListProfilesResponse>(
            'ListProfiles',
            listProfiles_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $2.ListProfilesRequest.fromBuffer(value),
            ($2.ListProfilesResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$2.CreateProfileRequest, $2.CreateProfileResponse>(
            'CreateProfile',
            createProfile_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $2.CreateProfileRequest.fromBuffer(value),
            ($2.CreateProfileResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$2.SelectProfileRequest, $2.SelectProfileResponse>(
            'SelectProfile',
            selectProfile_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $2.SelectProfileRequest.fromBuffer(value),
            ($2.SelectProfileResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$2.RenameProfileRequest, $2.RenameProfileResponse>(
            'RenameProfile',
            renameProfile_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $2.RenameProfileRequest.fromBuffer(value),
            ($2.RenameProfileResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$2.RemoveProfileRequest, $2.RemoveProfileResponse>(
            'RemoveProfile',
            removeProfile_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $2.RemoveProfileRequest.fromBuffer(value),
            ($2.RemoveProfileResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.GetSessionRequest, $2.GetSessionResponse>(
        'GetSession',
        getSession_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $2.GetSessionRequest.fromBuffer(value),
        ($2.GetSessionResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.StartSessionLoginRequest,
            $2.StartSessionLoginResponse>(
        'StartSessionLogin',
        startSessionLogin_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.StartSessionLoginRequest.fromBuffer(value),
        ($2.StartSessionLoginResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.GetSessionLoginRequest,
            $2.GetSessionLoginResponse>(
        'GetSessionLogin',
        getSessionLogin_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.GetSessionLoginRequest.fromBuffer(value),
        ($2.GetSessionLoginResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$2.ListExitNodesRequest, $2.ListExitNodesResponse>(
            'ListExitNodes',
            listExitNodes_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $2.ListExitNodesRequest.fromBuffer(value),
            ($2.ListExitNodesResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$2.GetExitNodeRequest, $2.GetExitNodeResponse>(
            'GetExitNode',
            getExitNode_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $2.GetExitNodeRequest.fromBuffer(value),
            ($2.GetExitNodeResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.SelectExitNodeRequest,
            $2.SelectExitNodeResponse>(
        'SelectExitNode',
        selectExitNode_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.SelectExitNodeRequest.fromBuffer(value),
        ($2.SelectExitNodeResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$2.ClearExitNodeRequest, $2.ClearExitNodeResponse>(
            'ClearExitNode',
            clearExitNode_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $2.ClearExitNodeRequest.fromBuffer(value),
            ($2.ClearExitNodeResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.GetPreferencesRequest,
            $2.GetPreferencesResponse>(
        'GetPreferences',
        getPreferences_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.GetPreferencesRequest.fromBuffer(value),
        ($2.GetPreferencesResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.SetPreferencesRequest,
            $2.SetPreferencesResponse>(
        'SetPreferences',
        setPreferences_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.SetPreferencesRequest.fromBuffer(value),
        ($2.SetPreferencesResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.ResetPreferencesRequest,
            $2.ResetPreferencesResponse>(
        'ResetPreferences',
        resetPreferences_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.ResetPreferencesRequest.fromBuffer(value),
        ($2.ResetPreferencesResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.ListManagedSettingsRequest,
            $2.ListManagedSettingsResponse>(
        'ListManagedSettings',
        listManagedSettings_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.ListManagedSettingsRequest.fromBuffer(value),
        ($2.ListManagedSettingsResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$2.ListResourcesRequest, $2.ListResourcesResponse>(
            'ListResources',
            listResources_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $2.ListResourcesRequest.fromBuffer(value),
            ($2.ListResourcesResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.SetResourceEnabledRequest,
            $2.SetResourceEnabledResponse>(
        'SetResourceEnabled',
        setResourceEnabled_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.SetResourceEnabledRequest.fromBuffer(value),
        ($2.SetResourceEnabledResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.NotifyLifecycleRequest,
            $2.NotifyLifecycleResponse>(
        'NotifyLifecycle',
        notifyLifecycle_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.NotifyLifecycleRequest.fromBuffer(value),
        ($2.NotifyLifecycleResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$2.GetUpdateInfoRequest, $2.GetUpdateInfoResponse>(
            'GetUpdateInfo',
            getUpdateInfo_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $2.GetUpdateInfoRequest.fromBuffer(value),
            ($2.GetUpdateInfoResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$2.GetSupportInfoRequest,
            $2.GetSupportInfoResponse>(
        'GetSupportInfo',
        getSupportInfo_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $2.GetSupportInfoRequest.fromBuffer(value),
        ($2.GetSupportInfoResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$3.ListDashboardSpacesRequest,
            $3.ListDashboardSpacesResponse>(
        'ListDashboardSpaces',
        listDashboardSpaces_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $3.ListDashboardSpacesRequest.fromBuffer(value),
        ($3.ListDashboardSpacesResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$3.GetDashboardBoardRequest,
            $3.GetDashboardBoardResponse>(
        'GetDashboardBoard',
        getDashboardBoard_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $3.GetDashboardBoardRequest.fromBuffer(value),
        ($3.GetDashboardBoardResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$3.ReplaceDashboardBoardRequest,
            $3.ReplaceDashboardBoardResponse>(
        'ReplaceDashboardBoard',
        replaceDashboardBoard_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $3.ReplaceDashboardBoardRequest.fromBuffer(value),
        ($3.ReplaceDashboardBoardResponse value) => value.writeToBuffer()));
  }

  $async.Future<$0.ListRemoteAccessOptionsResponse> listRemoteAccessOptions_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListRemoteAccessOptionsRequest> $request) async {
    return listRemoteAccessOptions($call, await $request);
  }

  $async.Future<$0.ListRemoteAccessOptionsResponse> listRemoteAccessOptions(
      $grpc.ServiceCall call, $0.ListRemoteAccessOptionsRequest request);

  $async.Future<$0.PrepareRemoteAccessResponse> prepareRemoteAccess_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.PrepareRemoteAccessRequest> $request) async {
    return prepareRemoteAccess($call, await $request);
  }

  $async.Future<$0.PrepareRemoteAccessResponse> prepareRemoteAccess(
      $grpc.ServiceCall call, $0.PrepareRemoteAccessRequest request);

  $async.Future<$0.SubmitRemoteAccessCodeResponse> submitRemoteAccessCode_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.SubmitRemoteAccessCodeRequest> $request) async {
    return submitRemoteAccessCode($call, await $request);
  }

  $async.Future<$0.SubmitRemoteAccessCodeResponse> submitRemoteAccessCode(
      $grpc.ServiceCall call, $0.SubmitRemoteAccessCodeRequest request);

  $async.Future<$0.ActivateRemoteAccessResponse> activateRemoteAccess_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ActivateRemoteAccessRequest> $request) async {
    return activateRemoteAccess($call, await $request);
  }

  $async.Future<$0.ActivateRemoteAccessResponse> activateRemoteAccess(
      $grpc.ServiceCall call, $0.ActivateRemoteAccessRequest request);

  $async.Future<$0.GetRemoteAccessStateResponse> getRemoteAccessState_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.GetRemoteAccessStateRequest> $request) async {
    return getRemoteAccessState($call, await $request);
  }

  $async.Future<$0.GetRemoteAccessStateResponse> getRemoteAccessState(
      $grpc.ServiceCall call, $0.GetRemoteAccessStateRequest request);

  $async.Stream<$0.WatchRemoteAssistanceResponse> watchRemoteAssistance(
      $grpc.ServiceCall call,
      $async.Stream<$0.WatchRemoteAssistanceRequest> request);

  $async.Stream<$0.OpenRemoteAccessStreamResponse> openRemoteAccessStream(
      $grpc.ServiceCall call,
      $async.Stream<$0.OpenRemoteAccessStreamRequest> request);

  $async.Future<$0.CloseRemoteAccessResponse> closeRemoteAccess_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.CloseRemoteAccessRequest> $request) async {
    return closeRemoteAccess($call, await $request);
  }

  $async.Future<$0.CloseRemoteAccessResponse> closeRemoteAccess(
      $grpc.ServiceCall call, $0.CloseRemoteAccessRequest request);

  $async.Future<$1.StartFileTransferResponse> startFileTransfer_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.StartFileTransferRequest> $request) async {
    return startFileTransfer($call, await $request);
  }

  $async.Future<$1.StartFileTransferResponse> startFileTransfer(
      $grpc.ServiceCall call, $1.StartFileTransferRequest request);

  $async.Future<$1.AcceptFileTransferResponse> acceptFileTransfer_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.AcceptFileTransferRequest> $request) async {
    return acceptFileTransfer($call, await $request);
  }

  $async.Future<$1.AcceptFileTransferResponse> acceptFileTransfer(
      $grpc.ServiceCall call, $1.AcceptFileTransferRequest request);

  $async.Future<$1.GetFileTransferResponse> getFileTransfer_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.GetFileTransferRequest> $request) async {
    return getFileTransfer($call, await $request);
  }

  $async.Future<$1.GetFileTransferResponse> getFileTransfer(
      $grpc.ServiceCall call, $1.GetFileTransferRequest request);

  $async.Future<$1.ListFileTransfersResponse> listFileTransfers_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.ListFileTransfersRequest> $request) async {
    return listFileTransfers($call, await $request);
  }

  $async.Future<$1.ListFileTransfersResponse> listFileTransfers(
      $grpc.ServiceCall call, $1.ListFileTransfersRequest request);

  $async.Future<$1.CancelFileTransferResponse> cancelFileTransfer_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.CancelFileTransferRequest> $request) async {
    return cancelFileTransfer($call, await $request);
  }

  $async.Future<$1.CancelFileTransferResponse> cancelFileTransfer(
      $grpc.ServiceCall call, $1.CancelFileTransferRequest request);

  $async.Future<$1.SetSharedFolderGrantResponse> setSharedFolderGrant_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.SetSharedFolderGrantRequest> $request) async {
    return setSharedFolderGrant($call, await $request);
  }

  $async.Future<$1.SetSharedFolderGrantResponse> setSharedFolderGrant(
      $grpc.ServiceCall call, $1.SetSharedFolderGrantRequest request);

  $async.Future<$1.RevokeSharedFolderGrantResponse> revokeSharedFolderGrant_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.RevokeSharedFolderGrantRequest> $request) async {
    return revokeSharedFolderGrant($call, await $request);
  }

  $async.Future<$1.RevokeSharedFolderGrantResponse> revokeSharedFolderGrant(
      $grpc.ServiceCall call, $1.RevokeSharedFolderGrantRequest request);

  $async.Future<$1.ListSharedFolderGrantsResponse> listSharedFolderGrants_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.ListSharedFolderGrantsRequest> $request) async {
    return listSharedFolderGrants($call, await $request);
  }

  $async.Future<$1.ListSharedFolderGrantsResponse> listSharedFolderGrants(
      $grpc.ServiceCall call, $1.ListSharedFolderGrantsRequest request);

  $async.Future<$1.ListSharedFolderEntriesResponse> listSharedFolderEntries_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.ListSharedFolderEntriesRequest> $request) async {
    return listSharedFolderEntries($call, await $request);
  }

  $async.Future<$1.ListSharedFolderEntriesResponse> listSharedFolderEntries(
      $grpc.ServiceCall call, $1.ListSharedFolderEntriesRequest request);

  $async.Future<$1.StartSharedFileOperationResponse>
      startSharedFileOperation_Pre($grpc.ServiceCall $call,
          $async.Future<$1.StartSharedFileOperationRequest> $request) async {
    return startSharedFileOperation($call, await $request);
  }

  $async.Future<$1.StartSharedFileOperationResponse> startSharedFileOperation(
      $grpc.ServiceCall call, $1.StartSharedFileOperationRequest request);

  $async.Future<$1.GetSharedFileResultResponse> getSharedFileResult_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$1.GetSharedFileResultRequest> $request) async {
    return getSharedFileResult($call, await $request);
  }

  $async.Future<$1.GetSharedFileResultResponse> getSharedFileResult(
      $grpc.ServiceCall call, $1.GetSharedFileResultRequest request);

  $async.Future<$2.ListNodeRevocationTargetsResponse>
      listNodeRevocationTargets_Pre($grpc.ServiceCall $call,
          $async.Future<$2.ListNodeRevocationTargetsRequest> $request) async {
    return listNodeRevocationTargets($call, await $request);
  }

  $async.Future<$2.ListNodeRevocationTargetsResponse> listNodeRevocationTargets(
      $grpc.ServiceCall call, $2.ListNodeRevocationTargetsRequest request);

  $async.Future<$2.RevokeNodeAccessResponse> revokeNodeAccess_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.RevokeNodeAccessRequest> $request) async {
    return revokeNodeAccess($call, await $request);
  }

  $async.Future<$2.RevokeNodeAccessResponse> revokeNodeAccess(
      $grpc.ServiceCall call, $2.RevokeNodeAccessRequest request);

  $async.Future<$2.GetNodeRevocationResponse> getNodeRevocation_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.GetNodeRevocationRequest> $request) async {
    return getNodeRevocation($call, await $request);
  }

  $async.Future<$2.GetNodeRevocationResponse> getNodeRevocation(
      $grpc.ServiceCall call, $2.GetNodeRevocationRequest request);

  $async.Future<$2.GetRuntimeInfoResponse> getRuntimeInfo_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.GetRuntimeInfoRequest> $request) async {
    return getRuntimeInfo($call, await $request);
  }

  $async.Future<$2.GetRuntimeInfoResponse> getRuntimeInfo(
      $grpc.ServiceCall call, $2.GetRuntimeInfoRequest request);

  $async.Future<$2.GetStatusResponse> getStatus_Pre($grpc.ServiceCall $call,
      $async.Future<$2.GetStatusRequest> $request) async {
    return getStatus($call, await $request);
  }

  $async.Future<$2.GetStatusResponse> getStatus(
      $grpc.ServiceCall call, $2.GetStatusRequest request);

  $async.Stream<$2.WatchEventsResponse> watchEvents_Pre($grpc.ServiceCall $call,
      $async.Future<$2.WatchEventsRequest> $request) async* {
    yield* watchEvents($call, await $request);
  }

  $async.Stream<$2.WatchEventsResponse> watchEvents(
      $grpc.ServiceCall call, $2.WatchEventsRequest request);

  $async.Future<$2.EnrollResponse> enroll_Pre(
      $grpc.ServiceCall $call, $async.Future<$2.EnrollRequest> $request) async {
    return enroll($call, await $request);
  }

  $async.Future<$2.EnrollResponse> enroll(
      $grpc.ServiceCall call, $2.EnrollRequest request);

  $async.Future<$2.GetEnrollmentAttemptResponse> getEnrollmentAttempt_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.GetEnrollmentAttemptRequest> $request) async {
    return getEnrollmentAttempt($call, await $request);
  }

  $async.Future<$2.GetEnrollmentAttemptResponse> getEnrollmentAttempt(
      $grpc.ServiceCall call, $2.GetEnrollmentAttemptRequest request);

  $async.Future<$2.ListEnrollmentTargetsResponse> listEnrollmentTargets_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.ListEnrollmentTargetsRequest> $request) async {
    return listEnrollmentTargets($call, await $request);
  }

  $async.Future<$2.ListEnrollmentTargetsResponse> listEnrollmentTargets(
      $grpc.ServiceCall call, $2.ListEnrollmentTargetsRequest request);

  $async.Future<$2.SelectEnrollmentTargetResponse> selectEnrollmentTarget_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.SelectEnrollmentTargetRequest> $request) async {
    return selectEnrollmentTarget($call, await $request);
  }

  $async.Future<$2.SelectEnrollmentTargetResponse> selectEnrollmentTarget(
      $grpc.ServiceCall call, $2.SelectEnrollmentTargetRequest request);

  $async.Future<$2.CancelEnrollmentAttemptResponse> cancelEnrollmentAttempt_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.CancelEnrollmentAttemptRequest> $request) async {
    return cancelEnrollmentAttempt($call, await $request);
  }

  $async.Future<$2.CancelEnrollmentAttemptResponse> cancelEnrollmentAttempt(
      $grpc.ServiceCall call, $2.CancelEnrollmentAttemptRequest request);

  $async.Future<$2.ConnectResponse> connect_Pre($grpc.ServiceCall $call,
      $async.Future<$2.ConnectRequest> $request) async {
    return connect($call, await $request);
  }

  $async.Future<$2.ConnectResponse> connect(
      $grpc.ServiceCall call, $2.ConnectRequest request);

  $async.Future<$2.DisconnectResponse> disconnect_Pre($grpc.ServiceCall $call,
      $async.Future<$2.DisconnectRequest> $request) async {
    return disconnect($call, await $request);
  }

  $async.Future<$2.DisconnectResponse> disconnect(
      $grpc.ServiceCall call, $2.DisconnectRequest request);

  $async.Future<$2.GetServerIdentityResponse> getServerIdentity_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.GetServerIdentityRequest> $request) async {
    return getServerIdentity($call, await $request);
  }

  $async.Future<$2.GetServerIdentityResponse> getServerIdentity(
      $grpc.ServiceCall call, $2.GetServerIdentityRequest request);

  $async.Future<$2.TrustServerIdentityResponse> trustServerIdentity_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.TrustServerIdentityRequest> $request) async {
    return trustServerIdentity($call, await $request);
  }

  $async.Future<$2.TrustServerIdentityResponse> trustServerIdentity(
      $grpc.ServiceCall call, $2.TrustServerIdentityRequest request);

  $async.Future<$2.LogoutResponse> logout_Pre(
      $grpc.ServiceCall $call, $async.Future<$2.LogoutRequest> $request) async {
    return logout($call, await $request);
  }

  $async.Future<$2.LogoutResponse> logout(
      $grpc.ServiceCall call, $2.LogoutRequest request);

  $async.Future<$2.ForgetLocalEnrollmentResponse> forgetLocalEnrollment_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.ForgetLocalEnrollmentRequest> $request) async {
    return forgetLocalEnrollment($call, await $request);
  }

  $async.Future<$2.ForgetLocalEnrollmentResponse> forgetLocalEnrollment(
      $grpc.ServiceCall call, $2.ForgetLocalEnrollmentRequest request);

  $async.Future<$2.ListNetworksResponse> listNetworks_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.ListNetworksRequest> $request) async {
    return listNetworks($call, await $request);
  }

  $async.Future<$2.ListNetworksResponse> listNetworks(
      $grpc.ServiceCall call, $2.ListNetworksRequest request);

  $async.Future<$2.SelectNetworkResponse> selectNetwork_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.SelectNetworkRequest> $request) async {
    return selectNetwork($call, await $request);
  }

  $async.Future<$2.SelectNetworkResponse> selectNetwork(
      $grpc.ServiceCall call, $2.SelectNetworkRequest request);

  $async.Future<$2.ListPeersResponse> listPeers_Pre($grpc.ServiceCall $call,
      $async.Future<$2.ListPeersRequest> $request) async {
    return listPeers($call, await $request);
  }

  $async.Future<$2.ListPeersResponse> listPeers(
      $grpc.ServiceCall call, $2.ListPeersRequest request);

  $async.Future<$2.GetDiagnosticsResponse> getDiagnostics_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.GetDiagnosticsRequest> $request) async {
    return getDiagnostics($call, await $request);
  }

  $async.Future<$2.GetDiagnosticsResponse> getDiagnostics(
      $grpc.ServiceCall call, $2.GetDiagnosticsRequest request);

  $async.Future<$2.CreateDiagnosticsBundleResponse> createDiagnosticsBundle_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.CreateDiagnosticsBundleRequest> $request) async {
    return createDiagnosticsBundle($call, await $request);
  }

  $async.Future<$2.CreateDiagnosticsBundleResponse> createDiagnosticsBundle(
      $grpc.ServiceCall call, $2.CreateDiagnosticsBundleRequest request);

  $async.Future<$2.ReadDiagnosticsBundleResponse> readDiagnosticsBundle_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.ReadDiagnosticsBundleRequest> $request) async {
    return readDiagnosticsBundle($call, await $request);
  }

  $async.Future<$2.ReadDiagnosticsBundleResponse> readDiagnosticsBundle(
      $grpc.ServiceCall call, $2.ReadDiagnosticsBundleRequest request);

  $async.Future<$2.ListRecentLogsResponse> listRecentLogs_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.ListRecentLogsRequest> $request) async {
    return listRecentLogs($call, await $request);
  }

  $async.Future<$2.ListRecentLogsResponse> listRecentLogs(
      $grpc.ServiceCall call, $2.ListRecentLogsRequest request);

  $async.Future<$2.ListProfilesResponse> listProfiles_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.ListProfilesRequest> $request) async {
    return listProfiles($call, await $request);
  }

  $async.Future<$2.ListProfilesResponse> listProfiles(
      $grpc.ServiceCall call, $2.ListProfilesRequest request);

  $async.Future<$2.CreateProfileResponse> createProfile_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.CreateProfileRequest> $request) async {
    return createProfile($call, await $request);
  }

  $async.Future<$2.CreateProfileResponse> createProfile(
      $grpc.ServiceCall call, $2.CreateProfileRequest request);

  $async.Future<$2.SelectProfileResponse> selectProfile_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.SelectProfileRequest> $request) async {
    return selectProfile($call, await $request);
  }

  $async.Future<$2.SelectProfileResponse> selectProfile(
      $grpc.ServiceCall call, $2.SelectProfileRequest request);

  $async.Future<$2.RenameProfileResponse> renameProfile_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.RenameProfileRequest> $request) async {
    return renameProfile($call, await $request);
  }

  $async.Future<$2.RenameProfileResponse> renameProfile(
      $grpc.ServiceCall call, $2.RenameProfileRequest request);

  $async.Future<$2.RemoveProfileResponse> removeProfile_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.RemoveProfileRequest> $request) async {
    return removeProfile($call, await $request);
  }

  $async.Future<$2.RemoveProfileResponse> removeProfile(
      $grpc.ServiceCall call, $2.RemoveProfileRequest request);

  $async.Future<$2.GetSessionResponse> getSession_Pre($grpc.ServiceCall $call,
      $async.Future<$2.GetSessionRequest> $request) async {
    return getSession($call, await $request);
  }

  $async.Future<$2.GetSessionResponse> getSession(
      $grpc.ServiceCall call, $2.GetSessionRequest request);

  $async.Future<$2.StartSessionLoginResponse> startSessionLogin_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.StartSessionLoginRequest> $request) async {
    return startSessionLogin($call, await $request);
  }

  $async.Future<$2.StartSessionLoginResponse> startSessionLogin(
      $grpc.ServiceCall call, $2.StartSessionLoginRequest request);

  $async.Future<$2.GetSessionLoginResponse> getSessionLogin_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.GetSessionLoginRequest> $request) async {
    return getSessionLogin($call, await $request);
  }

  $async.Future<$2.GetSessionLoginResponse> getSessionLogin(
      $grpc.ServiceCall call, $2.GetSessionLoginRequest request);

  $async.Future<$2.ListExitNodesResponse> listExitNodes_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.ListExitNodesRequest> $request) async {
    return listExitNodes($call, await $request);
  }

  $async.Future<$2.ListExitNodesResponse> listExitNodes(
      $grpc.ServiceCall call, $2.ListExitNodesRequest request);

  $async.Future<$2.GetExitNodeResponse> getExitNode_Pre($grpc.ServiceCall $call,
      $async.Future<$2.GetExitNodeRequest> $request) async {
    return getExitNode($call, await $request);
  }

  $async.Future<$2.GetExitNodeResponse> getExitNode(
      $grpc.ServiceCall call, $2.GetExitNodeRequest request);

  $async.Future<$2.SelectExitNodeResponse> selectExitNode_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.SelectExitNodeRequest> $request) async {
    return selectExitNode($call, await $request);
  }

  $async.Future<$2.SelectExitNodeResponse> selectExitNode(
      $grpc.ServiceCall call, $2.SelectExitNodeRequest request);

  $async.Future<$2.ClearExitNodeResponse> clearExitNode_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.ClearExitNodeRequest> $request) async {
    return clearExitNode($call, await $request);
  }

  $async.Future<$2.ClearExitNodeResponse> clearExitNode(
      $grpc.ServiceCall call, $2.ClearExitNodeRequest request);

  $async.Future<$2.GetPreferencesResponse> getPreferences_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.GetPreferencesRequest> $request) async {
    return getPreferences($call, await $request);
  }

  $async.Future<$2.GetPreferencesResponse> getPreferences(
      $grpc.ServiceCall call, $2.GetPreferencesRequest request);

  $async.Future<$2.SetPreferencesResponse> setPreferences_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.SetPreferencesRequest> $request) async {
    return setPreferences($call, await $request);
  }

  $async.Future<$2.SetPreferencesResponse> setPreferences(
      $grpc.ServiceCall call, $2.SetPreferencesRequest request);

  $async.Future<$2.ResetPreferencesResponse> resetPreferences_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.ResetPreferencesRequest> $request) async {
    return resetPreferences($call, await $request);
  }

  $async.Future<$2.ResetPreferencesResponse> resetPreferences(
      $grpc.ServiceCall call, $2.ResetPreferencesRequest request);

  $async.Future<$2.ListManagedSettingsResponse> listManagedSettings_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.ListManagedSettingsRequest> $request) async {
    return listManagedSettings($call, await $request);
  }

  $async.Future<$2.ListManagedSettingsResponse> listManagedSettings(
      $grpc.ServiceCall call, $2.ListManagedSettingsRequest request);

  $async.Future<$2.ListResourcesResponse> listResources_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.ListResourcesRequest> $request) async {
    return listResources($call, await $request);
  }

  $async.Future<$2.ListResourcesResponse> listResources(
      $grpc.ServiceCall call, $2.ListResourcesRequest request);

  $async.Future<$2.SetResourceEnabledResponse> setResourceEnabled_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.SetResourceEnabledRequest> $request) async {
    return setResourceEnabled($call, await $request);
  }

  $async.Future<$2.SetResourceEnabledResponse> setResourceEnabled(
      $grpc.ServiceCall call, $2.SetResourceEnabledRequest request);

  $async.Future<$2.NotifyLifecycleResponse> notifyLifecycle_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.NotifyLifecycleRequest> $request) async {
    return notifyLifecycle($call, await $request);
  }

  $async.Future<$2.NotifyLifecycleResponse> notifyLifecycle(
      $grpc.ServiceCall call, $2.NotifyLifecycleRequest request);

  $async.Future<$2.GetUpdateInfoResponse> getUpdateInfo_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.GetUpdateInfoRequest> $request) async {
    return getUpdateInfo($call, await $request);
  }

  $async.Future<$2.GetUpdateInfoResponse> getUpdateInfo(
      $grpc.ServiceCall call, $2.GetUpdateInfoRequest request);

  $async.Future<$2.GetSupportInfoResponse> getSupportInfo_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$2.GetSupportInfoRequest> $request) async {
    return getSupportInfo($call, await $request);
  }

  $async.Future<$2.GetSupportInfoResponse> getSupportInfo(
      $grpc.ServiceCall call, $2.GetSupportInfoRequest request);

  $async.Future<$3.ListDashboardSpacesResponse> listDashboardSpaces_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$3.ListDashboardSpacesRequest> $request) async {
    return listDashboardSpaces($call, await $request);
  }

  $async.Future<$3.ListDashboardSpacesResponse> listDashboardSpaces(
      $grpc.ServiceCall call, $3.ListDashboardSpacesRequest request);

  $async.Future<$3.GetDashboardBoardResponse> getDashboardBoard_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$3.GetDashboardBoardRequest> $request) async {
    return getDashboardBoard($call, await $request);
  }

  $async.Future<$3.GetDashboardBoardResponse> getDashboardBoard(
      $grpc.ServiceCall call, $3.GetDashboardBoardRequest request);

  $async.Future<$3.ReplaceDashboardBoardResponse> replaceDashboardBoard_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$3.ReplaceDashboardBoardRequest> $request) async {
    return replaceDashboardBoard($call, await $request);
  }

  $async.Future<$3.ReplaceDashboardBoardResponse> replaceDashboardBoard(
      $grpc.ServiceCall call, $3.ReplaceDashboardBoardRequest request);
}

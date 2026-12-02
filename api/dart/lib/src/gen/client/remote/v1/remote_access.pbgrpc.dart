// This is a generated file - do not edit.
//
// Generated from client/remote/v1/remote_access.proto.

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

import 'remote_access.pb.dart' as $0;

export 'remote_access.pb.dart';

/// Approved overlay only. Each session has one TLS 1.3 connection with
/// mutually proven registration keys, one bidirectional RPC and one target
/// socket. Coordinator authorizes the TLS exporter and both peer identities.
@$pb.GrpcServiceName('client.remote.v1.RemoteAccessPeerService')
class RemoteAccessPeerServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  RemoteAccessPeerServiceClient(super.channel,
      {super.options, super.interceptors});

  $grpc.ResponseStream<$0.ExchangeRemoteAccessResponse> exchangeRemoteAccess(
    $async.Stream<$0.ExchangeRemoteAccessRequest> request, {
    $grpc.CallOptions? options,
  }) {
    return $createStreamingCall(_$exchangeRemoteAccess, request,
        options: options);
  }

  // method descriptors

  static final _$exchangeRemoteAccess = $grpc.ClientMethod<
          $0.ExchangeRemoteAccessRequest, $0.ExchangeRemoteAccessResponse>(
      '/client.remote.v1.RemoteAccessPeerService/ExchangeRemoteAccess',
      ($0.ExchangeRemoteAccessRequest value) => value.writeToBuffer(),
      $0.ExchangeRemoteAccessResponse.fromBuffer);
}

@$pb.GrpcServiceName('client.remote.v1.RemoteAccessPeerService')
abstract class RemoteAccessPeerServiceBase extends $grpc.Service {
  $core.String get $name => 'client.remote.v1.RemoteAccessPeerService';

  RemoteAccessPeerServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.ExchangeRemoteAccessRequest,
            $0.ExchangeRemoteAccessResponse>(
        'ExchangeRemoteAccess',
        exchangeRemoteAccess,
        true,
        true,
        ($core.List<$core.int> value) =>
            $0.ExchangeRemoteAccessRequest.fromBuffer(value),
        ($0.ExchangeRemoteAccessResponse value) => value.writeToBuffer()));
  }

  $async.Stream<$0.ExchangeRemoteAccessResponse> exchangeRemoteAccess(
      $grpc.ServiceCall call,
      $async.Stream<$0.ExchangeRemoteAccessRequest> request);
}

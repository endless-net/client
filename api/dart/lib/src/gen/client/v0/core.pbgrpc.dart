// This is a generated file - do not edit.
//
// Generated from client/v0/core.proto.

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

import 'core.pb.dart' as $0;

export 'core.pb.dart';

@$pb.GrpcServiceName('client.v0.CoreService')
class CoreServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  CoreServiceClient(super.channel, {super.options, super.interceptors});

  /// One authenticated handler registration and at most one offer per channel.
  /// Never substitute a socket or another handler after a refusal or disconnect.
  $grpc.ResponseStream<$0.ServeResponse> serve(
    $async.Stream<$0.ServeRequest> request, {
    $grpc.CallOptions? options,
  }) {
    return $createStreamingCall(_$serve, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListDeviceResourcesResponse> listDeviceResources(
    $0.ListDeviceResourcesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listDeviceResources, request, options: options);
  }

  $grpc.ResponseFuture<$0.BindLaunchResponse> bindLaunch(
    $0.BindLaunchRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$bindLaunch, request, options: options);
  }

  $grpc.ResponseFuture<$0.PrepareAccessResponse> prepareAccess(
    $0.PrepareAccessRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$prepareAccess, request, options: options);
  }

  $grpc.ResponseStream<$0.WatchAccessResponse> watchAccess(
    $0.WatchAccessRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createStreamingCall(
        _$watchAccess, $async.Stream.fromIterable([request]),
        options: options);
  }

  $grpc.ResponseFuture<$0.GetConfirmationResponse> getConfirmation(
    $0.GetConfirmationRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getConfirmation, request, options: options);
  }

  $grpc.ResponseFuture<$0.ConfirmAccessResponse> confirmAccess(
    $0.ConfirmAccessRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$confirmAccess, request, options: options);
  }

  $grpc.ResponseStream<$0.OpenStreamResponse> openStream(
    $async.Stream<$0.OpenStreamRequest> request, {
    $grpc.CallOptions? options,
  }) {
    return $createStreamingCall(_$openStream, request, options: options);
  }

  $grpc.ResponseFuture<$0.CloseAccessResponse> closeAccess(
    $0.CloseAccessRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$closeAccess, request, options: options);
  }

  // method descriptors

  static final _$serve = $grpc.ClientMethod<$0.ServeRequest, $0.ServeResponse>(
      '/client.v0.CoreService/Serve',
      ($0.ServeRequest value) => value.writeToBuffer(),
      $0.ServeResponse.fromBuffer);
  static final _$listDeviceResources = $grpc.ClientMethod<
          $0.ListDeviceResourcesRequest, $0.ListDeviceResourcesResponse>(
      '/client.v0.CoreService/ListDeviceResources',
      ($0.ListDeviceResourcesRequest value) => value.writeToBuffer(),
      $0.ListDeviceResourcesResponse.fromBuffer);
  static final _$bindLaunch =
      $grpc.ClientMethod<$0.BindLaunchRequest, $0.BindLaunchResponse>(
          '/client.v0.CoreService/BindLaunch',
          ($0.BindLaunchRequest value) => value.writeToBuffer(),
          $0.BindLaunchResponse.fromBuffer);
  static final _$prepareAccess =
      $grpc.ClientMethod<$0.PrepareAccessRequest, $0.PrepareAccessResponse>(
          '/client.v0.CoreService/PrepareAccess',
          ($0.PrepareAccessRequest value) => value.writeToBuffer(),
          $0.PrepareAccessResponse.fromBuffer);
  static final _$watchAccess =
      $grpc.ClientMethod<$0.WatchAccessRequest, $0.WatchAccessResponse>(
          '/client.v0.CoreService/WatchAccess',
          ($0.WatchAccessRequest value) => value.writeToBuffer(),
          $0.WatchAccessResponse.fromBuffer);
  static final _$getConfirmation =
      $grpc.ClientMethod<$0.GetConfirmationRequest, $0.GetConfirmationResponse>(
          '/client.v0.CoreService/GetConfirmation',
          ($0.GetConfirmationRequest value) => value.writeToBuffer(),
          $0.GetConfirmationResponse.fromBuffer);
  static final _$confirmAccess =
      $grpc.ClientMethod<$0.ConfirmAccessRequest, $0.ConfirmAccessResponse>(
          '/client.v0.CoreService/ConfirmAccess',
          ($0.ConfirmAccessRequest value) => value.writeToBuffer(),
          $0.ConfirmAccessResponse.fromBuffer);
  static final _$openStream =
      $grpc.ClientMethod<$0.OpenStreamRequest, $0.OpenStreamResponse>(
          '/client.v0.CoreService/OpenStream',
          ($0.OpenStreamRequest value) => value.writeToBuffer(),
          $0.OpenStreamResponse.fromBuffer);
  static final _$closeAccess =
      $grpc.ClientMethod<$0.CloseAccessRequest, $0.CloseAccessResponse>(
          '/client.v0.CoreService/CloseAccess',
          ($0.CloseAccessRequest value) => value.writeToBuffer(),
          $0.CloseAccessResponse.fromBuffer);
}

@$pb.GrpcServiceName('client.v0.CoreService')
abstract class CoreServiceBase extends $grpc.Service {
  $core.String get $name => 'client.v0.CoreService';

  CoreServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.ServeRequest, $0.ServeResponse>(
        'Serve',
        serve,
        true,
        true,
        ($core.List<$core.int> value) => $0.ServeRequest.fromBuffer(value),
        ($0.ServeResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListDeviceResourcesRequest,
            $0.ListDeviceResourcesResponse>(
        'ListDeviceResources',
        listDeviceResources_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListDeviceResourcesRequest.fromBuffer(value),
        ($0.ListDeviceResourcesResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.BindLaunchRequest, $0.BindLaunchResponse>(
        'BindLaunch',
        bindLaunch_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $0.BindLaunchRequest.fromBuffer(value),
        ($0.BindLaunchResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.PrepareAccessRequest, $0.PrepareAccessResponse>(
            'PrepareAccess',
            prepareAccess_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.PrepareAccessRequest.fromBuffer(value),
            ($0.PrepareAccessResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.WatchAccessRequest, $0.WatchAccessResponse>(
            'WatchAccess',
            watchAccess_Pre,
            false,
            true,
            ($core.List<$core.int> value) =>
                $0.WatchAccessRequest.fromBuffer(value),
            ($0.WatchAccessResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.GetConfirmationRequest,
            $0.GetConfirmationResponse>(
        'GetConfirmation',
        getConfirmation_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.GetConfirmationRequest.fromBuffer(value),
        ($0.GetConfirmationResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.ConfirmAccessRequest, $0.ConfirmAccessResponse>(
            'ConfirmAccess',
            confirmAccess_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.ConfirmAccessRequest.fromBuffer(value),
            ($0.ConfirmAccessResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.OpenStreamRequest, $0.OpenStreamResponse>(
        'OpenStream',
        openStream,
        true,
        true,
        ($core.List<$core.int> value) => $0.OpenStreamRequest.fromBuffer(value),
        ($0.OpenStreamResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.CloseAccessRequest, $0.CloseAccessResponse>(
            'CloseAccess',
            closeAccess_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.CloseAccessRequest.fromBuffer(value),
            ($0.CloseAccessResponse value) => value.writeToBuffer()));
  }

  $async.Stream<$0.ServeResponse> serve(
      $grpc.ServiceCall call, $async.Stream<$0.ServeRequest> request);

  $async.Future<$0.ListDeviceResourcesResponse> listDeviceResources_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListDeviceResourcesRequest> $request) async {
    return listDeviceResources($call, await $request);
  }

  $async.Future<$0.ListDeviceResourcesResponse> listDeviceResources(
      $grpc.ServiceCall call, $0.ListDeviceResourcesRequest request);

  $async.Future<$0.BindLaunchResponse> bindLaunch_Pre($grpc.ServiceCall $call,
      $async.Future<$0.BindLaunchRequest> $request) async {
    return bindLaunch($call, await $request);
  }

  $async.Future<$0.BindLaunchResponse> bindLaunch(
      $grpc.ServiceCall call, $0.BindLaunchRequest request);

  $async.Future<$0.PrepareAccessResponse> prepareAccess_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.PrepareAccessRequest> $request) async {
    return prepareAccess($call, await $request);
  }

  $async.Future<$0.PrepareAccessResponse> prepareAccess(
      $grpc.ServiceCall call, $0.PrepareAccessRequest request);

  $async.Stream<$0.WatchAccessResponse> watchAccess_Pre($grpc.ServiceCall $call,
      $async.Future<$0.WatchAccessRequest> $request) async* {
    yield* watchAccess($call, await $request);
  }

  $async.Stream<$0.WatchAccessResponse> watchAccess(
      $grpc.ServiceCall call, $0.WatchAccessRequest request);

  $async.Future<$0.GetConfirmationResponse> getConfirmation_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.GetConfirmationRequest> $request) async {
    return getConfirmation($call, await $request);
  }

  $async.Future<$0.GetConfirmationResponse> getConfirmation(
      $grpc.ServiceCall call, $0.GetConfirmationRequest request);

  $async.Future<$0.ConfirmAccessResponse> confirmAccess_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ConfirmAccessRequest> $request) async {
    return confirmAccess($call, await $request);
  }

  $async.Future<$0.ConfirmAccessResponse> confirmAccess(
      $grpc.ServiceCall call, $0.ConfirmAccessRequest request);

  $async.Stream<$0.OpenStreamResponse> openStream(
      $grpc.ServiceCall call, $async.Stream<$0.OpenStreamRequest> request);

  $async.Future<$0.CloseAccessResponse> closeAccess_Pre($grpc.ServiceCall $call,
      $async.Future<$0.CloseAccessRequest> $request) async {
    return closeAccess($call, await $request);
  }

  $async.Future<$0.CloseAccessResponse> closeAccess(
      $grpc.ServiceCall call, $0.CloseAccessRequest request);
}

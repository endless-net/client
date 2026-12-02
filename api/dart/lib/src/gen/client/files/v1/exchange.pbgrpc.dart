// This is a generated file - do not edit.
//
// Generated from client/files/v1/exchange.proto.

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

import 'exchange.pb.dart' as $0;

export 'exchange.pb.dart';

/// Peer-only Connect service inside the permitted overlay, separate from
/// ClientService local IPC. TLS 1.3 with both endpoint keys pinned to the
/// Coordinator-authorized operation. Do not register on the control or IPC mux.
/// Every request binds the authenticated peer, action, grant revision, deadline
/// and operation. Stop open streams on revocation/expiry or lost live authority.
@$pb.GrpcServiceName('client.files.v1.FileExchangeService')
class FileExchangeServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  FileExchangeServiceClient(super.channel, {super.options, super.interceptors});

  $grpc.ResponseFuture<$0.OfferFileResponse> offerFile(
    $0.OfferFileRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$offerFile, request, options: options);
  }

  $grpc.ResponseFuture<$0.WriteFileResponse> writeFile(
    $async.Stream<$0.WriteFileRequest> request, {
    $grpc.CallOptions? options,
  }) {
    return $createStreamingCall(_$writeFile, request, options: options).single;
  }

  $grpc.ResponseStream<$0.ReadFileResponse> readFile(
    $0.ReadFileRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createStreamingCall(
        _$readFile, $async.Stream.fromIterable([request]),
        options: options);
  }

  $grpc.ResponseFuture<$0.BrowseFolderResponse> browseFolder(
    $0.BrowseFolderRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$browseFolder, request, options: options);
  }

  $grpc.ResponseFuture<$0.RenameFileResponse> renameFile(
    $0.RenameFileRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$renameFile, request, options: options);
  }

  $grpc.ResponseFuture<$0.DeleteFileResponse> deleteFile(
    $0.DeleteFileRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$deleteFile, request, options: options);
  }

  // method descriptors

  static final _$offerFile =
      $grpc.ClientMethod<$0.OfferFileRequest, $0.OfferFileResponse>(
          '/client.files.v1.FileExchangeService/OfferFile',
          ($0.OfferFileRequest value) => value.writeToBuffer(),
          $0.OfferFileResponse.fromBuffer);
  static final _$writeFile =
      $grpc.ClientMethod<$0.WriteFileRequest, $0.WriteFileResponse>(
          '/client.files.v1.FileExchangeService/WriteFile',
          ($0.WriteFileRequest value) => value.writeToBuffer(),
          $0.WriteFileResponse.fromBuffer);
  static final _$readFile =
      $grpc.ClientMethod<$0.ReadFileRequest, $0.ReadFileResponse>(
          '/client.files.v1.FileExchangeService/ReadFile',
          ($0.ReadFileRequest value) => value.writeToBuffer(),
          $0.ReadFileResponse.fromBuffer);
  static final _$browseFolder =
      $grpc.ClientMethod<$0.BrowseFolderRequest, $0.BrowseFolderResponse>(
          '/client.files.v1.FileExchangeService/BrowseFolder',
          ($0.BrowseFolderRequest value) => value.writeToBuffer(),
          $0.BrowseFolderResponse.fromBuffer);
  static final _$renameFile =
      $grpc.ClientMethod<$0.RenameFileRequest, $0.RenameFileResponse>(
          '/client.files.v1.FileExchangeService/RenameFile',
          ($0.RenameFileRequest value) => value.writeToBuffer(),
          $0.RenameFileResponse.fromBuffer);
  static final _$deleteFile =
      $grpc.ClientMethod<$0.DeleteFileRequest, $0.DeleteFileResponse>(
          '/client.files.v1.FileExchangeService/DeleteFile',
          ($0.DeleteFileRequest value) => value.writeToBuffer(),
          $0.DeleteFileResponse.fromBuffer);
}

@$pb.GrpcServiceName('client.files.v1.FileExchangeService')
abstract class FileExchangeServiceBase extends $grpc.Service {
  $core.String get $name => 'client.files.v1.FileExchangeService';

  FileExchangeServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.OfferFileRequest, $0.OfferFileResponse>(
        'OfferFile',
        offerFile_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $0.OfferFileRequest.fromBuffer(value),
        ($0.OfferFileResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.WriteFileRequest, $0.WriteFileResponse>(
        'WriteFile',
        writeFile,
        true,
        false,
        ($core.List<$core.int> value) => $0.WriteFileRequest.fromBuffer(value),
        ($0.WriteFileResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ReadFileRequest, $0.ReadFileResponse>(
        'ReadFile',
        readFile_Pre,
        false,
        true,
        ($core.List<$core.int> value) => $0.ReadFileRequest.fromBuffer(value),
        ($0.ReadFileResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.BrowseFolderRequest, $0.BrowseFolderResponse>(
            'BrowseFolder',
            browseFolder_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.BrowseFolderRequest.fromBuffer(value),
            ($0.BrowseFolderResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RenameFileRequest, $0.RenameFileResponse>(
        'RenameFile',
        renameFile_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $0.RenameFileRequest.fromBuffer(value),
        ($0.RenameFileResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.DeleteFileRequest, $0.DeleteFileResponse>(
        'DeleteFile',
        deleteFile_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $0.DeleteFileRequest.fromBuffer(value),
        ($0.DeleteFileResponse value) => value.writeToBuffer()));
  }

  $async.Future<$0.OfferFileResponse> offerFile_Pre($grpc.ServiceCall $call,
      $async.Future<$0.OfferFileRequest> $request) async {
    return offerFile($call, await $request);
  }

  $async.Future<$0.OfferFileResponse> offerFile(
      $grpc.ServiceCall call, $0.OfferFileRequest request);

  $async.Future<$0.WriteFileResponse> writeFile(
      $grpc.ServiceCall call, $async.Stream<$0.WriteFileRequest> request);

  $async.Stream<$0.ReadFileResponse> readFile_Pre($grpc.ServiceCall $call,
      $async.Future<$0.ReadFileRequest> $request) async* {
    yield* readFile($call, await $request);
  }

  $async.Stream<$0.ReadFileResponse> readFile(
      $grpc.ServiceCall call, $0.ReadFileRequest request);

  $async.Future<$0.BrowseFolderResponse> browseFolder_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.BrowseFolderRequest> $request) async {
    return browseFolder($call, await $request);
  }

  $async.Future<$0.BrowseFolderResponse> browseFolder(
      $grpc.ServiceCall call, $0.BrowseFolderRequest request);

  $async.Future<$0.RenameFileResponse> renameFile_Pre($grpc.ServiceCall $call,
      $async.Future<$0.RenameFileRequest> $request) async {
    return renameFile($call, await $request);
  }

  $async.Future<$0.RenameFileResponse> renameFile(
      $grpc.ServiceCall call, $0.RenameFileRequest request);

  $async.Future<$0.DeleteFileResponse> deleteFile_Pre($grpc.ServiceCall $call,
      $async.Future<$0.DeleteFileRequest> $request) async {
    return deleteFile($call, await $request);
  }

  $async.Future<$0.DeleteFileResponse> deleteFile(
      $grpc.ServiceCall call, $0.DeleteFileRequest request);
}

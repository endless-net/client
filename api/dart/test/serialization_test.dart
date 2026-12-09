import 'package:endlessnet_client_api/client_api.dart';
import 'package:fixnum/fixnum.dart';
import 'package:protobuf/protobuf.dart';
import 'package:test/test.dart';

void main() {
  test(
    'peer Direct evidence round trips independently of the selected path',
    () {
      final peer = PeerTransportStatus(
        peerId: 'peer',
        selectedPath: PathKind.PATH_KIND_RELAY,
        directAttempt: DirectAttemptObservation(
          attemptId: 'trial',
          receivedProbePort: 64012,
          confirmedReplyPort: 64012,
          encryptedExchange:
              DirectExchangeState.DIRECT_EXCHANGE_STATE_AWAITING_REPLY,
        ),
      );
      final copy = PeerTransportStatus.fromBuffer(peer.writeToBuffer());
      expect(copy, peer);
      expect(PeerTransportStatus().hasDirectAttempt(), isFalse);
    },
  );

  test('SSH and RDP retain the exact target and separate login from stop', () {
    for (final protocol in [
      RemoteAccessProtocol.REMOTE_ACCESS_PROTOCOL_SSH,
      RemoteAccessProtocol.REMOTE_ACCESS_PROTOCOL_RDP,
    ]) {
      final target = RemoteAccessTarget(
        accountId: 'account',
        networkId: 'network',
        nodeId: 'target',
        protocol: protocol,
        port: protocol == RemoteAccessProtocol.REMOTE_ACCESS_PROTOCOL_SSH
            ? 22
            : 3389,
      );
      final snapshot = RemoteAccessSnapshot(
        attemptId: 'attempt',
        target: target,
        targetServerName: 'host.example',
        phase: RemoteAccessPhase.REMOTE_ACCESS_PHASE_TARGET_LOGIN,
      );
      final restored = RemoteAccessSnapshot.fromBuffer(
        snapshot.writeToBuffer(),
      );
      expect(restored.target, target);
      expect(restored.targetServerName, 'host.example');
      expect(
        restored.phase,
        RemoteAccessPhase.REMOTE_ACCESS_PHASE_TARGET_LOGIN,
      );
      expect(restored.hasStopConfirmedAt(), isFalse);
    }
  });

  test('widget stream distinguishes attach, payload, and presence', () {
    final frame = OpenRemoteAccessStreamRequest(
      attach: RemoteAccessView(
        profile: ProfileRef(profileId: 'profile'),
        attemptId: 'attempt',
        viewSecret: List.filled(32, 7),
      ),
    );
    expect(
      OpenRemoteAccessStreamRequest.fromBuffer(frame.writeToBuffer()).attach,
      frame.attach,
    );
    frame.data = [1, 2, 3];
    expect(frame.hasAttach(), isFalse);
    frame.presenceReply = [4, 5];
    final decoded = OpenRemoteAccessStreamRequest.fromBuffer(
      frame.writeToBuffer(),
    );
    expect(
      decoded.whichFrame(),
      OpenRemoteAccessStreamRequest_Frame.presenceReply,
    );
    expect(decoded.hasData(), isFalse);
    expect(decoded.presenceReply, [4, 5]);
  });

  test('file delivery distinguishes a lost receipt from a completed copy', () {
    final original = FileDelivery(
      operationId: 'original',
      state: FileDeliveryState.FILE_DELIVERY_STATE_UNCONFIRMED,
      recipient: FileRecipient(userId: 'recipient', nodeId: 'device'),
      sizeBytes: Int64(1073741824),
    );
    final received = FileDelivery.fromBuffer(original.writeToBuffer());
    expect(received.operationId, 'original');
    expect(received.state, FileDeliveryState.FILE_DELIVERY_STATE_UNCONFIRMED);
    expect(received.recipient.nodeId, 'device');
    expect(received.sizeBytes, Int64(1073741824));
  });

  test('007 link observations survive independently of peer path counts', () {
    final status = Status(
      apiLink: LinkObservation(
        state: LinkState.LINK_STATE_RECONNECTING,
        reasonKey: 'api.heartbeat_timeout',
      ),
      relayLink: LinkObservation(state: LinkState.LINK_STATE_CONNECTED),
      agent: AgentStatus(relayPathCount: 0),
    );
    final decoded = Status.fromBuffer(status.writeToBuffer());
    expect(decoded.apiLink.state, LinkState.LINK_STATE_RECONNECTING);
    expect(decoded.apiLink.reasonKey, 'api.heartbeat_timeout');
    expect(decoded.relayLink.state, LinkState.LINK_STATE_CONNECTED);
    expect(decoded.relayLink.hasLastConfirmedAt(), isFalse);
    expect(decoded.agent.relayPathCount, 0);
    final empty = Status.fromBuffer(Status().writeToBuffer());
    expect(empty.hasApiLink(), isFalse);
    expect(empty.hasRelayLink(), isFalse);
  });

  test('dashboard keeps explicit revision and isolates Account scope', () {
    final request = ReplaceDashboardBoardRequest(
      accountId: 'acc_fixture',
      expectedRevision: Int64.ZERO,
      layout: DashboardLayout(image: DashboardImage.DASHBOARD_IMAGE_RIBBON),
    );
    final decoded = ReplaceDashboardBoardRequest.fromBuffer(
      request.writeToBuffer(),
    );
    expect(decoded.accountId, 'acc_fixture');
    expect(decoded.hasExpectedRevision(), isTrue);
    expect(decoded.expectedRevision, Int64.ZERO);
    expect(decoded.layout.widgets, isEmpty);
  });

  test('session login has durable correlation without provider codes', () {
    const requestId = '611fb038-329c-4de5-872a-89bcab17287a';
    final start = StartSessionLoginRequest(
      mutation: MutationContext(
        expectedInstanceId: 'instance-fixture',
        expectedRevision: Int64(7),
      ),
      requestId: requestId,
      purpose: SessionLoginPurpose.SESSION_LOGIN_PURPOSE_USER_SESSION,
    );
    expect(
      start
          .writeToBuffer()
          .map((v) => v.toRadixString(16).padLeft(2, '0'))
          .join(),
      '0a140a10696e7374616e63652d6669787475726510071a2436313166623033382d333239632d346465352d383732612d3839626361623137323837612001',
    );
    final decoded = StartSessionLoginRequest.fromBuffer(start.writeToBuffer());
    expect(decoded.requestId, requestId);
    expect(decoded.mutation.expectedRevision, Int64(7));
    expect(
      decoded.purpose,
      SessionLoginPurpose.SESSION_LOGIN_PURPOSE_USER_SESSION,
    );
    final attempt = SessionLoginAttempt(
      attemptId: '3d8bdf1c-b741-438e-b908-471e4e2a60da',
      requestId: requestId,
      profileId: '127c154d-e193-4994-9e42-26cd53ddf358',
      phase: SessionLoginPhase.SESSION_LOGIN_PHASE_AWAITING_CONFIRMATION,
      browserAction: SessionLoginBrowserAction(
        verificationUrl:
            'https://admin.example/api/v1/auth/native-login/3d8bdf1c-b741-438e-b908-471e4e2a60da',
      ),
      pollAfterSeconds: 1,
      purpose: SessionLoginPurpose.SESSION_LOGIN_PURPOSE_USER_SESSION,
    );
    final response = GetSessionResponse(loginAttempt: attempt);
    final restored = GetSessionResponse.fromBuffer(response.writeToBuffer());
    expect(restored.loginAttempt.requestId, requestId);
    expect(
      restored.loginAttempt.phase,
      SessionLoginPhase.SESSION_LOGIN_PHASE_AWAITING_CONFIRMATION,
    );
    expect(restored.loginAttempt.hasSession(), isFalse);
    expect(
      restored.loginAttempt.purpose,
      SessionLoginPurpose.SESSION_LOGIN_PURPOSE_USER_SESSION,
    );
    expect(Capability.CAPABILITY_SESSION_LOGIN.value, 18);
  });
  test('identity recovery purpose survives request and public result wire', () {
    final start = StartSessionLoginRequest(
      mutation: MutationContext(
        expectedInstanceId: 'instance-fixture',
        expectedRevision: Int64(7),
      ),
      requestId: '611fb038-329c-4de5-872a-89bcab17287a',
      purpose: SessionLoginPurpose.SESSION_LOGIN_PURPOSE_IDENTITY_RECOVERY,
    );
    expect(
      start
          .writeToBuffer()
          .map((v) => v.toRadixString(16).padLeft(2, '0'))
          .join(),
      '0a140a10696e7374616e63652d6669787475726510071a2436313166623033382d333239632d346465352d383732612d3839626361623137323837612002',
    );
    final attempt = SessionLoginAttempt(
      purpose: SessionLoginPurpose.SESSION_LOGIN_PURPOSE_IDENTITY_RECOVERY,
    );
    expect(attempt.writeToBuffer(), [0x60, 2]);
    expect(
      SessionLoginAttempt.fromBuffer(attempt.writeToBuffer()).purpose,
      SessionLoginPurpose.SESSION_LOGIN_PURPOSE_IDENTITY_RECOVERY,
    );
  });
  test('session login lookup retains selector presence and last wins', () {
    for (final value in [true, false]) {
      final lookup = GetSessionLoginRequest(current: value);
      expect(lookup.writeToBuffer(), [0x20, value ? 1 : 0]);
      final decoded = GetSessionLoginRequest.fromBuffer(lookup.writeToBuffer());
      expect(decoded.whichSelector(), GetSessionLoginRequest_Selector.current);
      expect(decoded.current, value);
      expect(decoded.hasRequestId(), isFalse);
      expect(decoded.hasAttemptId(), isFalse);
    }
    expect(
      GetSessionLoginRequest().whichSelector(),
      GetSessionLoginRequest_Selector.notSet,
    );
    final request = GetSessionLoginRequest(
      requestId: '611fb038-329c-4de5-872a-89bcab17287a',
    );
    final decoded = GetSessionLoginRequest.fromBuffer([
      ...GetSessionLoginRequest(current: true).writeToBuffer(),
      ...request.writeToBuffer(),
    ]);
    expect(decoded.whichSelector(), GetSessionLoginRequest_Selector.requestId);
    expect(decoded.requestId, request.requestId);
    expect(decoded.hasCurrent(), isFalse);
  });
  test('sole node local readiness is distinct from peer connectivity', () {
    final status = Status(
      serviceState: ServiceState.SERVICE_STATE_LOCAL_READY,
      controlState: ControlState.CONTROL_STATE_READY,
      connectionPhase: ConnectionPhase.CONNECTION_PHASE_LOCAL_READY,
      mapRevision: Int64(7),
      overlayAddresses: ['100.96.0.1'],
    );
    final decoded = Status.fromBuffer(status.writeToBuffer());
    expect(decoded.serviceState, ServiceState.SERVICE_STATE_LOCAL_READY);
    expect(
      decoded.connectionPhase,
      ConnectionPhase.CONNECTION_PHASE_LOCAL_READY,
    );
    expect(
      decoded.connectionPhase,
      isNot(ConnectionPhase.CONNECTION_PHASE_CONNECTED),
    );
    expect(decoded.peerCount, 0);
    expect(decoded.mapRevision, Int64(7));
    expect(decoded.connectionPhase.value, 5);
    expect(decoded.serviceState.value, 12);
  });
  test('original mode and hostname support exact enrollment replay', () {
    final attempt = EnrollmentAttempt(
      requestId: '611fb038-329c-4de5-872a-89bcab17287a',
      mode: EnrollmentMode.ENROLLMENT_MODE_SERVER,
      hostname: 'host',
    );
    final decoded = EnrollmentAttempt.fromBuffer(attempt.writeToBuffer());
    final retry = EnrollRequest(
      requestId: decoded.requestId,
      mode: decoded.mode,
      hostname: decoded.hostname,
    );
    expect(retry.requestId, attempt.requestId);
    expect(retry.mode, EnrollmentMode.ENROLLMENT_MODE_SERVER);
    expect(retry.hostname, 'host');
    expect(
      EnrollmentAttempt(
        mode: EnrollmentMode.ENROLLMENT_MODE_SERVER,
        hostname: 'host',
      ).writeToBuffer(),
      [0x90, 0x01, 0x02, 0x9a, 0x01, 0x04, 0x68, 0x6f, 0x73, 0x74],
    );
    expect(
      EnrollmentAttempt().mode,
      EnrollmentMode.ENROLLMENT_MODE_UNSPECIFIED,
    );
    expect(EnrollmentAttempt().hostname, '');
  });
  test(
    'current enrollment lookup preserves oneof presence and shared wire',
    () {
      for (final value in [true, false]) {
        final lookup = GetEnrollmentAttemptRequest(current: value);
        final wire = lookup.writeToBuffer();
        expect(wire, [0x20, value ? 1 : 0]);
        final decoded = GetEnrollmentAttemptRequest.fromBuffer(wire);
        expect(
          decoded.whichSelector(),
          GetEnrollmentAttemptRequest_Selector.current,
        );
        expect(decoded.current, value);
        expect(decoded.hasRequestId(), isFalse);
        expect(decoded.hasAttemptId(), isFalse);
      }
      expect(
        GetEnrollmentAttemptRequest().whichSelector(),
        GetEnrollmentAttemptRequest_Selector.notSet,
      );
    },
  );

  test('binary lookup selectors use standard protobuf last wins', () {
    final current = GetEnrollmentAttemptRequest(current: true).writeToBuffer();
    final request = GetEnrollmentAttemptRequest(
      requestId: 'request-fixture',
    ).writeToBuffer();
    final decoded = GetEnrollmentAttemptRequest.fromBuffer([
      ...current,
      ...request,
    ]);
    expect(
      decoded.whichSelector(),
      GetEnrollmentAttemptRequest_Selector.requestId,
    );
    expect(decoded.requestId, 'request-fixture');
    expect(decoded.hasCurrent(), isFalse);
  });
  test('mutation scope and exact revision survive serialization', () {
    final original = SelectExitNodeRequest(
      mutation: MutationContext(
        expectedInstanceId: 'instance-fixture',
        expectedRevision: Int64.parseInt('9007199254740993'),
      ),
      profile: ProfileRef(profileId: 'profile-fixture'),
      exitNodeId: 'exit-fixture',
      familyMode: ExitFamilyMode.EXIT_FAMILY_MODE_DUAL_STACK,
    );
    final restored = SelectExitNodeRequest.fromBuffer(original.writeToBuffer());
    expect(restored.mutation.expectedRevision.toString(), '9007199254740993');
    expect(restored.mutation.expectedInstanceId, 'instance-fixture');
    expect(restored.profile.profileId, 'profile-fixture');
    expect(restored.exitNodeId, 'exit-fixture');
    expect(restored.familyMode, ExitFamilyMode.EXIT_FAMILY_MODE_DUAL_STACK);
  });

  test('explicit false is different from absent preference', () {
    expect(PreferencesPatch(acceptDns: false).hasAcceptDns(), isTrue);
    expect(PreferencesPatch().hasAcceptDns(), isFalse);
  });

  test('malformed typed mutation is rejected', () {
    for (final bytes in <List<int>>[
      [0x0a, 0x80],
      [0xff],
    ]) {
      expect(
        () => MutationContext.fromBuffer(bytes),
        throwsA(isA<InvalidProtocolBufferException>()),
      );
    }
  });
  test('006 exact command and unknown result retain their meaning', () {
    final command = RevokeNodeAccessRequest(
      profile: ProfileRef(profileId: 'profile'),
      commandId: '611fb038-329c-4de5-872a-89bcab17287a',
      target: NodeRevocationTarget(
        accountId: 'account',
        networkId: 'network',
        nodeId: 'lost',
        hostname: 'same-name',
        networkRevision: Int64.parseInt('9007199254740993'),
      ),
    );
    final restored = RevokeNodeAccessRequest.fromBuffer(
      command.writeToBuffer(),
    );
    expect(restored.commandId, command.commandId);
    expect(restored.target.nodeId, 'lost');
    expect(restored.target.networkRevision.toString(), '9007199254740993');
    final unknown = NodeRevocationResult(
      commandId: command.commandId,
      phase: NodeRevocationPhase.NODE_REVOCATION_PHASE_UNKNOWN,
    );
    final result = NodeRevocationResult.fromBuffer(unknown.writeToBuffer());
    expect(result.phase, NodeRevocationPhase.NODE_REVOCATION_PHASE_UNKNOWN);
    expect(result.hasAcceptedAt(), isFalse);
    expect(result.hasEnforceBy(), isFalse);
    expect(result.committedNetworkRevision, Int64.ZERO);
  });

  test('007 working Relay and Direct search remain independent', () {
    final status = Status(
      serviceState: ServiceState.SERVICE_STATE_CONNECTED,
      connectionPhase: ConnectionPhase.CONNECTION_PHASE_CONNECTED,
      peerTransports: [
        PeerTransportStatus(
          peerId: 'peer',
          selectedPath: PathKind.PATH_KIND_RELAY,
          engine: 'wireguard',
          protocolVersion: '1',
          transportProfileId: 'wg',
          transportProfileRevision: Int64.parseInt('9007199254740993'),
          searchState: TransportSearchState.TRANSPORT_SEARCH_STATE_SEARCHING,
          reasonKey: 'client.transport.searching',
        ),
      ],
    );
    final decoded = Status.fromBuffer(status.writeToBuffer());
    expect(decoded.serviceState, ServiceState.SERVICE_STATE_CONNECTED);
    expect(
      decoded.peerTransports.single.selectedPath,
      PathKind.PATH_KIND_RELAY,
    );
    expect(
      decoded.peerTransports.single.searchState,
      TransportSearchState.TRANSPORT_SEARCH_STATE_SEARCHING,
    );
    expect(
      decoded.peerTransports.single.transportProfileRevision.toString(),
      '9007199254740993',
    );
    expect(
      PeerTransportStatus(
        searchState: TransportSearchState.TRANSPORT_SEARCH_STATE_UNSUPPORTED,
      ).selectedPath,
      PathKind.PATH_KIND_UNSPECIFIED,
    );
  });

  test('003 request lookup and uncertain enrollment stay separate', () {
    final lookup = GetEnrollmentAttemptRequest(
      profile: ProfileRef(profileId: 'profile-fixture'),
      requestId: '611fb038-329c-4de5-872a-89bcab17287a',
    );
    final restored = GetEnrollmentAttemptRequest.fromBuffer(
      lookup.writeToBuffer(),
    );
    expect(restored.requestId, lookup.requestId);
    expect(restored.hasAttemptId(), isFalse);
    final attempt = EnrollmentAttempt(
      phase: EnrollmentPhase.ENROLLMENT_PHASE_COMPLETING,
      certainty: EnrollmentCertainty.ENROLLMENT_CERTAINTY_UNCERTAIN,
    );
    final decoded = EnrollmentAttempt.fromBuffer(attempt.writeToBuffer());
    expect(
      decoded.certainty,
      EnrollmentCertainty.ENROLLMENT_CERTAINTY_UNCERTAIN,
    );
    expect(decoded.phase, isNot(EnrollmentPhase.ENROLLMENT_PHASE_REGISTERED));
    expect(decoded.hasNodeId(), isFalse);
  });
}

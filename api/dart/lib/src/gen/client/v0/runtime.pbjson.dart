// This is a generated file - do not edit.
//
// Generated from client/v0/runtime.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports
// ignore_for_file: unused_import

import 'dart:convert' as $convert;
import 'dart:core' as $core;
import 'dart:typed_data' as $typed_data;

@$core.Deprecated('Use serviceStateDescriptor instead')
const ServiceState$json = {
  '1': 'ServiceState',
  '2': [
    {'1': 'SERVICE_STATE_UNSPECIFIED', '2': 0},
    {'1': 'SERVICE_STATE_CONNECTED', '2': 1},
    {'1': 'SERVICE_STATE_DISCONNECTED', '2': 2},
    {'1': 'SERVICE_STATE_DEGRADED', '2': 3},
    {'1': 'SERVICE_STATE_ERROR', '2': 4},
    {'1': 'SERVICE_STATE_NEEDS_ENROLLMENT', '2': 5},
    {'1': 'SERVICE_STATE_NEEDS_APPROVAL', '2': 6},
    {'1': 'SERVICE_STATE_SERVER_IDENTITY_CHANGED', '2': 7},
    {'1': 'SERVICE_STATE_RECOVERING', '2': 8},
    {'1': 'SERVICE_STATE_RECOVERY_BLOCKED', '2': 9},
    {'1': 'SERVICE_STATE_POLICY_BLOCKED', '2': 10},
    {'1': 'SERVICE_STATE_NEEDS_LOGIN', '2': 11},
    {'1': 'SERVICE_STATE_LOCAL_READY', '2': 12},
  ],
};

/// Descriptor for `ServiceState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List serviceStateDescriptor = $convert.base64Decode(
    'CgxTZXJ2aWNlU3RhdGUSHQoZU0VSVklDRV9TVEFURV9VTlNQRUNJRklFRBAAEhsKF1NFUlZJQ0'
    'VfU1RBVEVfQ09OTkVDVEVEEAESHgoaU0VSVklDRV9TVEFURV9ESVNDT05ORUNURUQQAhIaChZT'
    'RVJWSUNFX1NUQVRFX0RFR1JBREVEEAMSFwoTU0VSVklDRV9TVEFURV9FUlJPUhAEEiIKHlNFUl'
    'ZJQ0VfU1RBVEVfTkVFRFNfRU5ST0xMTUVOVBAFEiAKHFNFUlZJQ0VfU1RBVEVfTkVFRFNfQVBQ'
    'Uk9WQUwQBhIpCiVTRVJWSUNFX1NUQVRFX1NFUlZFUl9JREVOVElUWV9DSEFOR0VEEAcSHAoYU0'
    'VSVklDRV9TVEFURV9SRUNPVkVSSU5HEAgSIgoeU0VSVklDRV9TVEFURV9SRUNPVkVSWV9CTE9D'
    'S0VEEAkSIAocU0VSVklDRV9TVEFURV9QT0xJQ1lfQkxPQ0tFRBAKEh0KGVNFUlZJQ0VfU1RBVE'
    'VfTkVFRFNfTE9HSU4QCxIdChlTRVJWSUNFX1NUQVRFX0xPQ0FMX1JFQURZEAw=');

@$core.Deprecated('Use controlStateDescriptor instead')
const ControlState$json = {
  '1': 'ControlState',
  '2': [
    {'1': 'CONTROL_STATE_UNSPECIFIED', '2': 0},
    {'1': 'CONTROL_STATE_PENDING_APPROVAL', '2': 1},
    {'1': 'CONTROL_STATE_DEGRADED', '2': 2},
    {'1': 'CONTROL_STATE_OFFLINE_CACHE', '2': 3},
    {'1': 'CONTROL_STATE_READY', '2': 4},
    {'1': 'CONTROL_STATE_REGISTERED', '2': 5},
    {'1': 'CONTROL_STATE_CACHE_INVALID', '2': 6},
    {'1': 'CONTROL_STATE_ERROR', '2': 7},
    {'1': 'CONTROL_STATE_NOT_REGISTERED', '2': 8},
    {'1': 'CONTROL_STATE_DISCONNECTED', '2': 9},
    {'1': 'CONTROL_STATE_SERVER_IDENTITY_CHANGED', '2': 10},
    {'1': 'CONTROL_STATE_RECOVERING', '2': 11},
    {'1': 'CONTROL_STATE_RECOVERY_BLOCKED', '2': 12},
    {'1': 'CONTROL_STATE_POLICY_BLOCKED', '2': 13},
    {'1': 'CONTROL_STATE_NEEDS_LOGIN', '2': 14},
  ],
};

/// Descriptor for `ControlState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List controlStateDescriptor = $convert.base64Decode(
    'CgxDb250cm9sU3RhdGUSHQoZQ09OVFJPTF9TVEFURV9VTlNQRUNJRklFRBAAEiIKHkNPTlRST0'
    'xfU1RBVEVfUEVORElOR19BUFBST1ZBTBABEhoKFkNPTlRST0xfU1RBVEVfREVHUkFERUQQAhIf'
    'ChtDT05UUk9MX1NUQVRFX09GRkxJTkVfQ0FDSEUQAxIXChNDT05UUk9MX1NUQVRFX1JFQURZEA'
    'QSHAoYQ09OVFJPTF9TVEFURV9SRUdJU1RFUkVEEAUSHwobQ09OVFJPTF9TVEFURV9DQUNIRV9J'
    'TlZBTElEEAYSFwoTQ09OVFJPTF9TVEFURV9FUlJPUhAHEiAKHENPTlRST0xfU1RBVEVfTk9UX1'
    'JFR0lTVEVSRUQQCBIeChpDT05UUk9MX1NUQVRFX0RJU0NPTk5FQ1RFRBAJEikKJUNPTlRST0xf'
    'U1RBVEVfU0VSVkVSX0lERU5USVRZX0NIQU5HRUQQChIcChhDT05UUk9MX1NUQVRFX1JFQ09WRV'
    'JJTkcQCxIiCh5DT05UUk9MX1NUQVRFX1JFQ09WRVJZX0JMT0NLRUQQDBIgChxDT05UUk9MX1NU'
    'QVRFX1BPTElDWV9CTE9DS0VEEA0SHQoZQ09OVFJPTF9TVEFURV9ORUVEU19MT0dJThAO');

@$core.Deprecated('Use desiredStateDescriptor instead')
const DesiredState$json = {
  '1': 'DesiredState',
  '2': [
    {'1': 'DESIRED_STATE_UNSPECIFIED', '2': 0},
    {'1': 'DESIRED_STATE_CONNECTED', '2': 1},
    {'1': 'DESIRED_STATE_DISCONNECTED', '2': 2},
  ],
};

/// Descriptor for `DesiredState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List desiredStateDescriptor = $convert.base64Decode(
    'CgxEZXNpcmVkU3RhdGUSHQoZREVTSVJFRF9TVEFURV9VTlNQRUNJRklFRBAAEhsKF0RFU0lSRU'
    'RfU1RBVEVfQ09OTkVDVEVEEAESHgoaREVTSVJFRF9TVEFURV9ESVNDT05ORUNURUQQAg==');

@$core.Deprecated('Use agentSnapshotStateDescriptor instead')
const AgentSnapshotState$json = {
  '1': 'AgentSnapshotState',
  '2': [
    {'1': 'AGENT_SNAPSHOT_STATE_UNSPECIFIED', '2': 0},
    {'1': 'AGENT_SNAPSHOT_STATE_ABSENT', '2': 1},
    {'1': 'AGENT_SNAPSHOT_STATE_CURRENT', '2': 2},
    {'1': 'AGENT_SNAPSHOT_STATE_PREVIOUS', '2': 3},
  ],
};

/// Descriptor for `AgentSnapshotState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List agentSnapshotStateDescriptor = $convert.base64Decode(
    'ChJBZ2VudFNuYXBzaG90U3RhdGUSJAogQUdFTlRfU05BUFNIT1RfU1RBVEVfVU5TUEVDSUZJRU'
    'QQABIfChtBR0VOVF9TTkFQU0hPVF9TVEFURV9BQlNFTlQQARIgChxBR0VOVF9TTkFQU0hPVF9T'
    'VEFURV9DVVJSRU5UEAISIQodQUdFTlRfU05BUFNIT1RfU1RBVEVfUFJFVklPVVMQAw==');

@$core.Deprecated('Use pathKindDescriptor instead')
const PathKind$json = {
  '1': 'PathKind',
  '2': [
    {'1': 'PATH_KIND_UNSPECIFIED', '2': 0},
    {'1': 'PATH_KIND_DIRECT', '2': 1},
    {'1': 'PATH_KIND_RELAY', '2': 2},
  ],
};

/// Descriptor for `PathKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List pathKindDescriptor = $convert.base64Decode(
    'CghQYXRoS2luZBIZChVQQVRIX0tJTkRfVU5TUEVDSUZJRUQQABIUChBQQVRIX0tJTkRfRElSRU'
    'NUEAESEwoPUEFUSF9LSU5EX1JFTEFZEAI=');

@$core.Deprecated('Use pathHealthDescriptor instead')
const PathHealth$json = {
  '1': 'PathHealth',
  '2': [
    {'1': 'PATH_HEALTH_UNSPECIFIED', '2': 0},
    {'1': 'PATH_HEALTH_UNKNOWN', '2': 1},
    {'1': 'PATH_HEALTH_CHECKING', '2': 2},
    {'1': 'PATH_HEALTH_REACHABLE', '2': 3},
    {'1': 'PATH_HEALTH_UNREACHABLE', '2': 4},
  ],
};

/// Descriptor for `PathHealth`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List pathHealthDescriptor = $convert.base64Decode(
    'CgpQYXRoSGVhbHRoEhsKF1BBVEhfSEVBTFRIX1VOU1BFQ0lGSUVEEAASFwoTUEFUSF9IRUFMVE'
    'hfVU5LTk9XThABEhgKFFBBVEhfSEVBTFRIX0NIRUNLSU5HEAISGQoVUEFUSF9IRUFMVEhfUkVB'
    'Q0hBQkxFEAMSGwoXUEFUSF9IRUFMVEhfVU5SRUFDSEFCTEUQBA==');

@$core.Deprecated('Use sessionStateDescriptor instead')
const SessionState$json = {
  '1': 'SessionState',
  '2': [
    {'1': 'SESSION_STATE_UNSPECIFIED', '2': 0},
    {'1': 'SESSION_STATE_NOT_AUTHENTICATED', '2': 1},
    {'1': 'SESSION_STATE_ACTIVE', '2': 2},
    {'1': 'SESSION_STATE_EXPIRING', '2': 3},
    {'1': 'SESSION_STATE_EXPIRED', '2': 4},
    {'1': 'SESSION_STATE_RENEWING', '2': 5},
  ],
};

/// Descriptor for `SessionState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List sessionStateDescriptor = $convert.base64Decode(
    'CgxTZXNzaW9uU3RhdGUSHQoZU0VTU0lPTl9TVEFURV9VTlNQRUNJRklFRBAAEiMKH1NFU1NJT0'
    '5fU1RBVEVfTk9UX0FVVEhFTlRJQ0FURUQQARIYChRTRVNTSU9OX1NUQVRFX0FDVElWRRACEhoK'
    'FlNFU1NJT05fU1RBVEVfRVhQSVJJTkcQAxIZChVTRVNTSU9OX1NUQVRFX0VYUElSRUQQBBIaCh'
    'ZTRVNTSU9OX1NUQVRFX1JFTkVXSU5HEAU=');

@$core.Deprecated('Use enrollmentModeDescriptor instead')
const EnrollmentMode$json = {
  '1': 'EnrollmentMode',
  '2': [
    {'1': 'ENROLLMENT_MODE_UNSPECIFIED', '2': 0},
    {'1': 'ENROLLMENT_MODE_WORKSTATION', '2': 1},
    {'1': 'ENROLLMENT_MODE_SERVER', '2': 2},
    {'1': 'ENROLLMENT_MODE_SUBNET_ROUTER', '2': 3},
    {'1': 'ENROLLMENT_MODE_INTERACTIVE', '2': 4},
  ],
};

/// Descriptor for `EnrollmentMode`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List enrollmentModeDescriptor = $convert.base64Decode(
    'Cg5FbnJvbGxtZW50TW9kZRIfChtFTlJPTExNRU5UX01PREVfVU5TUEVDSUZJRUQQABIfChtFTl'
    'JPTExNRU5UX01PREVfV09SS1NUQVRJT04QARIaChZFTlJPTExNRU5UX01PREVfU0VSVkVSEAIS'
    'IQodRU5ST0xMTUVOVF9NT0RFX1NVQk5FVF9ST1VURVIQAxIfChtFTlJPTExNRU5UX01PREVfSU'
    '5URVJBQ1RJVkUQBA==');

@$core.Deprecated('Use profileStateDescriptor instead')
const ProfileState$json = {
  '1': 'ProfileState',
  '2': [
    {'1': 'PROFILE_STATE_UNSPECIFIED', '2': 0},
    {'1': 'PROFILE_STATE_EMPTY', '2': 1},
    {'1': 'PROFILE_STATE_REGISTERED', '2': 2},
    {'1': 'PROFILE_STATE_NEEDS_LOGIN', '2': 3},
    {'1': 'PROFILE_STATE_NEEDS_APPROVAL', '2': 4},
    {'1': 'PROFILE_STATE_BLOCKED', '2': 5},
  ],
};

/// Descriptor for `ProfileState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List profileStateDescriptor = $convert.base64Decode(
    'CgxQcm9maWxlU3RhdGUSHQoZUFJPRklMRV9TVEFURV9VTlNQRUNJRklFRBAAEhcKE1BST0ZJTE'
    'VfU1RBVEVfRU1QVFkQARIcChhQUk9GSUxFX1NUQVRFX1JFR0lTVEVSRUQQAhIdChlQUk9GSUxF'
    'X1NUQVRFX05FRURTX0xPR0lOEAMSIAocUFJPRklMRV9TVEFURV9ORUVEU19BUFBST1ZBTBAEEh'
    'kKFVBST0ZJTEVfU1RBVEVfQkxPQ0tFRBAF');

@$core.Deprecated('Use enrollmentPhaseDescriptor instead')
const EnrollmentPhase$json = {
  '1': 'EnrollmentPhase',
  '2': [
    {'1': 'ENROLLMENT_PHASE_UNSPECIFIED', '2': 0},
    {'1': 'ENROLLMENT_PHASE_AWAITING_LOGIN', '2': 1},
    {'1': 'ENROLLMENT_PHASE_CHOOSING_CONTEXT', '2': 2},
    {'1': 'ENROLLMENT_PHASE_REGISTERING', '2': 3},
    {'1': 'ENROLLMENT_PHASE_PENDING_APPROVAL', '2': 4},
    {'1': 'ENROLLMENT_PHASE_COMPLETING', '2': 5},
    {'1': 'ENROLLMENT_PHASE_REGISTERED', '2': 6},
    {'1': 'ENROLLMENT_PHASE_DENIED', '2': 7},
    {'1': 'ENROLLMENT_PHASE_CANCELLED', '2': 8},
    {'1': 'ENROLLMENT_PHASE_EXPIRED', '2': 9},
  ],
};

/// Descriptor for `EnrollmentPhase`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List enrollmentPhaseDescriptor = $convert.base64Decode(
    'Cg9FbnJvbGxtZW50UGhhc2USIAocRU5ST0xMTUVOVF9QSEFTRV9VTlNQRUNJRklFRBAAEiMKH0'
    'VOUk9MTE1FTlRfUEhBU0VfQVdBSVRJTkdfTE9HSU4QARIlCiFFTlJPTExNRU5UX1BIQVNFX0NI'
    'T09TSU5HX0NPTlRFWFQQAhIgChxFTlJPTExNRU5UX1BIQVNFX1JFR0lTVEVSSU5HEAMSJQohRU'
    '5ST0xMTUVOVF9QSEFTRV9QRU5ESU5HX0FQUFJPVkFMEAQSHwobRU5ST0xMTUVOVF9QSEFTRV9D'
    'T01QTEVUSU5HEAUSHwobRU5ST0xMTUVOVF9QSEFTRV9SRUdJU1RFUkVEEAYSGwoXRU5ST0xMTU'
    'VOVF9QSEFTRV9ERU5JRUQQBxIeChpFTlJPTExNRU5UX1BIQVNFX0NBTkNFTExFRBAIEhwKGEVO'
    'Uk9MTE1FTlRfUEhBU0VfRVhQSVJFRBAJ');

@$core.Deprecated('Use enrollmentCertaintyDescriptor instead')
const EnrollmentCertainty$json = {
  '1': 'EnrollmentCertainty',
  '2': [
    {'1': 'ENROLLMENT_CERTAINTY_UNSPECIFIED', '2': 0},
    {'1': 'ENROLLMENT_CERTAINTY_KNOWN', '2': 1},
    {'1': 'ENROLLMENT_CERTAINTY_UNCERTAIN', '2': 2},
  ],
};

/// Descriptor for `EnrollmentCertainty`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List enrollmentCertaintyDescriptor = $convert.base64Decode(
    'ChNFbnJvbGxtZW50Q2VydGFpbnR5EiQKIEVOUk9MTE1FTlRfQ0VSVEFJTlRZX1VOU1BFQ0lGSU'
    'VEEAASHgoaRU5ST0xMTUVOVF9DRVJUQUlOVFlfS05PV04QARIiCh5FTlJPTExNRU5UX0NFUlRB'
    'SU5UWV9VTkNFUlRBSU4QAg==');

@$core.Deprecated('Use connectionPhaseDescriptor instead')
const ConnectionPhase$json = {
  '1': 'ConnectionPhase',
  '2': [
    {'1': 'CONNECTION_PHASE_UNSPECIFIED', '2': 0},
    {'1': 'CONNECTION_PHASE_DISCONNECTED', '2': 1},
    {'1': 'CONNECTION_PHASE_CONNECTING', '2': 2},
    {'1': 'CONNECTION_PHASE_CONNECTED', '2': 3},
    {'1': 'CONNECTION_PHASE_DISCONNECTING', '2': 4},
    {'1': 'CONNECTION_PHASE_LOCAL_READY', '2': 5},
  ],
};

/// Descriptor for `ConnectionPhase`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List connectionPhaseDescriptor = $convert.base64Decode(
    'Cg9Db25uZWN0aW9uUGhhc2USIAocQ09OTkVDVElPTl9QSEFTRV9VTlNQRUNJRklFRBAAEiEKHU'
    'NPTk5FQ1RJT05fUEhBU0VfRElTQ09OTkVDVEVEEAESHwobQ09OTkVDVElPTl9QSEFTRV9DT05O'
    'RUNUSU5HEAISHgoaQ09OTkVDVElPTl9QSEFTRV9DT05ORUNURUQQAxIiCh5DT05ORUNUSU9OX1'
    'BIQVNFX0RJU0NPTk5FQ1RJTkcQBBIgChxDT05ORUNUSU9OX1BIQVNFX0xPQ0FMX1JFQURZEAU=');

@$core.Deprecated('Use sessionLoginPurposeDescriptor instead')
const SessionLoginPurpose$json = {
  '1': 'SessionLoginPurpose',
  '2': [
    {'1': 'SESSION_LOGIN_PURPOSE_UNSPECIFIED', '2': 0},
    {'1': 'SESSION_LOGIN_PURPOSE_USER_SESSION', '2': 1},
  ],
  '4': [
    {'1': 2, '2': 2},
  ],
  '5': ['SESSION_LOGIN_PURPOSE_IDENTITY_RECOVERY'],
};

/// Descriptor for `SessionLoginPurpose`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List sessionLoginPurposeDescriptor = $convert.base64Decode(
    'ChNTZXNzaW9uTG9naW5QdXJwb3NlEiUKIVNFU1NJT05fTE9HSU5fUFVSUE9TRV9VTlNQRUNJRk'
    'lFRBAAEiYKIlNFU1NJT05fTE9HSU5fUFVSUE9TRV9VU0VSX1NFU1NJT04QASIECAIQAionU0VT'
    'U0lPTl9MT0dJTl9QVVJQT1NFX0lERU5USVRZX1JFQ09WRVJZ');

@$core.Deprecated('Use sessionLoginPhaseDescriptor instead')
const SessionLoginPhase$json = {
  '1': 'SessionLoginPhase',
  '2': [
    {'1': 'SESSION_LOGIN_PHASE_UNSPECIFIED', '2': 0},
    {'1': 'SESSION_LOGIN_PHASE_PREPARING', '2': 1},
    {'1': 'SESSION_LOGIN_PHASE_AWAITING_CONFIRMATION', '2': 2},
    {'1': 'SESSION_LOGIN_PHASE_SUCCEEDED', '2': 3},
    {'1': 'SESSION_LOGIN_PHASE_DENIED', '2': 4},
    {'1': 'SESSION_LOGIN_PHASE_EXPIRED', '2': 5},
    {'1': 'SESSION_LOGIN_PHASE_FAILED', '2': 6},
    {'1': 'SESSION_LOGIN_PHASE_UNCERTAIN', '2': 7},
  ],
};

/// Descriptor for `SessionLoginPhase`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List sessionLoginPhaseDescriptor = $convert.base64Decode(
    'ChFTZXNzaW9uTG9naW5QaGFzZRIjCh9TRVNTSU9OX0xPR0lOX1BIQVNFX1VOU1BFQ0lGSUVEEA'
    'ASIQodU0VTU0lPTl9MT0dJTl9QSEFTRV9QUkVQQVJJTkcQARItCilTRVNTSU9OX0xPR0lOX1BI'
    'QVNFX0FXQUlUSU5HX0NPTkZJUk1BVElPThACEiEKHVNFU1NJT05fTE9HSU5fUEhBU0VfU1VDQ0'
    'VFREVEEAMSHgoaU0VTU0lPTl9MT0dJTl9QSEFTRV9ERU5JRUQQBBIfChtTRVNTSU9OX0xPR0lO'
    'X1BIQVNFX0VYUElSRUQQBRIeChpTRVNTSU9OX0xPR0lOX1BIQVNFX0ZBSUxFRBAGEiEKHVNFU1'
    'NJT05fTE9HSU5fUEhBU0VfVU5DRVJUQUlOEAc=');

@$core.Deprecated('Use transportSearchStateDescriptor instead')
const TransportSearchState$json = {
  '1': 'TransportSearchState',
  '2': [
    {'1': 'TRANSPORT_SEARCH_STATE_UNSPECIFIED', '2': 0},
    {'1': 'TRANSPORT_SEARCH_STATE_IDLE', '2': 1},
    {'1': 'TRANSPORT_SEARCH_STATE_SEARCHING', '2': 2},
    {'1': 'TRANSPORT_SEARCH_STATE_BACKOFF', '2': 3},
    {'1': 'TRANSPORT_SEARCH_STATE_UNSUPPORTED', '2': 4},
    {'1': 'TRANSPORT_SEARCH_STATE_EXHAUSTED', '2': 5},
  ],
};

/// Descriptor for `TransportSearchState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List transportSearchStateDescriptor = $convert.base64Decode(
    'ChRUcmFuc3BvcnRTZWFyY2hTdGF0ZRImCiJUUkFOU1BPUlRfU0VBUkNIX1NUQVRFX1VOU1BFQ0'
    'lGSUVEEAASHwobVFJBTlNQT1JUX1NFQVJDSF9TVEFURV9JRExFEAESJAogVFJBTlNQT1JUX1NF'
    'QVJDSF9TVEFURV9TRUFSQ0hJTkcQAhIiCh5UUkFOU1BPUlRfU0VBUkNIX1NUQVRFX0JBQ0tPRk'
    'YQAxImCiJUUkFOU1BPUlRfU0VBUkNIX1NUQVRFX1VOU1VQUE9SVEVEEAQSJAogVFJBTlNQT1JU'
    'X1NFQVJDSF9TVEFURV9FWEhBVVNURUQQBQ==');

@$core.Deprecated('Use directExchangeStateDescriptor instead')
const DirectExchangeState$json = {
  '1': 'DirectExchangeState',
  '2': [
    {'1': 'DIRECT_EXCHANGE_STATE_UNSPECIFIED', '2': 0},
    {'1': 'DIRECT_EXCHANGE_STATE_AWAITING_REPLY', '2': 1},
    {'1': 'DIRECT_EXCHANGE_STATE_CONFIRMED', '2': 2},
  ],
};

/// Descriptor for `DirectExchangeState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List directExchangeStateDescriptor = $convert.base64Decode(
    'ChNEaXJlY3RFeGNoYW5nZVN0YXRlEiUKIURJUkVDVF9FWENIQU5HRV9TVEFURV9VTlNQRUNJRk'
    'lFRBAAEigKJERJUkVDVF9FWENIQU5HRV9TVEFURV9BV0FJVElOR19SRVBMWRABEiMKH0RJUkVD'
    'VF9FWENIQU5HRV9TVEFURV9DT05GSVJNRUQQAg==');

@$core.Deprecated('Use linkStateDescriptor instead')
const LinkState$json = {
  '1': 'LinkState',
  '2': [
    {'1': 'LINK_STATE_UNSPECIFIED', '2': 0},
    {'1': 'LINK_STATE_DISCONNECTED', '2': 1},
    {'1': 'LINK_STATE_CONNECTING', '2': 2},
    {'1': 'LINK_STATE_CHECKING', '2': 3},
    {'1': 'LINK_STATE_CONNECTED', '2': 4},
    {'1': 'LINK_STATE_RECONNECTING', '2': 5},
  ],
};

/// Descriptor for `LinkState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List linkStateDescriptor = $convert.base64Decode(
    'CglMaW5rU3RhdGUSGgoWTElOS19TVEFURV9VTlNQRUNJRklFRBAAEhsKF0xJTktfU1RBVEVfRE'
    'lTQ09OTkVDVEVEEAESGQoVTElOS19TVEFURV9DT05ORUNUSU5HEAISFwoTTElOS19TVEFURV9D'
    'SEVDS0lORxADEhgKFExJTktfU1RBVEVfQ09OTkVDVEVEEAQSGwoXTElOS19TVEFURV9SRUNPTk'
    '5FQ1RJTkcQBQ==');

@$core.Deprecated('Use dnsApplyStateDescriptor instead')
const DnsApplyState$json = {
  '1': 'DnsApplyState',
  '2': [
    {'1': 'DNS_APPLY_STATE_UNSPECIFIED', '2': 0},
    {'1': 'DNS_APPLY_STATE_PENDING', '2': 1},
    {'1': 'DNS_APPLY_STATE_APPLIED', '2': 2},
    {'1': 'DNS_APPLY_STATE_FAILED', '2': 3},
    {'1': 'DNS_APPLY_STATE_WITHDRAWN', '2': 4},
  ],
};

/// Descriptor for `DnsApplyState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List dnsApplyStateDescriptor = $convert.base64Decode(
    'Cg1EbnNBcHBseVN0YXRlEh8KG0ROU19BUFBMWV9TVEFURV9VTlNQRUNJRklFRBAAEhsKF0ROU1'
    '9BUFBMWV9TVEFURV9QRU5ESU5HEAESGwoXRE5TX0FQUExZX1NUQVRFX0FQUExJRUQQAhIaChZE'
    'TlNfQVBQTFlfU1RBVEVfRkFJTEVEEAMSHQoZRE5TX0FQUExZX1NUQVRFX1dJVEhEUkFXThAE');

@$core.Deprecated('Use dnsApplyFailureDescriptor instead')
const DnsApplyFailure$json = {
  '1': 'DnsApplyFailure',
  '2': [
    {'1': 'DNS_APPLY_FAILURE_UNSPECIFIED', '2': 0},
    {'1': 'DNS_APPLY_FAILURE_UNSUPPORTED', '2': 1},
    {'1': 'DNS_APPLY_FAILURE_INVALID_ASSIGNMENT', '2': 2},
    {'1': 'DNS_APPLY_FAILURE_OS_APPLY', '2': 3},
    {'1': 'DNS_APPLY_FAILURE_OS_CLEANUP', '2': 4},
  ],
};

/// Descriptor for `DnsApplyFailure`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List dnsApplyFailureDescriptor = $convert.base64Decode(
    'Cg9EbnNBcHBseUZhaWx1cmUSIQodRE5TX0FQUExZX0ZBSUxVUkVfVU5TUEVDSUZJRUQQABIhCh'
    '1ETlNfQVBQTFlfRkFJTFVSRV9VTlNVUFBPUlRFRBABEigKJEROU19BUFBMWV9GQUlMVVJFX0lO'
    'VkFMSURfQVNTSUdOTUVOVBACEh4KGkROU19BUFBMWV9GQUlMVVJFX09TX0FQUExZEAMSIAocRE'
    '5TX0FQUExZX0ZBSUxVUkVfT1NfQ0xFQU5VUBAE');

@$core.Deprecated('Use enrollmentBrowserActionDescriptor instead')
const EnrollmentBrowserAction$json = {
  '1': 'EnrollmentBrowserAction',
  '2': [
    {'1': 'verification_url', '3': 1, '4': 1, '5': 9, '10': 'verificationUrl'},
    {
      '1': 'expires_at',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'expiresAt'
    },
  ],
};

/// Descriptor for `EnrollmentBrowserAction`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List enrollmentBrowserActionDescriptor = $convert.base64Decode(
    'ChdFbnJvbGxtZW50QnJvd3NlckFjdGlvbhIpChB2ZXJpZmljYXRpb25fdXJsGAEgASgJUg92ZX'
    'JpZmljYXRpb25VcmwSOQoKZXhwaXJlc19hdBgCIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1l'
    'c3RhbXBSCWV4cGlyZXNBdA==');

@$core.Deprecated('Use enrollmentTargetDescriptor instead')
const EnrollmentTarget$json = {
  '1': 'EnrollmentTarget',
  '2': [
    {'1': 'account_id', '3': 1, '4': 1, '5': 9, '10': 'accountId'},
    {'1': 'account_name', '3': 2, '4': 1, '5': 9, '10': 'accountName'},
    {'1': 'network_id', '3': 3, '4': 1, '5': 9, '10': 'networkId'},
    {'1': 'network_name', '3': 4, '4': 1, '5': 9, '10': 'networkName'},
    {
      '1': 'restriction',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.client.v0.Restriction',
      '10': 'restriction'
    },
  ],
};

/// Descriptor for `EnrollmentTarget`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List enrollmentTargetDescriptor = $convert.base64Decode(
    'ChBFbnJvbGxtZW50VGFyZ2V0Eh0KCmFjY291bnRfaWQYASABKAlSCWFjY291bnRJZBIhCgxhY2'
    'NvdW50X25hbWUYAiABKAlSC2FjY291bnROYW1lEh0KCm5ldHdvcmtfaWQYAyABKAlSCW5ldHdv'
    'cmtJZBIhCgxuZXR3b3JrX25hbWUYBCABKAlSC25ldHdvcmtOYW1lEjgKC3Jlc3RyaWN0aW9uGA'
    'UgASgLMhYuY2xpZW50LnYwLlJlc3RyaWN0aW9uUgtyZXN0cmljdGlvbg==');

@$core.Deprecated('Use enrollmentAttemptDescriptor instead')
const EnrollmentAttempt$json = {
  '1': 'EnrollmentAttempt',
  '2': [
    {'1': 'attempt_id', '3': 1, '4': 1, '5': 9, '10': 'attemptId'},
    {'1': 'request_id', '3': 2, '4': 1, '5': 9, '10': 'requestId'},
    {'1': 'profile_id', '3': 3, '4': 1, '5': 9, '10': 'profileId'},
    {
      '1': 'phase',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.client.v0.EnrollmentPhase',
      '10': 'phase'
    },
    {
      '1': 'certainty',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.client.v0.EnrollmentCertainty',
      '10': 'certainty'
    },
    {
      '1': 'metadata',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.client.v0.SnapshotMetadata',
      '10': 'metadata'
    },
    {
      '1': 'created_at',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {
      '1': 'deadline',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'deadline'
    },
    {
      '1': 'browser_action',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.client.v0.EnrollmentBrowserAction',
      '10': 'browserAction'
    },
    {
      '1': 'account_id',
      '3': 10,
      '4': 1,
      '5': 9,
      '9': 0,
      '10': 'accountId',
      '17': true
    },
    {
      '1': 'network_id',
      '3': 11,
      '4': 1,
      '5': 9,
      '9': 1,
      '10': 'networkId',
      '17': true
    },
    {
      '1': 'node_id',
      '3': 12,
      '4': 1,
      '5': 9,
      '9': 2,
      '10': 'nodeId',
      '17': true
    },
    {
      '1': 'restriction',
      '3': 13,
      '4': 1,
      '5': 11,
      '6': '.client.v0.Restriction',
      '10': 'restriction'
    },
    {
      '1': 'login_expires_at',
      '3': 14,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'loginExpiresAt'
    },
    {
      '1': 'approval_expires_at',
      '3': 15,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'approvalExpiresAt'
    },
    {
      '1': 'recovery_deadline',
      '3': 16,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'recoveryDeadline'
    },
    {
      '1': 'poll_after_seconds',
      '3': 17,
      '4': 1,
      '5': 13,
      '10': 'pollAfterSeconds'
    },
    {
      '1': 'mode',
      '3': 18,
      '4': 1,
      '5': 14,
      '6': '.client.v0.EnrollmentMode',
      '10': 'mode'
    },
    {'1': 'hostname', '3': 19, '4': 1, '5': 9, '10': 'hostname'},
  ],
  '8': [
    {'1': '_account_id'},
    {'1': '_network_id'},
    {'1': '_node_id'},
  ],
};

/// Descriptor for `EnrollmentAttempt`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List enrollmentAttemptDescriptor = $convert.base64Decode(
    'ChFFbnJvbGxtZW50QXR0ZW1wdBIdCgphdHRlbXB0X2lkGAEgASgJUglhdHRlbXB0SWQSHQoKcm'
    'VxdWVzdF9pZBgCIAEoCVIJcmVxdWVzdElkEh0KCnByb2ZpbGVfaWQYAyABKAlSCXByb2ZpbGVJ'
    'ZBIwCgVwaGFzZRgEIAEoDjIaLmNsaWVudC52MC5FbnJvbGxtZW50UGhhc2VSBXBoYXNlEjwKCW'
    'NlcnRhaW50eRgFIAEoDjIeLmNsaWVudC52MC5FbnJvbGxtZW50Q2VydGFpbnR5UgljZXJ0YWlu'
    'dHkSNwoIbWV0YWRhdGEYBiABKAsyGy5jbGllbnQudjAuU25hcHNob3RNZXRhZGF0YVIIbWV0YW'
    'RhdGESOQoKY3JlYXRlZF9hdBgHIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSCWNy'
    'ZWF0ZWRBdBI2CghkZWFkbGluZRgIIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSCG'
    'RlYWRsaW5lEkkKDmJyb3dzZXJfYWN0aW9uGAkgASgLMiIuY2xpZW50LnYwLkVucm9sbG1lbnRC'
    'cm93c2VyQWN0aW9uUg1icm93c2VyQWN0aW9uEiIKCmFjY291bnRfaWQYCiABKAlIAFIJYWNjb3'
    'VudElkiAEBEiIKCm5ldHdvcmtfaWQYCyABKAlIAVIJbmV0d29ya0lkiAEBEhwKB25vZGVfaWQY'
    'DCABKAlIAlIGbm9kZUlkiAEBEjgKC3Jlc3RyaWN0aW9uGA0gASgLMhYuY2xpZW50LnYwLlJlc3'
    'RyaWN0aW9uUgtyZXN0cmljdGlvbhJEChBsb2dpbl9leHBpcmVzX2F0GA4gASgLMhouZ29vZ2xl'
    'LnByb3RvYnVmLlRpbWVzdGFtcFIObG9naW5FeHBpcmVzQXQSSgoTYXBwcm92YWxfZXhwaXJlc1'
    '9hdBgPIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSEWFwcHJvdmFsRXhwaXJlc0F0'
    'EkcKEXJlY292ZXJ5X2RlYWRsaW5lGBAgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcF'
    'IQcmVjb3ZlcnlEZWFkbGluZRIsChJwb2xsX2FmdGVyX3NlY29uZHMYESABKA1SEHBvbGxBZnRl'
    'clNlY29uZHMSLQoEbW9kZRgSIAEoDjIZLmNsaWVudC52MC5FbnJvbGxtZW50TW9kZVIEbW9kZR'
    'IaCghob3N0bmFtZRgTIAEoCVIIaG9zdG5hbWVCDQoLX2FjY291bnRfaWRCDQoLX25ldHdvcmtf'
    'aWRCCgoIX25vZGVfaWQ=');

@$core.Deprecated('Use connectionIntentDescriptor instead')
const ConnectionIntent$json = {
  '1': 'ConnectionIntent',
  '2': [
    {
      '1': 'desired_state',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.client.v0.DesiredState',
      '10': 'desiredState'
    },
    {'1': 'reason_key', '3': 2, '4': 1, '5': 9, '10': 'reasonKey'},
    {
      '1': 'updated_at',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
  ],
};

/// Descriptor for `ConnectionIntent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List connectionIntentDescriptor = $convert.base64Decode(
    'ChBDb25uZWN0aW9uSW50ZW50EjwKDWRlc2lyZWRfc3RhdGUYASABKA4yFy5jbGllbnQudjAuRG'
    'VzaXJlZFN0YXRlUgxkZXNpcmVkU3RhdGUSHQoKcmVhc29uX2tleRgCIAEoCVIJcmVhc29uS2V5'
    'EjkKCnVwZGF0ZWRfYXQYAyABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUgl1cGRhdG'
    'VkQXQ=');

@$core.Deprecated('Use storedStatePresenceDescriptor instead')
const StoredStatePresence$json = {
  '1': 'StoredStatePresence',
  '2': [
    {
      '1': 'cached_map_present',
      '3': 1,
      '4': 1,
      '5': 8,
      '10': 'cachedMapPresent'
    },
    {'1': 'cached_map_valid', '3': 2, '4': 1, '5': 8, '10': 'cachedMapValid'},
    {
      '1': 'map_signing_trust_present',
      '3': 3,
      '4': 1,
      '5': 8,
      '10': 'mapSigningTrustPresent'
    },
    {'1': 'token_present', '3': 4, '4': 1, '5': 8, '10': 'tokenPresent'},
    {
      '1': 'device_fingerprint_present',
      '3': 6,
      '4': 1,
      '5': 8,
      '10': 'deviceFingerprintPresent'
    },
    {
      '1': 'identity_private_key_present',
      '3': 7,
      '4': 1,
      '5': 8,
      '10': 'identityPrivateKeyPresent'
    },
    {
      '1': 'tunnel_private_key_present',
      '3': 8,
      '4': 1,
      '5': 8,
      '10': 'tunnelPrivateKeyPresent'
    },
  ],
  '9': [
    {'1': 5, '2': 6},
  ],
};

/// Descriptor for `StoredStatePresence`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List storedStatePresenceDescriptor = $convert.base64Decode(
    'ChNTdG9yZWRTdGF0ZVByZXNlbmNlEiwKEmNhY2hlZF9tYXBfcHJlc2VudBgBIAEoCFIQY2FjaG'
    'VkTWFwUHJlc2VudBIoChBjYWNoZWRfbWFwX3ZhbGlkGAIgASgIUg5jYWNoZWRNYXBWYWxpZBI5'
    'ChltYXBfc2lnbmluZ190cnVzdF9wcmVzZW50GAMgASgIUhZtYXBTaWduaW5nVHJ1c3RQcmVzZW'
    '50EiMKDXRva2VuX3ByZXNlbnQYBCABKAhSDHRva2VuUHJlc2VudBI8ChpkZXZpY2VfZmluZ2Vy'
    'cHJpbnRfcHJlc2VudBgGIAEoCFIYZGV2aWNlRmluZ2VycHJpbnRQcmVzZW50Ej8KHGlkZW50aX'
    'R5X3ByaXZhdGVfa2V5X3ByZXNlbnQYByABKAhSGWlkZW50aXR5UHJpdmF0ZUtleVByZXNlbnQS'
    'OwoadHVubmVsX3ByaXZhdGVfa2V5X3ByZXNlbnQYCCABKAhSF3R1bm5lbFByaXZhdGVLZXlQcm'
    'VzZW50SgQIBRAG');

@$core.Deprecated('Use networkDescriptor instead')
const Network$json = {
  '1': 'Network',
  '2': [
    {'1': 'id', '3': 1, '4': 1, '5': 9, '10': 'id'},
    {'1': 'name', '3': 2, '4': 1, '5': 9, '10': 'name'},
    {'1': 'account_id', '3': 3, '4': 1, '5': 9, '10': 'accountId'},
    {'1': 'ipv4_cidr', '3': 4, '4': 1, '5': 9, '10': 'ipv4Cidr'},
    {'1': 'ipv6_cidr', '3': 5, '4': 1, '5': 9, '10': 'ipv6Cidr'},
    {
      '1': 'selection',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.client.v0.Restriction',
      '10': 'selection'
    },
  ],
};

/// Descriptor for `Network`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List networkDescriptor = $convert.base64Decode(
    'CgdOZXR3b3JrEg4KAmlkGAEgASgJUgJpZBISCgRuYW1lGAIgASgJUgRuYW1lEh0KCmFjY291bn'
    'RfaWQYAyABKAlSCWFjY291bnRJZBIbCglpcHY0X2NpZHIYBCABKAlSCGlwdjRDaWRyEhsKCWlw'
    'djZfY2lkchgFIAEoCVIIaXB2NkNpZHISNAoJc2VsZWN0aW9uGAYgASgLMhYuY2xpZW50LnYwLl'
    'Jlc3RyaWN0aW9uUglzZWxlY3Rpb24=');

@$core.Deprecated('Use profileDescriptor instead')
const Profile$json = {
  '1': 'Profile',
  '2': [
    {'1': 'id', '3': 1, '4': 1, '5': 9, '10': 'id'},
    {'1': 'display_name', '3': 2, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'control_origin', '3': 3, '4': 1, '5': 9, '10': 'controlOrigin'},
    {'1': 'account_id', '3': 4, '4': 1, '5': 9, '10': 'accountId'},
    {
      '1': 'identity_display_name',
      '3': 5,
      '4': 1,
      '5': 9,
      '10': 'identityDisplayName'
    },
    {
      '1': 'state',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.client.v0.ProfileState',
      '10': 'state'
    },
    {'1': 'active', '3': 7, '4': 1, '5': 8, '10': 'active'},
    {
      '1': 'selected_network_id',
      '3': 8,
      '4': 1,
      '5': 9,
      '10': 'selectedNetworkId'
    },
    {
      '1': 'selection',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.client.v0.Restriction',
      '10': 'selection'
    },
  ],
};

/// Descriptor for `Profile`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List profileDescriptor = $convert.base64Decode(
    'CgdQcm9maWxlEg4KAmlkGAEgASgJUgJpZBIhCgxkaXNwbGF5X25hbWUYAiABKAlSC2Rpc3BsYX'
    'lOYW1lEiUKDmNvbnRyb2xfb3JpZ2luGAMgASgJUg1jb250cm9sT3JpZ2luEh0KCmFjY291bnRf'
    'aWQYBCABKAlSCWFjY291bnRJZBIyChVpZGVudGl0eV9kaXNwbGF5X25hbWUYBSABKAlSE2lkZW'
    '50aXR5RGlzcGxheU5hbWUSLQoFc3RhdGUYBiABKA4yFy5jbGllbnQudjAuUHJvZmlsZVN0YXRl'
    'UgVzdGF0ZRIWCgZhY3RpdmUYByABKAhSBmFjdGl2ZRIuChNzZWxlY3RlZF9uZXR3b3JrX2lkGA'
    'ggASgJUhFzZWxlY3RlZE5ldHdvcmtJZBI0CglzZWxlY3Rpb24YCSABKAsyFi5jbGllbnQudjAu'
    'UmVzdHJpY3Rpb25SCXNlbGVjdGlvbg==');

@$core.Deprecated('Use sessionDescriptor instead')
const Session$json = {
  '1': 'Session',
  '2': [
    {
      '1': 'state',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.client.v0.SessionState',
      '10': 'state'
    },
    {
      '1': 'expires_at',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'expiresAt'
    },
    {
      '1': 'warning_at',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'warningAt'
    },
    {
      '1': 'renewal',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.client.v0.Restriction',
      '10': 'renewal'
    },
    {
      '1': 'seamless_renewal_supported',
      '3': 5,
      '4': 1,
      '5': 8,
      '10': 'seamlessRenewalSupported'
    },
  ],
};

/// Descriptor for `Session`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionDescriptor = $convert.base64Decode(
    'CgdTZXNzaW9uEi0KBXN0YXRlGAEgASgOMhcuY2xpZW50LnYwLlNlc3Npb25TdGF0ZVIFc3RhdG'
    'USOQoKZXhwaXJlc19hdBgCIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSCWV4cGly'
    'ZXNBdBI5Cgp3YXJuaW5nX2F0GAMgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJd2'
    'FybmluZ0F0EjAKB3JlbmV3YWwYBCABKAsyFi5jbGllbnQudjAuUmVzdHJpY3Rpb25SB3JlbmV3'
    'YWwSPAoac2VhbWxlc3NfcmVuZXdhbF9zdXBwb3J0ZWQYBSABKAhSGHNlYW1sZXNzUmVuZXdhbF'
    'N1cHBvcnRlZA==');

@$core.Deprecated('Use sessionLoginBrowserActionDescriptor instead')
const SessionLoginBrowserAction$json = {
  '1': 'SessionLoginBrowserAction',
  '2': [
    {'1': 'verification_url', '3': 1, '4': 1, '5': 9, '10': 'verificationUrl'},
    {
      '1': 'expires_at',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'expiresAt'
    },
  ],
};

/// Descriptor for `SessionLoginBrowserAction`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionLoginBrowserActionDescriptor = $convert.base64Decode(
    'ChlTZXNzaW9uTG9naW5Ccm93c2VyQWN0aW9uEikKEHZlcmlmaWNhdGlvbl91cmwYASABKAlSD3'
    'ZlcmlmaWNhdGlvblVybBI5CgpleHBpcmVzX2F0GAIgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRp'
    'bWVzdGFtcFIJZXhwaXJlc0F0');

@$core.Deprecated('Use sessionLoginAttemptDescriptor instead')
const SessionLoginAttempt$json = {
  '1': 'SessionLoginAttempt',
  '2': [
    {'1': 'attempt_id', '3': 1, '4': 1, '5': 9, '10': 'attemptId'},
    {'1': 'request_id', '3': 2, '4': 1, '5': 9, '10': 'requestId'},
    {'1': 'profile_id', '3': 3, '4': 1, '5': 9, '10': 'profileId'},
    {
      '1': 'phase',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.client.v0.SessionLoginPhase',
      '10': 'phase'
    },
    {
      '1': 'metadata',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.client.v0.SnapshotMetadata',
      '10': 'metadata'
    },
    {
      '1': 'created_at',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {
      '1': 'deadline',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'deadline'
    },
    {
      '1': 'browser_action',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.client.v0.SessionLoginBrowserAction',
      '10': 'browserAction'
    },
    {
      '1': 'restriction',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.client.v0.Restriction',
      '10': 'restriction'
    },
    {
      '1': 'session',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.client.v0.Session',
      '10': 'session'
    },
    {
      '1': 'poll_after_seconds',
      '3': 11,
      '4': 1,
      '5': 13,
      '10': 'pollAfterSeconds'
    },
    {
      '1': 'purpose',
      '3': 12,
      '4': 1,
      '5': 14,
      '6': '.client.v0.SessionLoginPurpose',
      '10': 'purpose'
    },
  ],
};

/// Descriptor for `SessionLoginAttempt`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionLoginAttemptDescriptor = $convert.base64Decode(
    'ChNTZXNzaW9uTG9naW5BdHRlbXB0Eh0KCmF0dGVtcHRfaWQYASABKAlSCWF0dGVtcHRJZBIdCg'
    'pyZXF1ZXN0X2lkGAIgASgJUglyZXF1ZXN0SWQSHQoKcHJvZmlsZV9pZBgDIAEoCVIJcHJvZmls'
    'ZUlkEjIKBXBoYXNlGAQgASgOMhwuY2xpZW50LnYwLlNlc3Npb25Mb2dpblBoYXNlUgVwaGFzZR'
    'I3CghtZXRhZGF0YRgFIAEoCzIbLmNsaWVudC52MC5TbmFwc2hvdE1ldGFkYXRhUghtZXRhZGF0'
    'YRI5CgpjcmVhdGVkX2F0GAYgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJY3JlYX'
    'RlZEF0EjYKCGRlYWRsaW5lGAcgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIIZGVh'
    'ZGxpbmUSSwoOYnJvd3Nlcl9hY3Rpb24YCCABKAsyJC5jbGllbnQudjAuU2Vzc2lvbkxvZ2luQn'
    'Jvd3NlckFjdGlvblINYnJvd3NlckFjdGlvbhI4CgtyZXN0cmljdGlvbhgJIAEoCzIWLmNsaWVu'
    'dC52MC5SZXN0cmljdGlvblILcmVzdHJpY3Rpb24SLAoHc2Vzc2lvbhgKIAEoCzISLmNsaWVudC'
    '52MC5TZXNzaW9uUgdzZXNzaW9uEiwKEnBvbGxfYWZ0ZXJfc2Vjb25kcxgLIAEoDVIQcG9sbEFm'
    'dGVyU2Vjb25kcxI4CgdwdXJwb3NlGAwgASgOMh4uY2xpZW50LnYwLlNlc3Npb25Mb2dpblB1cn'
    'Bvc2VSB3B1cnBvc2U=');

@$core.Deprecated('Use recoveryDescriptor instead')
const Recovery$json = {
  '1': 'Recovery',
  '2': [
    {
      '1': 'state',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.client.v0.ServiceState',
      '10': 'state'
    },
    {
      '1': 'failure',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.client.v0.Failure',
      '10': 'failure'
    },
  ],
};

/// Descriptor for `Recovery`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List recoveryDescriptor = $convert.base64Decode(
    'CghSZWNvdmVyeRItCgVzdGF0ZRgBIAEoDjIXLmNsaWVudC52MC5TZXJ2aWNlU3RhdGVSBXN0YX'
    'RlEiwKB2ZhaWx1cmUYAiABKAsyEi5jbGllbnQudjAuRmFpbHVyZVIHZmFpbHVyZQ==');

@$core.Deprecated('Use serverIdentityDescriptor instead')
const ServerIdentity$json = {
  '1': 'ServerIdentity',
  '2': [
    {'1': 'profile_id', '3': 1, '4': 1, '5': 9, '10': 'profileId'},
    {'1': 'control_origin', '3': 2, '4': 1, '5': 9, '10': 'controlOrigin'},
    {'1': 'trusted_key_id', '3': 3, '4': 1, '5': 9, '10': 'trustedKeyId'},
    {'1': 'announced_key_id', '3': 4, '4': 1, '5': 9, '10': 'announcedKeyId'},
    {'1': 'changed', '3': 5, '4': 1, '5': 8, '10': 'changed'},
    {'1': 'announcement_id', '3': 6, '4': 1, '5': 9, '10': 'announcementId'},
  ],
};

/// Descriptor for `ServerIdentity`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List serverIdentityDescriptor = $convert.base64Decode(
    'Cg5TZXJ2ZXJJZGVudGl0eRIdCgpwcm9maWxlX2lkGAEgASgJUglwcm9maWxlSWQSJQoOY29udH'
    'JvbF9vcmlnaW4YAiABKAlSDWNvbnRyb2xPcmlnaW4SJAoOdHJ1c3RlZF9rZXlfaWQYAyABKAlS'
    'DHRydXN0ZWRLZXlJZBIoChBhbm5vdW5jZWRfa2V5X2lkGAQgASgJUg5hbm5vdW5jZWRLZXlJZB'
    'IYCgdjaGFuZ2VkGAUgASgIUgdjaGFuZ2VkEicKD2Fubm91bmNlbWVudF9pZBgGIAEoCVIOYW5u'
    'b3VuY2VtZW50SWQ=');

@$core.Deprecated('Use endpointDescriptor instead')
const Endpoint$json = {
  '1': 'Endpoint',
  '2': [
    {'1': 'id', '3': 1, '4': 1, '5': 9, '10': 'id'},
    {'1': 'address', '3': 2, '4': 1, '5': 9, '10': 'address'},
    {'1': 'protocol', '3': 3, '4': 1, '5': 9, '10': 'protocol'},
    {'1': 'priority', '3': 4, '4': 1, '5': 13, '10': 'priority'},
  ],
};

/// Descriptor for `Endpoint`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List endpointDescriptor = $convert.base64Decode(
    'CghFbmRwb2ludBIOCgJpZBgBIAEoCVICaWQSGAoHYWRkcmVzcxgCIAEoCVIHYWRkcmVzcxIaCg'
    'hwcm90b2NvbBgDIAEoCVIIcHJvdG9jb2wSGgoIcHJpb3JpdHkYBCABKA1SCHByaW9yaXR5');

@$core.Deprecated('Use pathCandidateDescriptor instead')
const PathCandidate$json = {
  '1': 'PathCandidate',
  '2': [
    {
      '1': 'kind',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.client.v0.PathKind',
      '10': 'kind'
    },
    {
      '1': 'health',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.client.v0.PathHealth',
      '10': 'health'
    },
    {'1': 'endpoint', '3': 3, '4': 1, '5': 9, '10': 'endpoint'},
    {'1': 'relay_id', '3': 4, '4': 1, '5': 9, '10': 'relayId'},
    {'1': 'protocol', '3': 5, '4': 1, '5': 9, '10': 'protocol'},
    {'1': 'priority', '3': 6, '4': 1, '5': 13, '10': 'priority'},
    {
      '1': 'rtt',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Duration',
      '10': 'rtt'
    },
    {
      '1': 'checked_at',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'checkedAt'
    },
    {
      '1': 'last_reachable_at',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'lastReachableAt'
    },
    {
      '1': 'consecutive_failures',
      '3': 10,
      '4': 1,
      '5': 13,
      '10': 'consecutiveFailures'
    },
    {'1': 'reason_key', '3': 11, '4': 1, '5': 9, '10': 'reasonKey'},
    {'1': 'tier', '3': 12, '4': 1, '5': 9, '10': 'tier'},
    {
      '1': 'probe_statistics',
      '3': 13,
      '4': 1,
      '5': 11,
      '6': '.client.v0.PathProbeStatistics',
      '10': 'probeStatistics'
    },
  ],
};

/// Descriptor for `PathCandidate`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List pathCandidateDescriptor = $convert.base64Decode(
    'Cg1QYXRoQ2FuZGlkYXRlEicKBGtpbmQYASABKA4yEy5jbGllbnQudjAuUGF0aEtpbmRSBGtpbm'
    'QSLQoGaGVhbHRoGAIgASgOMhUuY2xpZW50LnYwLlBhdGhIZWFsdGhSBmhlYWx0aBIaCghlbmRw'
    'b2ludBgDIAEoCVIIZW5kcG9pbnQSGQoIcmVsYXlfaWQYBCABKAlSB3JlbGF5SWQSGgoIcHJvdG'
    '9jb2wYBSABKAlSCHByb3RvY29sEhoKCHByaW9yaXR5GAYgASgNUghwcmlvcml0eRIrCgNydHQY'
    'ByABKAsyGS5nb29nbGUucHJvdG9idWYuRHVyYXRpb25SA3J0dBI5CgpjaGVja2VkX2F0GAggAS'
    'gLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJY2hlY2tlZEF0EkYKEWxhc3RfcmVhY2hh'
    'YmxlX2F0GAkgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIPbGFzdFJlYWNoYWJsZU'
    'F0EjEKFGNvbnNlY3V0aXZlX2ZhaWx1cmVzGAogASgNUhNjb25zZWN1dGl2ZUZhaWx1cmVzEh0K'
    'CnJlYXNvbl9rZXkYCyABKAlSCXJlYXNvbktleRISCgR0aWVyGAwgASgJUgR0aWVyEkkKEHByb2'
    'JlX3N0YXRpc3RpY3MYDSABKAsyHi5jbGllbnQudjAuUGF0aFByb2JlU3RhdGlzdGljc1IPcHJv'
    'YmVTdGF0aXN0aWNz');

@$core.Deprecated('Use pathProbeStatisticsDescriptor instead')
const PathProbeStatistics$json = {
  '1': 'PathProbeStatistics',
  '2': [
    {'1': 'completed', '3': 1, '4': 1, '5': 4, '10': 'completed'},
    {'1': 'timed_out', '3': 2, '4': 1, '5': 4, '10': 'timedOut'},
    {
      '1': 'started_at',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'startedAt'
    },
    {
      '1': 'measured_at',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'measuredAt'
    },
  ],
};

/// Descriptor for `PathProbeStatistics`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List pathProbeStatisticsDescriptor = $convert.base64Decode(
    'ChNQYXRoUHJvYmVTdGF0aXN0aWNzEhwKCWNvbXBsZXRlZBgBIAEoBFIJY29tcGxldGVkEhsKCX'
    'RpbWVkX291dBgCIAEoBFIIdGltZWRPdXQSOQoKc3RhcnRlZF9hdBgDIAEoCzIaLmdvb2dsZS5w'
    'cm90b2J1Zi5UaW1lc3RhbXBSCXN0YXJ0ZWRBdBI7CgttZWFzdXJlZF9hdBgEIAEoCzIaLmdvb2'
    'dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSCm1lYXN1cmVkQXQ=');

@$core.Deprecated('Use peerDescriptor instead')
const Peer$json = {
  '1': 'Peer',
  '2': [
    {'1': 'id', '3': 1, '4': 1, '5': 9, '10': 'id'},
    {'1': 'hostname', '3': 2, '4': 1, '5': 9, '10': 'hostname'},
    {
      '1': 'overlay_addresses',
      '3': 3,
      '4': 3,
      '5': 9,
      '10': 'overlayAddresses'
    },
    {
      '1': 'candidates',
      '3': 4,
      '4': 3,
      '5': 11,
      '6': '.client.v0.PathCandidate',
      '10': 'candidates'
    },
    {
      '1': 'selected_path',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.client.v0.PathKind',
      '10': 'selectedPath'
    },
    {
      '1': 'selected_endpoint',
      '3': 6,
      '4': 1,
      '5': 9,
      '10': 'selectedEndpoint'
    },
    {
      '1': 'last_transition_at',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'lastTransitionAt'
    },
    {
      '1': 'selection_reason_key',
      '3': 8,
      '4': 1,
      '5': 9,
      '10': 'selectionReasonKey'
    },
    {
      '1': 'transport',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.client.v0.PeerTransportStatus',
      '10': 'transport'
    },
  ],
};

/// Descriptor for `Peer`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List peerDescriptor = $convert.base64Decode(
    'CgRQZWVyEg4KAmlkGAEgASgJUgJpZBIaCghob3N0bmFtZRgCIAEoCVIIaG9zdG5hbWUSKwoRb3'
    'ZlcmxheV9hZGRyZXNzZXMYAyADKAlSEG92ZXJsYXlBZGRyZXNzZXMSOAoKY2FuZGlkYXRlcxgE'
    'IAMoCzIYLmNsaWVudC52MC5QYXRoQ2FuZGlkYXRlUgpjYW5kaWRhdGVzEjgKDXNlbGVjdGVkX3'
    'BhdGgYBSABKA4yEy5jbGllbnQudjAuUGF0aEtpbmRSDHNlbGVjdGVkUGF0aBIrChFzZWxlY3Rl'
    'ZF9lbmRwb2ludBgGIAEoCVIQc2VsZWN0ZWRFbmRwb2ludBJIChJsYXN0X3RyYW5zaXRpb25fYX'
    'QYByABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUhBsYXN0VHJhbnNpdGlvbkF0EjAK'
    'FHNlbGVjdGlvbl9yZWFzb25fa2V5GAggASgJUhJzZWxlY3Rpb25SZWFzb25LZXkSPAoJdHJhbn'
    'Nwb3J0GAkgASgLMh4uY2xpZW50LnYwLlBlZXJUcmFuc3BvcnRTdGF0dXNSCXRyYW5zcG9ydA==');

@$core.Deprecated('Use peerTransportStatusDescriptor instead')
const PeerTransportStatus$json = {
  '1': 'PeerTransportStatus',
  '2': [
    {'1': 'peer_id', '3': 1, '4': 1, '5': 9, '10': 'peerId'},
    {
      '1': 'selected_path',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.client.v0.PathKind',
      '10': 'selectedPath'
    },
    {'1': 'engine', '3': 3, '4': 1, '5': 9, '10': 'engine'},
    {'1': 'protocol_version', '3': 4, '4': 1, '5': 9, '10': 'protocolVersion'},
    {
      '1': 'transport_profile_id',
      '3': 5,
      '4': 1,
      '5': 9,
      '10': 'transportProfileId'
    },
    {
      '1': 'transport_profile_revision',
      '3': 6,
      '4': 1,
      '5': 4,
      '10': 'transportProfileRevision'
    },
    {
      '1': 'search_state',
      '3': 7,
      '4': 1,
      '5': 14,
      '6': '.client.v0.TransportSearchState',
      '10': 'searchState'
    },
    {'1': 'reason_key', '3': 8, '4': 1, '5': 9, '10': 'reasonKey'},
    {
      '1': 'checked_at',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'checkedAt'
    },
    {
      '1': 'next_search_at',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'nextSearchAt'
    },
    {
      '1': 'direct_attempt',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.client.v0.DirectAttemptObservation',
      '10': 'directAttempt'
    },
    {
      '1': 'selected_candidate',
      '3': 12,
      '4': 1,
      '5': 11,
      '6': '.client.v0.PathCandidate',
      '10': 'selectedCandidate'
    },
    {
      '1': 'requested_crypto_suite',
      '3': 13,
      '4': 1,
      '5': 9,
      '10': 'requestedCryptoSuite'
    },
    {
      '1': 'established_crypto_suite',
      '3': 14,
      '4': 1,
      '5': 9,
      '10': 'establishedCryptoSuite'
    },
  ],
};

/// Descriptor for `PeerTransportStatus`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List peerTransportStatusDescriptor = $convert.base64Decode(
    'ChNQZWVyVHJhbnNwb3J0U3RhdHVzEhcKB3BlZXJfaWQYASABKAlSBnBlZXJJZBI4Cg1zZWxlY3'
    'RlZF9wYXRoGAIgASgOMhMuY2xpZW50LnYwLlBhdGhLaW5kUgxzZWxlY3RlZFBhdGgSFgoGZW5n'
    'aW5lGAMgASgJUgZlbmdpbmUSKQoQcHJvdG9jb2xfdmVyc2lvbhgEIAEoCVIPcHJvdG9jb2xWZX'
    'JzaW9uEjAKFHRyYW5zcG9ydF9wcm9maWxlX2lkGAUgASgJUhJ0cmFuc3BvcnRQcm9maWxlSWQS'
    'PAoadHJhbnNwb3J0X3Byb2ZpbGVfcmV2aXNpb24YBiABKARSGHRyYW5zcG9ydFByb2ZpbGVSZX'
    'Zpc2lvbhJCCgxzZWFyY2hfc3RhdGUYByABKA4yHy5jbGllbnQudjAuVHJhbnNwb3J0U2VhcmNo'
    'U3RhdGVSC3NlYXJjaFN0YXRlEh0KCnJlYXNvbl9rZXkYCCABKAlSCXJlYXNvbktleRI5CgpjaG'
    'Vja2VkX2F0GAkgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJY2hlY2tlZEF0EkAK'
    'Dm5leHRfc2VhcmNoX2F0GAogASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIMbmV4dF'
    'NlYXJjaEF0EkoKDmRpcmVjdF9hdHRlbXB0GAsgASgLMiMuY2xpZW50LnYwLkRpcmVjdEF0dGVt'
    'cHRPYnNlcnZhdGlvblINZGlyZWN0QXR0ZW1wdBJHChJzZWxlY3RlZF9jYW5kaWRhdGUYDCABKA'
    'syGC5jbGllbnQudjAuUGF0aENhbmRpZGF0ZVIRc2VsZWN0ZWRDYW5kaWRhdGUSNAoWcmVxdWVz'
    'dGVkX2NyeXB0b19zdWl0ZRgNIAEoCVIUcmVxdWVzdGVkQ3J5cHRvU3VpdGUSOAoYZXN0YWJsaX'
    'NoZWRfY3J5cHRvX3N1aXRlGA4gASgJUhZlc3RhYmxpc2hlZENyeXB0b1N1aXRl');

@$core.Deprecated('Use directAttemptObservationDescriptor instead')
const DirectAttemptObservation$json = {
  '1': 'DirectAttemptObservation',
  '2': [
    {'1': 'attempt_id', '3': 1, '4': 1, '5': 9, '10': 'attemptId'},
    {
      '1': 'expires_at',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'expiresAt'
    },
    {
      '1': 'received_probe_port',
      '3': 3,
      '4': 1,
      '5': 13,
      '10': 'receivedProbePort'
    },
    {
      '1': 'confirmed_reply_port',
      '3': 4,
      '4': 1,
      '5': 13,
      '10': 'confirmedReplyPort'
    },
    {
      '1': 'encrypted_exchange',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.client.v0.DirectExchangeState',
      '10': 'encryptedExchange'
    },
  ],
};

/// Descriptor for `DirectAttemptObservation`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List directAttemptObservationDescriptor = $convert.base64Decode(
    'ChhEaXJlY3RBdHRlbXB0T2JzZXJ2YXRpb24SHQoKYXR0ZW1wdF9pZBgBIAEoCVIJYXR0ZW1wdE'
    'lkEjkKCmV4cGlyZXNfYXQYAiABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUglleHBp'
    'cmVzQXQSLgoTcmVjZWl2ZWRfcHJvYmVfcG9ydBgDIAEoDVIRcmVjZWl2ZWRQcm9iZVBvcnQSMA'
    'oUY29uZmlybWVkX3JlcGx5X3BvcnQYBCABKA1SEmNvbmZpcm1lZFJlcGx5UG9ydBJNChJlbmNy'
    'eXB0ZWRfZXhjaGFuZ2UYBSABKA4yHi5jbGllbnQudjAuRGlyZWN0RXhjaGFuZ2VTdGF0ZVIRZW'
    '5jcnlwdGVkRXhjaGFuZ2U=');

@$core.Deprecated('Use agentStatusDescriptor instead')
const AgentStatus$json = {
  '1': 'AgentStatus',
  '2': [
    {
      '1': 'snapshot_state',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.client.v0.AgentSnapshotState',
      '10': 'snapshotState'
    },
    {'1': 'map_revision', '3': 2, '4': 1, '5': 4, '10': 'mapRevision'},
    {
      '1': 'target_map_revision',
      '3': 3,
      '4': 1,
      '5': 4,
      '10': 'targetMapRevision'
    },
    {
      '1': 'generated_at',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'generatedAt'
    },
    {
      '1': 'connection_paused',
      '3': 5,
      '4': 1,
      '5': 8,
      '10': 'connectionPaused'
    },
    {'1': 'node_id', '3': 6, '4': 1, '5': 9, '10': 'nodeId'},
    {'1': 'network_id', '3': 7, '4': 1, '5': 9, '10': 'networkId'},
    {
      '1': 'overlay_addresses',
      '3': 8,
      '4': 3,
      '5': 9,
      '10': 'overlayAddresses'
    },
    {'1': 'peer_count', '3': 9, '4': 1, '5': 13, '10': 'peerCount'},
    {'1': 'stun_ok', '3': 10, '4': 1, '5': 8, '10': 'stunOk'},
    {'1': 'relay_ok', '3': 11, '4': 1, '5': 8, '10': 'relayOk'},
    {
      '1': 'selected_relay',
      '3': 12,
      '4': 1,
      '5': 11,
      '6': '.client.v0.Endpoint',
      '10': 'selectedRelay'
    },
    {
      '1': 'relay_attempt_count',
      '3': 13,
      '4': 1,
      '5': 13,
      '10': 'relayAttemptCount'
    },
    {
      '1': 'direct_path_count',
      '3': 14,
      '4': 1,
      '5': 13,
      '10': 'directPathCount'
    },
    {'1': 'relay_path_count', '3': 15, '4': 1, '5': 13, '10': 'relayPathCount'},
    {
      '1': 'last_failure',
      '3': 16,
      '4': 1,
      '5': 11,
      '6': '.client.v0.Failure',
      '10': 'lastFailure'
    },
  ],
};

/// Descriptor for `AgentStatus`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List agentStatusDescriptor = $convert.base64Decode(
    'CgtBZ2VudFN0YXR1cxJECg5zbmFwc2hvdF9zdGF0ZRgBIAEoDjIdLmNsaWVudC52MC5BZ2VudF'
    'NuYXBzaG90U3RhdGVSDXNuYXBzaG90U3RhdGUSIQoMbWFwX3JldmlzaW9uGAIgASgEUgttYXBS'
    'ZXZpc2lvbhIuChN0YXJnZXRfbWFwX3JldmlzaW9uGAMgASgEUhF0YXJnZXRNYXBSZXZpc2lvbh'
    'I9CgxnZW5lcmF0ZWRfYXQYBCABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUgtnZW5l'
    'cmF0ZWRBdBIrChFjb25uZWN0aW9uX3BhdXNlZBgFIAEoCFIQY29ubmVjdGlvblBhdXNlZBIXCg'
    'dub2RlX2lkGAYgASgJUgZub2RlSWQSHQoKbmV0d29ya19pZBgHIAEoCVIJbmV0d29ya0lkEisK'
    'EW92ZXJsYXlfYWRkcmVzc2VzGAggAygJUhBvdmVybGF5QWRkcmVzc2VzEh0KCnBlZXJfY291bn'
    'QYCSABKA1SCXBlZXJDb3VudBIXCgdzdHVuX29rGAogASgIUgZzdHVuT2sSGQoIcmVsYXlfb2sY'
    'CyABKAhSB3JlbGF5T2sSOgoOc2VsZWN0ZWRfcmVsYXkYDCABKAsyEy5jbGllbnQudjAuRW5kcG'
    '9pbnRSDXNlbGVjdGVkUmVsYXkSLgoTcmVsYXlfYXR0ZW1wdF9jb3VudBgNIAEoDVIRcmVsYXlB'
    'dHRlbXB0Q291bnQSKgoRZGlyZWN0X3BhdGhfY291bnQYDiABKA1SD2RpcmVjdFBhdGhDb3VudB'
    'IoChByZWxheV9wYXRoX2NvdW50GA8gASgNUg5yZWxheVBhdGhDb3VudBI1CgxsYXN0X2ZhaWx1'
    'cmUYECABKAsyEi5jbGllbnQudjAuRmFpbHVyZVILbGFzdEZhaWx1cmU=');

@$core.Deprecated('Use controlProbeDescriptor instead')
const ControlProbe$json = {
  '1': 'ControlProbe',
  '2': [
    {'1': 'ok', '3': 1, '4': 1, '5': 8, '10': 'ok'},
    {'1': 'origin', '3': 2, '4': 1, '5': 9, '10': 'origin'},
    {'1': 'http_status', '3': 3, '4': 1, '5': 13, '10': 'httpStatus'},
    {
      '1': 'failure',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.client.v0.Failure',
      '10': 'failure'
    },
    {
      '1': 'attempts',
      '3': 5,
      '4': 3,
      '5': 11,
      '6': '.client.v0.ControlProbe',
      '10': 'attempts'
    },
  ],
};

/// Descriptor for `ControlProbe`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List controlProbeDescriptor = $convert.base64Decode(
    'CgxDb250cm9sUHJvYmUSDgoCb2sYASABKAhSAm9rEhYKBm9yaWdpbhgCIAEoCVIGb3JpZ2luEh'
    '8KC2h0dHBfc3RhdHVzGAMgASgNUgpodHRwU3RhdHVzEiwKB2ZhaWx1cmUYBCABKAsyEi5jbGll'
    'bnQudjAuRmFpbHVyZVIHZmFpbHVyZRIzCghhdHRlbXB0cxgFIAMoCzIXLmNsaWVudC52MC5Db2'
    '50cm9sUHJvYmVSCGF0dGVtcHRz');

@$core.Deprecated('Use statusDescriptor instead')
const Status$json = {
  '1': 'Status',
  '2': [
    {
      '1': 'metadata',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.SnapshotMetadata',
      '10': 'metadata'
    },
    {
      '1': 'service_state',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.client.v0.ServiceState',
      '10': 'serviceState'
    },
    {
      '1': 'control_state',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.client.v0.ControlState',
      '10': 'controlState'
    },
    {
      '1': 'intent',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ConnectionIntent',
      '10': 'intent'
    },
    {
      '1': 'user_disconnected',
      '3': 5,
      '4': 1,
      '5': 8,
      '10': 'userDisconnected'
    },
    {'1': 'active_profile_id', '3': 6, '4': 1, '5': 9, '10': 'activeProfileId'},
    {'1': 'account_id', '3': 7, '4': 1, '5': 9, '10': 'accountId'},
    {'1': 'node_id', '3': 8, '4': 1, '5': 9, '10': 'nodeId'},
    {'1': 'hostname', '3': 9, '4': 1, '5': 9, '10': 'hostname'},
    {
      '1': 'network',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.client.v0.Network',
      '10': 'network'
    },
    {'1': 'ephemeral', '3': 11, '4': 1, '5': 8, '10': 'ephemeral'},
    {
      '1': 'overlay_addresses',
      '3': 14,
      '4': 3,
      '5': 9,
      '10': 'overlayAddresses'
    },
    {'1': 'map_revision', '3': 15, '4': 1, '5': 4, '10': 'mapRevision'},
    {'1': 'peer_count', '3': 16, '4': 1, '5': 13, '10': 'peerCount'},
    {
      '1': 'stored_state',
      '3': 17,
      '4': 1,
      '5': 11,
      '6': '.client.v0.StoredStatePresence',
      '10': 'storedState'
    },
    {
      '1': 'recovery',
      '3': 18,
      '4': 1,
      '5': 11,
      '6': '.client.v0.Recovery',
      '10': 'recovery'
    },
    {
      '1': 'session',
      '3': 19,
      '4': 1,
      '5': 11,
      '6': '.client.v0.Session',
      '10': 'session'
    },
    {
      '1': 'agent',
      '3': 20,
      '4': 1,
      '5': 11,
      '6': '.client.v0.AgentStatus',
      '10': 'agent'
    },
    {
      '1': 'control',
      '3': 21,
      '4': 1,
      '5': 11,
      '6': '.client.v0.ControlProbe',
      '10': 'control'
    },
    {
      '1': 'stun_endpoints',
      '3': 22,
      '4': 3,
      '5': 11,
      '6': '.client.v0.Endpoint',
      '10': 'stunEndpoints'
    },
    {
      '1': 'relay_endpoints',
      '3': 23,
      '4': 3,
      '5': 11,
      '6': '.client.v0.Endpoint',
      '10': 'relayEndpoints'
    },
    {
      '1': 'failures',
      '3': 24,
      '4': 3,
      '5': 11,
      '6': '.client.v0.Failure',
      '10': 'failures'
    },
    {'1': 'route_table', '3': 25, '4': 1, '5': 9, '10': 'routeTable'},
    {
      '1': 'connection_phase',
      '3': 26,
      '4': 1,
      '5': 14,
      '6': '.client.v0.ConnectionPhase',
      '10': 'connectionPhase'
    },
    {
      '1': 'peer_transports',
      '3': 29,
      '4': 3,
      '5': 11,
      '6': '.client.v0.PeerTransportStatus',
      '10': 'peerTransports'
    },
    {
      '1': 'windows_update_policy',
      '3': 30,
      '4': 1,
      '5': 11,
      '6': '.client.v0.WindowsUpdatePolicy',
      '10': 'windowsUpdatePolicy'
    },
    {
      '1': 'endpoint_exchange',
      '3': 31,
      '4': 1,
      '5': 11,
      '6': '.client.v0.EndpointExchange',
      '10': 'endpointExchange'
    },
    {
      '1': 'api_link',
      '3': 32,
      '4': 1,
      '5': 11,
      '6': '.client.v0.LinkObservation',
      '10': 'apiLink'
    },
    {
      '1': 'relay_link',
      '3': 33,
      '4': 1,
      '5': 11,
      '6': '.client.v0.LinkObservation',
      '10': 'relayLink'
    },
  ],
  '9': [
    {'1': 28, '2': 29},
  ],
};

/// Descriptor for `Status`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List statusDescriptor = $convert.base64Decode(
    'CgZTdGF0dXMSNwoIbWV0YWRhdGEYASABKAsyGy5jbGllbnQudjAuU25hcHNob3RNZXRhZGF0YV'
    'IIbWV0YWRhdGESPAoNc2VydmljZV9zdGF0ZRgCIAEoDjIXLmNsaWVudC52MC5TZXJ2aWNlU3Rh'
    'dGVSDHNlcnZpY2VTdGF0ZRI8Cg1jb250cm9sX3N0YXRlGAMgASgOMhcuY2xpZW50LnYwLkNvbn'
    'Ryb2xTdGF0ZVIMY29udHJvbFN0YXRlEjMKBmludGVudBgEIAEoCzIbLmNsaWVudC52MC5Db25u'
    'ZWN0aW9uSW50ZW50UgZpbnRlbnQSKwoRdXNlcl9kaXNjb25uZWN0ZWQYBSABKAhSEHVzZXJEaX'
    'Njb25uZWN0ZWQSKgoRYWN0aXZlX3Byb2ZpbGVfaWQYBiABKAlSD2FjdGl2ZVByb2ZpbGVJZBId'
    'CgphY2NvdW50X2lkGAcgASgJUglhY2NvdW50SWQSFwoHbm9kZV9pZBgIIAEoCVIGbm9kZUlkEh'
    'oKCGhvc3RuYW1lGAkgASgJUghob3N0bmFtZRIsCgduZXR3b3JrGAogASgLMhIuY2xpZW50LnYw'
    'Lk5ldHdvcmtSB25ldHdvcmsSHAoJZXBoZW1lcmFsGAsgASgIUgllcGhlbWVyYWwSKwoRb3Zlcm'
    'xheV9hZGRyZXNzZXMYDiADKAlSEG92ZXJsYXlBZGRyZXNzZXMSIQoMbWFwX3JldmlzaW9uGA8g'
    'ASgEUgttYXBSZXZpc2lvbhIdCgpwZWVyX2NvdW50GBAgASgNUglwZWVyQ291bnQSQQoMc3Rvcm'
    'VkX3N0YXRlGBEgASgLMh4uY2xpZW50LnYwLlN0b3JlZFN0YXRlUHJlc2VuY2VSC3N0b3JlZFN0'
    'YXRlEi8KCHJlY292ZXJ5GBIgASgLMhMuY2xpZW50LnYwLlJlY292ZXJ5UghyZWNvdmVyeRIsCg'
    'dzZXNzaW9uGBMgASgLMhIuY2xpZW50LnYwLlNlc3Npb25SB3Nlc3Npb24SLAoFYWdlbnQYFCAB'
    'KAsyFi5jbGllbnQudjAuQWdlbnRTdGF0dXNSBWFnZW50EjEKB2NvbnRyb2wYFSABKAsyFy5jbG'
    'llbnQudjAuQ29udHJvbFByb2JlUgdjb250cm9sEjoKDnN0dW5fZW5kcG9pbnRzGBYgAygLMhMu'
    'Y2xpZW50LnYwLkVuZHBvaW50Ug1zdHVuRW5kcG9pbnRzEjwKD3JlbGF5X2VuZHBvaW50cxgXIA'
    'MoCzITLmNsaWVudC52MC5FbmRwb2ludFIOcmVsYXlFbmRwb2ludHMSLgoIZmFpbHVyZXMYGCAD'
    'KAsyEi5jbGllbnQudjAuRmFpbHVyZVIIZmFpbHVyZXMSHwoLcm91dGVfdGFibGUYGSABKAlSCn'
    'JvdXRlVGFibGUSRQoQY29ubmVjdGlvbl9waGFzZRgaIAEoDjIaLmNsaWVudC52MC5Db25uZWN0'
    'aW9uUGhhc2VSD2Nvbm5lY3Rpb25QaGFzZRJHCg9wZWVyX3RyYW5zcG9ydHMYHSADKAsyHi5jbG'
    'llbnQudjAuUGVlclRyYW5zcG9ydFN0YXR1c1IOcGVlclRyYW5zcG9ydHMSUgoVd2luZG93c191'
    'cGRhdGVfcG9saWN5GB4gASgLMh4uY2xpZW50LnYwLldpbmRvd3NVcGRhdGVQb2xpY3lSE3dpbm'
    'Rvd3NVcGRhdGVQb2xpY3kSSAoRZW5kcG9pbnRfZXhjaGFuZ2UYHyABKAsyGy5jbGllbnQudjAu'
    'RW5kcG9pbnRFeGNoYW5nZVIQZW5kcG9pbnRFeGNoYW5nZRI1CghhcGlfbGluaxggIAEoCzIaLm'
    'NsaWVudC52MC5MaW5rT2JzZXJ2YXRpb25SB2FwaUxpbmsSOQoKcmVsYXlfbGluaxghIAEoCzIa'
    'LmNsaWVudC52MC5MaW5rT2JzZXJ2YXRpb25SCXJlbGF5TGlua0oECBwQHQ==');

@$core.Deprecated('Use linkObservationDescriptor instead')
const LinkObservation$json = {
  '1': 'LinkObservation',
  '2': [
    {
      '1': 'state',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.client.v0.LinkState',
      '10': 'state'
    },
    {
      '1': 'last_confirmed_at',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'lastConfirmedAt'
    },
    {'1': 'reason_key', '3': 3, '4': 1, '5': 9, '10': 'reasonKey'},
  ],
};

/// Descriptor for `LinkObservation`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List linkObservationDescriptor = $convert.base64Decode(
    'Cg9MaW5rT2JzZXJ2YXRpb24SKgoFc3RhdGUYASABKA4yFC5jbGllbnQudjAuTGlua1N0YXRlUg'
    'VzdGF0ZRJGChFsYXN0X2NvbmZpcm1lZF9hdBgCIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1l'
    'c3RhbXBSD2xhc3RDb25maXJtZWRBdBIdCgpyZWFzb25fa2V5GAMgASgJUglyZWFzb25LZXk=');

@$core.Deprecated('Use endpointExchangeDescriptor instead')
const EndpointExchange$json = {
  '1': 'EndpointExchange',
  '2': [
    {'1': 'endpoints', '3': 1, '4': 3, '5': 9, '10': 'endpoints'},
    {
      '1': 'dispatched_at',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'dispatchedAt'
    },
    {
      '1': 'last_confirmed_at',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'lastConfirmedAt'
    },
    {'1': 'acknowledged', '3': 4, '4': 1, '5': 8, '10': 'acknowledged'},
    {'1': 'announced_online', '3': 5, '4': 1, '5': 8, '10': 'announcedOnline'},
    {
      '1': 'expires_at',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'expiresAt'
    },
    {
      '1': 'interface_endpoints',
      '3': 7,
      '4': 3,
      '5': 9,
      '10': 'interfaceEndpoints'
    },
    {
      '1': 'stun_mapped_endpoints',
      '3': 8,
      '4': 3,
      '5': 9,
      '10': 'stunMappedEndpoints'
    },
  ],
};

/// Descriptor for `EndpointExchange`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List endpointExchangeDescriptor = $convert.base64Decode(
    'ChBFbmRwb2ludEV4Y2hhbmdlEhwKCWVuZHBvaW50cxgBIAMoCVIJZW5kcG9pbnRzEj8KDWRpc3'
    'BhdGNoZWRfYXQYAiABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUgxkaXNwYXRjaGVk'
    'QXQSRgoRbGFzdF9jb25maXJtZWRfYXQYAyABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW'
    '1wUg9sYXN0Q29uZmlybWVkQXQSIgoMYWNrbm93bGVkZ2VkGAQgASgIUgxhY2tub3dsZWRnZWQS'
    'KQoQYW5ub3VuY2VkX29ubGluZRgFIAEoCFIPYW5ub3VuY2VkT25saW5lEjkKCmV4cGlyZXNfYX'
    'QYBiABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUglleHBpcmVzQXQSLwoTaW50ZXJm'
    'YWNlX2VuZHBvaW50cxgHIAMoCVISaW50ZXJmYWNlRW5kcG9pbnRzEjIKFXN0dW5fbWFwcGVkX2'
    'VuZHBvaW50cxgIIAMoCVITc3R1bk1hcHBlZEVuZHBvaW50cw==');

@$core.Deprecated('Use windowsUpdatePolicyDescriptor instead')
const WindowsUpdatePolicy$json = {
  '1': 'WindowsUpdatePolicy',
  '2': [
    {'1': 'source_revision', '3': 1, '4': 1, '5': 4, '10': 'sourceRevision'},
    {'1': 'target_tag', '3': 2, '4': 1, '5': 9, '10': 'targetTag'},
  ],
};

/// Descriptor for `WindowsUpdatePolicy`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List windowsUpdatePolicyDescriptor = $convert.base64Decode(
    'ChNXaW5kb3dzVXBkYXRlUG9saWN5EicKD3NvdXJjZV9yZXZpc2lvbhgBIAEoBFIOc291cmNlUm'
    'V2aXNpb24SHQoKdGFyZ2V0X3RhZxgCIAEoCVIJdGFyZ2V0VGFn');

@$core.Deprecated('Use tunnelPeerDescriptor instead')
const TunnelPeer$json = {
  '1': 'TunnelPeer',
  '2': [
    {'1': 'peer_id', '3': 1, '4': 1, '5': 9, '10': 'peerId'},
    {'1': 'public_key', '3': 2, '4': 1, '5': 9, '10': 'publicKey'},
    {'1': 'endpoint', '3': 3, '4': 1, '5': 9, '10': 'endpoint'},
    {'1': 'allowed_ips', '3': 4, '4': 3, '5': 9, '10': 'allowedIps'},
    {
      '1': 'latest_handshake',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'latestHandshake'
    },
    {'1': 'received_bytes', '3': 6, '4': 1, '5': 4, '10': 'receivedBytes'},
    {
      '1': 'transmitted_bytes',
      '3': 7,
      '4': 1,
      '5': 4,
      '10': 'transmittedBytes'
    },
    {
      '1': 'persistent_keepalive',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Duration',
      '10': 'persistentKeepalive'
    },
  ],
};

/// Descriptor for `TunnelPeer`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List tunnelPeerDescriptor = $convert.base64Decode(
    'CgpUdW5uZWxQZWVyEhcKB3BlZXJfaWQYASABKAlSBnBlZXJJZBIdCgpwdWJsaWNfa2V5GAIgAS'
    'gJUglwdWJsaWNLZXkSGgoIZW5kcG9pbnQYAyABKAlSCGVuZHBvaW50Eh8KC2FsbG93ZWRfaXBz'
    'GAQgAygJUgphbGxvd2VkSXBzEkUKEGxhdGVzdF9oYW5kc2hha2UYBSABKAsyGi5nb29nbGUucH'
    'JvdG9idWYuVGltZXN0YW1wUg9sYXRlc3RIYW5kc2hha2USJQoOcmVjZWl2ZWRfYnl0ZXMYBiAB'
    'KARSDXJlY2VpdmVkQnl0ZXMSKwoRdHJhbnNtaXR0ZWRfYnl0ZXMYByABKARSEHRyYW5zbWl0dG'
    'VkQnl0ZXMSTAoUcGVyc2lzdGVudF9rZWVwYWxpdmUYCCABKAsyGS5nb29nbGUucHJvdG9idWYu'
    'RHVyYXRpb25SE3BlcnNpc3RlbnRLZWVwYWxpdmU=');

@$core.Deprecated('Use tunnelInspectionDescriptor instead')
const TunnelInspection$json = {
  '1': 'TunnelInspection',
  '2': [
    {'1': 'ok', '3': 1, '4': 1, '5': 8, '10': 'ok'},
    {'1': 'interface_name', '3': 2, '4': 1, '5': 9, '10': 'interfaceName'},
    {'1': 'mtu', '3': 3, '4': 1, '5': 13, '10': 'mtu'},
    {'1': 'listen_port', '3': 4, '4': 1, '5': 13, '10': 'listenPort'},
    {
      '1': 'peers',
      '3': 5,
      '4': 3,
      '5': 11,
      '6': '.client.v0.TunnelPeer',
      '10': 'peers'
    },
    {
      '1': 'failure',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.client.v0.Failure',
      '10': 'failure'
    },
  ],
};

/// Descriptor for `TunnelInspection`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List tunnelInspectionDescriptor = $convert.base64Decode(
    'ChBUdW5uZWxJbnNwZWN0aW9uEg4KAm9rGAEgASgIUgJvaxIlCg5pbnRlcmZhY2VfbmFtZRgCIA'
    'EoCVINaW50ZXJmYWNlTmFtZRIQCgNtdHUYAyABKA1SA210dRIfCgtsaXN0ZW5fcG9ydBgEIAEo'
    'DVIKbGlzdGVuUG9ydBIrCgVwZWVycxgFIAMoCzIVLmNsaWVudC52MC5UdW5uZWxQZWVyUgVwZW'
    'VycxIsCgdmYWlsdXJlGAYgASgLMhIuY2xpZW50LnYwLkZhaWx1cmVSB2ZhaWx1cmU=');

@$core.Deprecated('Use interfaceDescriptor instead')
const Interface$json = {
  '1': 'Interface',
  '2': [
    {'1': 'name', '3': 1, '4': 1, '5': 9, '10': 'name'},
    {'1': 'index', '3': 2, '4': 1, '5': 13, '10': 'index'},
    {'1': 'mtu', '3': 3, '4': 1, '5': 13, '10': 'mtu'},
    {'1': 'addresses', '3': 4, '4': 3, '5': 9, '10': 'addresses'},
    {'1': 'prefixes', '3': 5, '4': 3, '5': 9, '10': 'prefixes'},
    {'1': 'flags', '3': 6, '4': 3, '5': 9, '10': 'flags'},
    {
      '1': 'failure',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.client.v0.Failure',
      '10': 'failure'
    },
  ],
};

/// Descriptor for `Interface`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List interfaceDescriptor = $convert.base64Decode(
    'CglJbnRlcmZhY2USEgoEbmFtZRgBIAEoCVIEbmFtZRIUCgVpbmRleBgCIAEoDVIFaW5kZXgSEA'
    'oDbXR1GAMgASgNUgNtdHUSHAoJYWRkcmVzc2VzGAQgAygJUglhZGRyZXNzZXMSGgoIcHJlZml4'
    'ZXMYBSADKAlSCHByZWZpeGVzEhQKBWZsYWdzGAYgAygJUgVmbGFncxIsCgdmYWlsdXJlGAcgAS'
    'gLMhIuY2xpZW50LnYwLkZhaWx1cmVSB2ZhaWx1cmU=');

@$core.Deprecated('Use routeInspectionDescriptor instead')
const RouteInspection$json = {
  '1': 'RouteInspection',
  '2': [
    {'1': 'target', '3': 1, '4': 1, '5': 9, '10': 'target'},
    {'1': 'interface_name', '3': 2, '4': 1, '5': 9, '10': 'interfaceName'},
    {'1': 'uses_interface', '3': 3, '4': 1, '5': 8, '10': 'usesInterface'},
    {'1': 'peer_id', '3': 4, '4': 1, '5': 9, '10': 'peerId'},
    {
      '1': 'failure',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.client.v0.Failure',
      '10': 'failure'
    },
  ],
};

/// Descriptor for `RouteInspection`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List routeInspectionDescriptor = $convert.base64Decode(
    'Cg9Sb3V0ZUluc3BlY3Rpb24SFgoGdGFyZ2V0GAEgASgJUgZ0YXJnZXQSJQoOaW50ZXJmYWNlX2'
    '5hbWUYAiABKAlSDWludGVyZmFjZU5hbWUSJQoOdXNlc19pbnRlcmZhY2UYAyABKAhSDXVzZXNJ'
    'bnRlcmZhY2USFwoHcGVlcl9pZBgEIAEoCVIGcGVlcklkEiwKB2ZhaWx1cmUYBSABKAsyEi5jbG'
    'llbnQudjAuRmFpbHVyZVIHZmFpbHVyZQ==');

@$core.Deprecated('Use routeConflictDescriptor instead')
const RouteConflict$json = {
  '1': 'RouteConflict',
  '2': [
    {'1': 'overlay_cidr', '3': 1, '4': 1, '5': 9, '10': 'overlayCidr'},
    {'1': 'local_prefix', '3': 2, '4': 1, '5': 9, '10': 'localPrefix'},
    {'1': 'interface_name', '3': 3, '4': 1, '5': 9, '10': 'interfaceName'},
    {'1': 'reason_key', '3': 4, '4': 1, '5': 9, '10': 'reasonKey'},
  ],
};

/// Descriptor for `RouteConflict`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List routeConflictDescriptor = $convert.base64Decode(
    'Cg1Sb3V0ZUNvbmZsaWN0EiEKDG92ZXJsYXlfY2lkchgBIAEoCVILb3ZlcmxheUNpZHISIQoMbG'
    '9jYWxfcHJlZml4GAIgASgJUgtsb2NhbFByZWZpeBIlCg5pbnRlcmZhY2VfbmFtZRgDIAEoCVIN'
    'aW50ZXJmYWNlTmFtZRIdCgpyZWFzb25fa2V5GAQgASgJUglyZWFzb25LZXk=');

@$core.Deprecated('Use dnsRecordDescriptor instead')
const DnsRecord$json = {
  '1': 'DnsRecord',
  '2': [
    {'1': 'node_id', '3': 1, '4': 1, '5': 9, '10': 'nodeId'},
    {'1': 'hostname', '3': 2, '4': 1, '5': 9, '10': 'hostname'},
    {'1': 'label', '3': 3, '4': 1, '5': 9, '10': 'label'},
    {'1': 'fqdn', '3': 4, '4': 1, '5': 9, '10': 'fqdn'},
    {'1': 'addresses', '3': 5, '4': 3, '5': 9, '10': 'addresses'},
  ],
};

/// Descriptor for `DnsRecord`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List dnsRecordDescriptor = $convert.base64Decode(
    'CglEbnNSZWNvcmQSFwoHbm9kZV9pZBgBIAEoCVIGbm9kZUlkEhoKCGhvc3RuYW1lGAIgASgJUg'
    'hob3N0bmFtZRIUCgVsYWJlbBgDIAEoCVIFbGFiZWwSEgoEZnFkbhgEIAEoCVIEZnFkbhIcCglh'
    'ZGRyZXNzZXMYBSADKAlSCWFkZHJlc3Nlcw==');

@$core.Deprecated('Use dnsApplicationDescriptor instead')
const DnsApplication$json = {
  '1': 'DnsApplication',
  '2': [
    {'1': 'account_id', '3': 1, '4': 1, '5': 9, '10': 'accountId'},
    {'1': 'network_id', '3': 2, '4': 1, '5': 9, '10': 'networkId'},
    {'1': 'node_id', '3': 3, '4': 1, '5': 9, '10': 'nodeId'},
    {
      '1': 'target_map_revision',
      '3': 4,
      '4': 1,
      '5': 4,
      '10': 'targetMapRevision'
    },
    {
      '1': 'last_applied_map_revision',
      '3': 5,
      '4': 1,
      '5': 4,
      '9': 0,
      '10': 'lastAppliedMapRevision',
      '17': true
    },
    {
      '1': 'state',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.client.v0.DnsApplyState',
      '10': 'state'
    },
    {
      '1': 'failure',
      '3': 7,
      '4': 1,
      '5': 14,
      '6': '.client.v0.DnsApplyFailure',
      '10': 'failure'
    },
  ],
  '8': [
    {'1': '_last_applied_map_revision'},
  ],
};

/// Descriptor for `DnsApplication`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List dnsApplicationDescriptor = $convert.base64Decode(
    'Cg5EbnNBcHBsaWNhdGlvbhIdCgphY2NvdW50X2lkGAEgASgJUglhY2NvdW50SWQSHQoKbmV0d2'
    '9ya19pZBgCIAEoCVIJbmV0d29ya0lkEhcKB25vZGVfaWQYAyABKAlSBm5vZGVJZBIuChN0YXJn'
    'ZXRfbWFwX3JldmlzaW9uGAQgASgEUhF0YXJnZXRNYXBSZXZpc2lvbhI+ChlsYXN0X2FwcGxpZW'
    'RfbWFwX3JldmlzaW9uGAUgASgESABSFmxhc3RBcHBsaWVkTWFwUmV2aXNpb26IAQESLgoFc3Rh'
    'dGUYBiABKA4yGC5jbGllbnQudjAuRG5zQXBwbHlTdGF0ZVIFc3RhdGUSNAoHZmFpbHVyZRgHIA'
    'EoDjIaLmNsaWVudC52MC5EbnNBcHBseUZhaWx1cmVSB2ZhaWx1cmVCHAoaX2xhc3RfYXBwbGll'
    'ZF9tYXBfcmV2aXNpb24=');

@$core.Deprecated('Use dnsDiagnosticsDescriptor instead')
const DnsDiagnostics$json = {
  '1': 'DnsDiagnostics',
  '2': [
    {'1': 'search_domain', '3': 1, '4': 1, '5': 9, '10': 'searchDomain'},
    {
      '1': 'ttl',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Duration',
      '10': 'ttl'
    },
    {'1': 'servers', '3': 3, '4': 3, '5': 9, '10': 'servers'},
    {
      '1': 'records',
      '3': 4,
      '4': 3,
      '5': 11,
      '6': '.client.v0.DnsRecord',
      '10': 'records'
    },
    {
      '1': 'application',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.client.v0.DnsApplication',
      '10': 'application'
    },
  ],
};

/// Descriptor for `DnsDiagnostics`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List dnsDiagnosticsDescriptor = $convert.base64Decode(
    'Cg5EbnNEaWFnbm9zdGljcxIjCg1zZWFyY2hfZG9tYWluGAEgASgJUgxzZWFyY2hEb21haW4SKw'
    'oDdHRsGAIgASgLMhkuZ29vZ2xlLnByb3RvYnVmLkR1cmF0aW9uUgN0dGwSGAoHc2VydmVycxgD'
    'IAMoCVIHc2VydmVycxIuCgdyZWNvcmRzGAQgAygLMhQuY2xpZW50LnYwLkRuc1JlY29yZFIHcm'
    'Vjb3JkcxI7CgthcHBsaWNhdGlvbhgFIAEoCzIZLmNsaWVudC52MC5EbnNBcHBsaWNhdGlvblIL'
    'YXBwbGljYXRpb24=');

@$core.Deprecated('Use logEntryDescriptor instead')
const LogEntry$json = {
  '1': 'LogEntry',
  '2': [
    {
      '1': 'timestamp',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'timestamp'
    },
    {'1': 'message', '3': 2, '4': 1, '5': 9, '10': 'message'},
  ],
};

/// Descriptor for `LogEntry`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List logEntryDescriptor = $convert.base64Decode(
    'CghMb2dFbnRyeRI4Cgl0aW1lc3RhbXAYASABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW'
    '1wUgl0aW1lc3RhbXASGAoHbWVzc2FnZRgCIAEoCVIHbWVzc2FnZQ==');

@$core.Deprecated('Use diagnosticsDescriptor instead')
const Diagnostics$json = {
  '1': 'Diagnostics',
  '2': [
    {
      '1': 'metadata',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.client.v0.SnapshotMetadata',
      '10': 'metadata'
    },
    {
      '1': 'client',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.client.v0.BuildIdentity',
      '10': 'client'
    },
    {'1': 'os_name', '3': 3, '4': 1, '5': 9, '10': 'osName'},
    {'1': 'os_version', '3': 4, '4': 1, '5': 9, '10': 'osVersion'},
    {'1': 'go_version', '3': 5, '4': 1, '5': 9, '10': 'goVersion'},
    {
      '1': 'status',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.client.v0.Status',
      '10': 'status'
    },
    {
      '1': 'tunnel',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.client.v0.TunnelInspection',
      '10': 'tunnel'
    },
    {
      '1': 'interfaces',
      '3': 8,
      '4': 3,
      '5': 11,
      '6': '.client.v0.Interface',
      '10': 'interfaces'
    },
    {
      '1': 'routes',
      '3': 9,
      '4': 3,
      '5': 11,
      '6': '.client.v0.RouteInspection',
      '10': 'routes'
    },
    {
      '1': 'route_conflicts',
      '3': 10,
      '4': 3,
      '5': 11,
      '6': '.client.v0.RouteConflict',
      '10': 'routeConflicts'
    },
    {
      '1': 'dns',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.client.v0.DnsDiagnostics',
      '10': 'dns'
    },
    {
      '1': 'recent_logs',
      '3': 12,
      '4': 3,
      '5': 11,
      '6': '.client.v0.LogEntry',
      '10': 'recentLogs'
    },
    {
      '1': 'failures',
      '3': 13,
      '4': 3,
      '5': 11,
      '6': '.client.v0.Failure',
      '10': 'failures'
    },
    {'1': 'truncated', '3': 14, '4': 1, '5': 8, '10': 'truncated'},
    {
      '1': 'peers',
      '3': 15,
      '4': 3,
      '5': 11,
      '6': '.client.v0.Peer',
      '10': 'peers'
    },
    {
      '1': 'default_route_present',
      '3': 16,
      '4': 1,
      '5': 8,
      '10': 'defaultRoutePresent'
    },
  ],
};

/// Descriptor for `Diagnostics`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List diagnosticsDescriptor = $convert.base64Decode(
    'CgtEaWFnbm9zdGljcxI3CghtZXRhZGF0YRgBIAEoCzIbLmNsaWVudC52MC5TbmFwc2hvdE1ldG'
    'FkYXRhUghtZXRhZGF0YRIwCgZjbGllbnQYAiABKAsyGC5jbGllbnQudjAuQnVpbGRJZGVudGl0'
    'eVIGY2xpZW50EhcKB29zX25hbWUYAyABKAlSBm9zTmFtZRIdCgpvc192ZXJzaW9uGAQgASgJUg'
    'lvc1ZlcnNpb24SHQoKZ29fdmVyc2lvbhgFIAEoCVIJZ29WZXJzaW9uEikKBnN0YXR1cxgGIAEo'
    'CzIRLmNsaWVudC52MC5TdGF0dXNSBnN0YXR1cxIzCgZ0dW5uZWwYByABKAsyGy5jbGllbnQudj'
    'AuVHVubmVsSW5zcGVjdGlvblIGdHVubmVsEjQKCmludGVyZmFjZXMYCCADKAsyFC5jbGllbnQu'
    'djAuSW50ZXJmYWNlUgppbnRlcmZhY2VzEjIKBnJvdXRlcxgJIAMoCzIaLmNsaWVudC52MC5Sb3'
    'V0ZUluc3BlY3Rpb25SBnJvdXRlcxJBCg9yb3V0ZV9jb25mbGljdHMYCiADKAsyGC5jbGllbnQu'
    'djAuUm91dGVDb25mbGljdFIOcm91dGVDb25mbGljdHMSKwoDZG5zGAsgASgLMhkuY2xpZW50Ln'
    'YwLkRuc0RpYWdub3N0aWNzUgNkbnMSNAoLcmVjZW50X2xvZ3MYDCADKAsyEy5jbGllbnQudjAu'
    'TG9nRW50cnlSCnJlY2VudExvZ3MSLgoIZmFpbHVyZXMYDSADKAsyEi5jbGllbnQudjAuRmFpbH'
    'VyZVIIZmFpbHVyZXMSHAoJdHJ1bmNhdGVkGA4gASgIUgl0cnVuY2F0ZWQSJQoFcGVlcnMYDyAD'
    'KAsyDy5jbGllbnQudjAuUGVlclIFcGVlcnMSMgoVZGVmYXVsdF9yb3V0ZV9wcmVzZW50GBAgAS'
    'gIUhNkZWZhdWx0Um91dGVQcmVzZW50');

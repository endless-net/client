package remotev1

// MaxDataBytes is the maximum SSH, RDP or embedded RFB payload in one local or peer frame.
const MaxDataBytes = 64 * 1024

// Matches checks a peer header against the session and stream in the caller's
// verified Coordinator lease. An empty binding is always invalid.
func (a *RemoteAccessAttachment) Matches(sessionID, streamID string) bool {
	return sessionID != "" && streamID != "" && a.GetSessionId() == sessionID &&
		a.GetStreamId() == streamID && len(a.ProtoReflect().GetUnknown()) == 0
}

// MatchesAttach accepts only the initial request for the authorized stream.
func (r *ExchangeRemoteAccessRequest) MatchesAttach(sessionID, streamID string) bool {
	return r.GetAttach().Matches(sessionID, streamID) && len(r.ProtoReflect().GetUnknown()) == 0
}

// MatchesReady accepts only a ready response bound to the original attach.
func (r *ExchangeRemoteAccessResponse) MatchesReady(sessionID, streamID string) bool {
	return r.GetReady().Matches(sessionID, streamID) && len(r.ProtoReflect().GetUnknown()) == 0
}

// ValidData reports whether a frame carries a bounded, nonempty payload.
func ValidData(data []byte) bool {
	return len(data) > 0 && len(data) <= MaxDataBytes
}

// ValidDataFrame is used after the initial attach has been authorized.
func (r *ExchangeRemoteAccessRequest) ValidDataFrame() bool {
	return ValidData(r.GetData()) && len(r.ProtoReflect().GetUnknown()) == 0
}

// ValidDataFrame is used after the bound ready frame has been accepted.
func (r *ExchangeRemoteAccessResponse) ValidDataFrame() bool {
	return ValidData(r.GetData()) && len(r.ProtoReflect().GetUnknown()) == 0
}

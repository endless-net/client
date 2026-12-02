package clientv0

// ValidBinding checks the local widget's input before looking up the protected
// attempt. The daemon separately verifies the live OS owner and stored secret.
func (view *RemoteAccessView) ValidBinding() bool {
	return validSessionLoginUUID(view.GetAttemptId()) && validSessionLoginUUID(view.GetProfile().GetProfileId()) &&
		len(view.GetViewSecret()) == 32 && len(view.ProtoReflect().GetUnknown()) == 0 &&
		len(view.GetProfile().ProtoReflect().GetUnknown()) == 0
}

package state

func (p Profile) ClearPrivate() {
	if p.SessionLogin != nil && p.SessionLogin.Candidate != nil {
		clear(p.SessionLogin.Candidate.IdentityPrivate)
		clear(p.SessionLogin.Candidate.WireGuardPrivate)
	}
	clear(p.FileTLSSeed)
	clear(p.Keys.IdentityPrivate)
	clear(p.Keys.WireGuardPrivate)
}

func (p Profile) AcceptsSessionLoginUser(purpose SessionLoginPurpose, user string) bool {
	return purpose == SessionLoginUserSession && user != "" && user == p.Secrets.UserID
}

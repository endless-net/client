package state

func (p Profile) ClearPrivate() {
	clear(p.FileTLSSeed)
	clear(p.Keys.IdentityPrivate)
	clear(p.Keys.WireGuardPrivate)
}

func (p Profile) AcceptsSessionLoginUser(purpose SessionLoginPurpose, user string) bool {
	return purpose == SessionLoginUserSession && user != "" && user == p.Secrets.UserID
}

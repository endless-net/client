package fileexchange

import (
	"strings"

	ipc "github.com/endless-net/client/api/client/v0"
)

func validChangePaths(from, to string) bool {
	if !ValidFilePath(&ipc.SharedFolderPath{Components: strings.Split(from, "/")}) {
		return false
	}
	return to == "" || to != from && ValidFilePath(&ipc.SharedFolderPath{Components: strings.Split(to, "/")})
}

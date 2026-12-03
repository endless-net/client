package managedsettings

type Key string

const LazyConnections Key = "lazy_connections"

type Values map[Key]bool

func (v Values) ValidPreferences() bool {
	for k := range v {
		if k != LazyConnections {
			return false
		}
	}
	return true
}

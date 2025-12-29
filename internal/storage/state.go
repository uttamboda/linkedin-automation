package storage

type State struct {
	SentConnections map[string]bool `json:"sent_connections"`
	SentMessages    map[string]bool `json:"sent_messages"`
}

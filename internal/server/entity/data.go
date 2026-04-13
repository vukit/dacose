package entity

type Data struct {
	Username  string
	Payload   []byte
	UUID      string `json:"uuid"`
	Task      string `json:"task"`
	Timestamp int64  `json:"timestamp"`
}

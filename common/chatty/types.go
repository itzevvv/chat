package chatty

type User struct {
	Did    string `json:"did"`
	Handle string `json:"handle"`
}

type Message struct {
	User    *User  `json:"user,omitempty"`
	Content string `json:"content"`
}

type Channel struct {
	Id   string
	Name string
}

type ChatServer struct {
	Did      string
	Users    []User
	Channels []Channel
}

type ChatServerId struct {
	Did    string `json:"did"`
	Handle string `json:"handle"`
}

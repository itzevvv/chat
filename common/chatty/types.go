package chatty

type ChatChannel struct {
	Name string
	Id   int
}

type ChatServer struct {
	Channels []ChatChannel

	inServer   []string
	challenges map[string]string
}

func NewDemoServer() *ChatServer {
	s := &ChatServer{
		Channels: []ChatChannel{
			{
				Id:   0,
				Name: "chat",
			},
		},

		inServer:   nil,
		challenges: make(map[string]string),
	}

	return s
}

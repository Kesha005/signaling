package signaling

import (
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// This is signaling server struct
// TODO this is not completed will be changed
type server struct {
	port     int
	rooms    map[string]*room
	serverMu sync.Mutex
	key      string
}

var origin = websocket.Upgrader{
	WriteBufferSize: 5000,
	ReadBufferSize:  5000,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type option func(*server)

func WithPort(port int) option {
	return func(s *server) {
		s.port = port
	}
}

func (s *server) NewServer(options ...option) *server {
	se := &server{
		rooms: map[string]*room{},
	}
	
	for _,op:= range options{
		op(se)
	}
	return se
}

func (s *server) handleWsConnection(w http.ResponseWriter, r *http.Request) {

	


	conn,err := origin.Upgrade(w,r,nil)

	if err !=nil{
		http.Error(w, "Something went wrong", 500)
		return
	}

	s.handleMessages(conn)
	// there should be created room or connection to room nothing else
	// and creating peers also not will happen there only handle 2 types of messages. later will be 
	// added other type of messages ex (close, or etc)
}


//TODO 
// now peer can connect as a websocket peer without any validation 
// only can connect and if they has key create room 
// if they has room credentials connect to room 
// but can be stay connected without any action if they don't know key or room credential 
// it must be solved 
func (s *server)handleMessages(conn *websocket.Conn){
	// role is now unknown will be created after request (if create room will be calling)
	peer := NewPeer(conn,nil,PeerType(PeerTypeUnknown),s)
	go peer.WritePump()
	peer.ReadPump()	
}



func (s *server) RunServer() {
	
}


func (s *server)createRoom(p *peer)*room{
	// Which error can be occur there //TODO 


	//Create room and make peer its owner .. caller
	room := NewRoom()
	room.caller = p

	// register room to server
	s.serverMu.Lock()	
	s.rooms[room.id] = room
	s.serverMu.Unlock()

	return room
}

func (s *server)deleteRoom(room *room)bool{
	return true 
}

func (s *server) ShutDown() {}



//
func (s *server)addPeer(){}



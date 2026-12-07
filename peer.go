package signaling

import (
	"encoding/json"
	"log"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)






type  PeerType string


var (
	PeerTypeCaller = "caller"
	PeerTypeCalled = "called"
	PeerTypeUnknown = "unknown"
)



type peer struct{
	id string 
	conn *websocket.Conn
	peerType PeerType
	server *server
	room *room
	Send chan []byte
}


func NewPeer(conn *websocket.Conn, room *room,role PeerType,server *server)*peer{
	return &peer{
		id: uuid.New().String(),
		conn: conn,
		peerType: role,
		room: room,
		server: server,
	}
}

//what is next there ????



//Read pump it is read data from client and handle it 
func (p *peer)ReadPump(){
	//TODO there i need to add deadlines and other configs
	for {
		_,message,err := p.conn.ReadMessage()//TODO or read json to parse directly to json
		if err!=nil{
			break
		}
		p.onMessage(message)
	}
}



// Write pump is write handler write payload to client 
func (p *peer)WritePump(){
	//TODO there need to write configs 

	for {
		select{

		case message,ok:=<-p.Send:
			if !ok{
				//TODO handle read error if channel closed or full 
			}

			err := p.conn.WriteMessage(websocket.TextMessage,message)

			if err!=nil{
				//TODO log error and handle error of writing 
			}
		}
	}
}

func (p *peer)onMessage(message []byte){

	var env Envelope

	err := json.Unmarshal(message,&env)
	if err!=nil{
		log.Printf("ERROR read pump: %s",err.Error())
		return 
	}
	
	// There client request messages will be handled by type 

	switch env.Type{
	case EventRoomConnect:
		return 
	
	case EventRoomInit:
		//TODO  must be checked key 
		// does peer has room 
		room := p.server.createRoom(p)
		p.room = room
		//TODO there must be event room created and send it status to client	
		p.Send<-[]byte("")

	case EventRoomMessage:
		//TODO there will be checked is room in active state so 2 peers connected and active or not ???

	case EventRoomClose:
		//TODO if it action one of peers room must be closed and other peer also disconnect by server
		// else connection problem connection can be continue by there but how ?
		return 
	


	default:
		log.Printf("ERROR read pump: %s","unknown event type")
	}
}	


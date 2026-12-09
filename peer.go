package signaling

import (
	"encoding/json"
	"log"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type PeerType string

var (
	PeerTypeCaller  = "caller"
	PeerTypeCalled  = "called"
	PeerTypeUnknown = "unknown"
)

type peer struct {
	id        string
	conn      *websocket.Conn
	peerType  PeerType
	server    *server
	room      *room
	Send      chan Event
	Broadcast chan Event
}

func NewPeer(conn *websocket.Conn, room *room, role PeerType, server *server) *peer {
	return &peer{
		id:       uuid.New().String(),
		conn:     conn,
		peerType: role,
		room:     room,
		server:   server,
	}
}

//what is next there ????

// Read pump it is read data from client and handle it
func (p *peer) ReadPump() {
	//TODO there i need to add deadlines and other configs
	for {
		_, message, err := p.conn.ReadMessage() //TODO or read json to parse directly to json
		if err != nil {
			log.Printf("ERROR read pump error: %s",err.Error())
			break
		}
		p.onMessage(message)
	}
}

// Write pump is write handler write payload to client
func (p *peer) WritePump() {
	//TODO there need to write configs

	for {
		select {

		case message, ok := <-p.Send:
			if !ok {
				log.Println("Failed to read from channel local send chan")
				break
			}

			envelope,err:= NewEnvelope(message)
			if err!=nil{
				log.Printf("Failed to create envelope: %s",err.Error())
				break 
			}
			//TODO this must be well tested on client side can this message parsed to local struct on client side 
			err = p.conn.WriteJSON(envelope)
			if err != nil {
				log.Printf("Failed to write to client: %s",err.Error())
				return 

			}

	    //This is broadcast to other peer by own ice sdp and others 
		case message, ok := <-p.Broadcast:
			if !ok {
				log.Println("Failed to read from channel local Broadcast chan")
				break
			}
			p.room.roomMutex.RLock()
			state := p.room.state
			p.room.roomMutex.RUnlock()

			if state!= RoomStatusActive{
				return 
			}

			localPeerType:= p.peerType
			p.room.roomMutex.RLock()
			remotePeer :=p.getRemotePeer(localPeerType)
			p.room.roomMutex.RUnlock()

			if remotePeer!=nil{
				//TODO this must be well tested on client side can this message parsed to local struct on client side 
				err := remotePeer.conn.WriteJSON(message)
				if err!=nil{
					log.Printf("Failed to broadcast to remote peer; %s",err.Error())
					return 
					//TODO maybe client temporary disconnected due network problem does there messsage must be in cache to resend it
				}

			}
		}
	}
}


func (p *peer)getRemotePeer(localType PeerType)*peer{
	if localType== p.peerType{
		//TODO role conflict here must be solved 
		return nil 
	}
	if localType == PeerType(PeerTypeCalled){
		return p.room.caller
	}else{
		return p.room.called
	}
}

func (p *peer) onMessage(message []byte) {

	var env Envelope

	err := json.Unmarshal(message, &env)
	if err != nil {
		log.Printf("ERROR read pump: %s", err.Error())
		return
	}

	// There client request messages will be handled by type

	switch env.Type {


	case EventRoomInit:
		//TODO  must be checked key
		// does peer has room
		room := p.server.createRoom(p)
		p.room = room
		//TODO there must be event room created and send it status to client
		//this message type must be in json message response to know it is only log
		// to prevent  client add this as a ice candidate or sdp offer answer

		
		p.Send<-EventState{StateMessage: EventRoomCreated}


	case EventRoomConnect:
		//TODO there must be check that peer which want connect not of owner this room 
		var request RoomConnectRequest
		data,err := env.PayloadData.MarshalJSON()


		//TODO  Can be there race condition ???
		if p.room != nil || p.room.called !=nil  {
			log.Println("Can not to connect to room")
		} 

		if err!=nil{
			log.Printf("Failed to marshal to json: %s ",err.Error())
			return 
			//TODO failed response to client
		}
		err = json.Unmarshal(data,&request)

		if err!=nil{
			log.Printf("Failed to parse to json validation failed: %s ",err.Error())
			//TODO failed response to client
		}

		ok := p.room.AddCalledPeer(request,p)

		if !ok{
			//TODO Alert peer with event
		}else{
			// TODO there also 
		}
		

	case EventRoomMessage:
		//TODO there will be checked is room in active state so 2 peers connected and active or not ???
		if p.room == nil {
			log.Println("Could not broadcase room not created to broadcast")
			return
		}
		p.room.roomMutex.RLock()
		state := p.room.state
		p.room.roomMutex.RUnlock()
		if state != RoomStatusActive {
			log.Println("Could not broadcase room state is not active")
			return
		}

	case EventStateRoomClosing:
		//TODO if it action one of peers room must be closed and other peer also disconnect by server
		// else connection problem connection can be continue by there but how ?
		return

	case EventStateRoomClosed:
		
		//TODO there must be handled room and peer state after room is closed 
		return 

	default:
		log.Printf("ERROR read pump: %s", "unknown event type")
	}
}

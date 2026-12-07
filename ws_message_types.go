package signaling

import "encoding/json"




type EventType  string 


const (
	EventRoomInit = "room-init"
	EventRoomConnect = "room-connect"	

	EventRoomActive = "room-active"

	EventRoomClosing = "room-closing"

	EventRoomClosed = "room-closed"

	EventPeerDisconnect = "room-peer-disconnect"

	EventPeerJoined = "room-peer-join"
	

	// TODO this message type will be send to second peer on the room but if it there but yet
	EventRoomMessage ="room-message"

	EventRoomClose = "room-close"
)

type Event interface{
	Type()EventType 
}

type RoomInit struct{
	Key string `json:"key"`
}


func (RoomInit)Type()EventType{return EventType(EventRoomInit)}



type RoomConnect struct{
	RoomId string `json:"room_id"`
	Password string `json:"password"`
}

func(RoomConnect)Type()EventType{return EventType(EventRoomConnect)}


type Envelope struct{
	Type EventType `json:"event_type"`
	Payload json.RawMessage `json:"payload"`
}





func NewEnveloper(e Event)(Envelope,error){
	b,err := json.Marshal(e)

	if err!=nil{
		return Envelope{},err
	}
	return Envelope{Type:  e.Type(),Payload: b},nil
}

func (e Envelope)Decode(dst Event)error{
	return json.Unmarshal(e.Payload,dst)
}





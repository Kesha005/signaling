package signaling

import "encoding/json"




type EventType  string 


const (
	EventRoomInit = "room-init"
	EventRoomConnect = "room-connect"	

	EventRoomCreated = "room-created"
	EventFailed      = "failed"

	EventStateRoomActive = "room-active"

	EventStateRoomClosing = "room-closing"

	EventStateRoomClosed = "room-closed"

	EventStatePeerDisconnect = "room-peer-disconnect"

	EventStatePeerJoined = "room-peer-joined"
	

	// TODO this message type will be send to second peer on the room but if it there but yet
	EventRoomMessage ="room-message"

)


type PayloadType string 
const (
	PayloadICE = "ice"
	PayloadSDP = "sdp"
)

type Event interface{
	Type()EventType 
}

type RoomInit struct{
	Key string `json:"key"`
}


func (RoomInit)Type()EventType{return EventType(EventRoomInit)}



type EventState struct{
	StateMessage string `json:"state_message"`
}
func (EventState)Type()EventType{return EventType(EventRoomCreated)}

type EventFailure struct {
	Message string `json:"message"`
}
func (EventFailure) Type() EventType { return EventType(EventFailed) }


type RoomConnectRequest struct{
	RoomId string `json:"room_id"`
	Password string `json:"password"`
}


func(RoomConnectRequest)Type()EventType{return EventType(EventRoomConnect)}







type Envelope struct{
	Type EventType `json:"event_type"`
	PayloadData json.RawMessage `json:"payload_data"`
}







func NewEnvelope(e Event)(Envelope,error){
	b,err := json.Marshal(e)

	if err!=nil{
		return Envelope{},err
	}
	return Envelope{Type:  e.Type(),PayloadData: b},nil
}


func (e Envelope)Decode(dst Event)error{
	return json.Unmarshal(e.PayloadData,dst)
}





package signaling

import (
	"sync"

	"github.com/google/uuid"
	
)

// Signaling server room which represents room which 2 peers exchanged ice candidate and
//  other type of data this will be soft to send any data which will be key to value based

//Room has name and password it is for protect other to connect to others rooms
//Also will be protecting for connected sessions. It means only 2 peers can be in one room.
// It will be temporary now. Maybe changed in next versions maybe )))




type RoomState string 


const (
	RoomStatusWaiting = "waiting"
	RoomStatusActive = "active"

	RoomStatusClosing = "closing"

	RoomStatusClosed = "closed"
)


type room struct{		
	id string

	caller *peer

	called *peer
	//This is room status
	state RoomState

	//RWMutex for concurrent reading but non concurrent writing
	roomMutex sync.RWMutex
}




//Create room with args but which ????
// So i can create room but i dont know how is it ?
func NewRoom()*room{
	return &room{
		id: uuid.New().String(),
	}
}


func (r * room)AddCalledPeer(req RoomConnectRequest,peer *peer)bool{

	//TODO add password to room later
	if req.RoomId!= r.id{
		return false
	}
	r.roomMutex.Lock()
	if r.called!=nil{
		r.roomMutex.Unlock()
		return false
	}


	//TODO status must be check by heartbeat of by peers if disconnect room status must be changed 
	r.called = peer
	r.state  = RoomStatusActive
	r.roomMutex.Unlock()

	return true 
}



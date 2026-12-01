package signaling

import (
	"sync"

	"github.com/gorilla/websocket"
)

// Signaling server room which represents room which 2 peers exchanged ice candidate and
//  other type of data this will be soft to send any data which will be key to value based

//Room has name and password it is for protect other to connect to others rooms
//Also will be protecting for connected sessions. It means only 2 peers can be in one room.
// It will be temporary now. Maybe changed in next versions maybe )))
type room struct{		
	senderPeer *websocket.Conn
	receiver *websocket.Conn
	roomMutex sync.Mutex
}


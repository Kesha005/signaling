package signaling

import "sync"

//This is signaling server struct
//TODO this is not completed will be changed
type server struct{
	port int 
	rooms []*room
	serverMu sync.Mutex
	key string 
}




func (s *server)NewServer(){}


func (s *server)RunServer(){}


func(s *server)ShutDown(){}




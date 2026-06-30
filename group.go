package main

import "net"


type group struct {
	name string
	members map[net.Addr]*client
}

func (g *group) broadcast(msg string, exclude *client) {
	for _, member := range g.members {
		if member == exclude {
			continue
		}
		member.conn.Write([]byte("\n"))
		member.message(msg)
		member.conn.Write([]byte("> "))
	}
}

func newGroup(groupName string) *group {
	return &group{
		name: groupName,
		members: make(map[net.Addr]*client),
	}
}

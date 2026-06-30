package main

import "net"


type group struct {
	name string
	members map[net.Addr]*client
}

func (g *group) broadcast(msg string) {
	for _, member := range g.members {
		member.message(msg)
	}
}

func newGroup(groupName string) *group {
	return &group{
		name: groupName,
		members: make(map[net.Addr]*client),
	}
}

package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"strings"
)

type server struct {
	groups map[string]*group
	commands chan command
}

func newServer() *server {
	return &server{
		groups: make(map[string]*group),
		commands: make(chan command),
	}
}

func (s *server) newClient(conn net.Conn) {
	log.Printf("new client is connected: %s", conn.RemoteAddr().String())

	c := &client{
		conn: conn,
		name: "anonymous",
		commands: s.commands,
	}

	c.message("welcome to faliuxChat, type \"help\"")
	c.readInput()
}

func (s *server) run() {
	for cmd := range s.commands {
		switch cmd.id {
		case cmdName:
			s.setName(cmd.client, cmd.args)
		case cmdJoin:
			s.joinGroup(cmd.client, cmd.args)
		case cmdGroups:
			s.listGroups(cmd.client, cmd.args)
		}

		cmd.client.conn.Write([]byte("> "))
	}
}

func (s *server) setName(c *client, args []string) {
	if len(args) < 2 {
		c.err(errors.New("please specify a name e.g \"name udin\""))
		return
	}

	oldName := c.name
	newName := args[1]
	if len(newName) > 12 {
		c.err(errors.New(fmt.Sprint("name length cannot be more than 12 characters")))
		return
	}

	c.name = newName
	c.message(fmt.Sprintf("changed name to \"%s\"", c.name))

	if c.group != nil {
		c.group.broadcast(fmt.Sprintf("user \"%s\" changed name to \"%s\"", oldName, c.name))
	}
}

func (s *server) joinGroup(c *client, args []string) {
	if len(args) < 2 {
		c.err(errors.New("please specify a group e.g \"join faliux\""))
		return
	}

	groupName := args[1]
	r, ok := s.groups[groupName]
	if !ok {
		r = newGroup(groupName)
		s.groups[groupName] = r
		log.Printf("created group: %s", groupName)
	}

	r.members[c.conn.RemoteAddr()] = c

	s.quitCurrentGroup(c)

	c.group = r

	c.message(fmt.Sprintf("welcome to %s", r.name))
	r.broadcast(fmt.Sprintf("%s has joined the group", c.name))
}

func (s *server) listGroups(c *client, args []string) {
	if len(s.groups) < 1 {
		c.message("there are no group yet. use \"join <group name>\" to create a group")
		return
	}

	var groupNames []string
	for name := range s.groups {
		groupNames = append(groupNames, name)
	}

	c.message(fmt.Sprintf("available groups are: %s", strings.Join(groupNames, ", ")))
}

func (s *server) quitCurrentGroup(c *client) {
	if c.group != nil {
		delete(c.group.members, c.conn.RemoteAddr())

		if len(c.group.members) == 0 {
			delete(s.groups, c.group.name)
			log.Printf("deleted group %s", c.group.name)
		} else {
			c.group.broadcast(fmt.Sprintf("%s has left the group", c.name))
		}
		c.group = nil
	}
}

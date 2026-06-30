package main

import (
	"bufio"
	"net"
	"strings"
)

type client struct {
	conn net.Conn
	name string
	group *group
	commands chan<- command
}

func (c *client) err(err error) {
	c.conn.Write([]byte("[ERROR] " + err.Error() + "\n"))
}

func (c *client) message(msg string) {
	c.conn.Write([]byte(msg + "\n"))
}

func (c *client) readInput() {
	r := bufio.NewReader(c.conn)
	c.conn.Write([]byte("> "))
	for {
		msg, err := r.ReadString('\n')
		if err != nil {
			return
		}

		msg = strings.Trim(msg, "\r\n")
		args := strings.Split(msg, " ")
		cmd := strings.TrimSpace(args[0])

		switch cmd {
		case "name":
			c.commands <- command{
				id: cmdName,
				client: c,
				args: args,
			}
		case "join":
			c.commands <- command{
				id: cmdJoin,
				client: c,
				args: args,
			}
		case "groups":
			c.commands <- command{
				id: cmdGroups,
				client: c,
				args: args,
			}
		case "msg":
			c.commands <- command{
				id: cmdMsg,
				client: c,
				args: args,
			}
		case "users":
			c.commands <- command{
				id: cmdUsers,
				client: c,
				args: args,
			}
		case "leave":
			c.commands <- command{
				id: cmdLeave,
				client: c,
				args: args,
			}
		case "quit":
			c.commands <- command{
				id: cmdQuit,
				client: c,
				args: args,
			}
		case "help":
			c.commands <- command{
				id: cmdHelp,
				client: c,
				args: args,
			}
		default:
			c.conn.Write([]byte("unknown command, type \"help\"\n> "))
		}
	}
}




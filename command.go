package main

type commandType int

const (
	cmdName commandType = iota
	cmdJoin
	cmdGroups
	cmdMsg
	cmdLeave
	cmdQuit
	cmdHelp
)

type command struct {
	id commandType
	client *client
	args []string
}


package main

type commandType int

const (
	cmdName commandType = iota
	cmdJoin
	cmdGroups
	cmdMsg
	cmdUsers
	cmdLeave
	cmdQuit
	cmdHelp
)

type command struct {
	id commandType
	client *client
	args []string
}


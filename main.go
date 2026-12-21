package main

func main() {
	c := &configState{}
	c.commands = getCommand()

    startRepl(c)
}
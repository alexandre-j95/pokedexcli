package main

func main() {
	cliCommands := getCommands()
	cfg := &config{cliCommands}
	startRepl(cfg)
}

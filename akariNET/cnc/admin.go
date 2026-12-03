package main

import (
	"fmt"
	"sort"
	"strings"

	"golang.org/x/term"
)

// Command es un comando del panel
// Run devuelve true si la session debe cerrarse
type Command struct {
	Desc string
	Run  func(t *term.Terminal, user string, args []string) bool
}

var commands map[string]Command

func init() {
	commands = map[string]Command{
		"echo": {
			Desc: "uso: echo <texto>",
			Run: func(t *term.Terminal, user string, args []string) bool {
				fmt.Fprintln(t, strings.Join(args, " "))
				return false
			},
		},
		"exit": {
			Desc: "cerrado de session",
			Run: func(t *term.Terminal, user string, args []string) bool {
				fmt.Fprintln(t, "Adiós")
				return true
			},
		},
	}

	commands["help"] = Command{
		Desc: "lista los comandos",
		Run: func(t *term.Terminal, user string, args []string) bool {
			names := make([]string, 0, len(commands))
			for name := range commands {
				names = append(names, name)
			}
			sort.Strings(names)
			for _, name := range names {
				fmt.Fprintf(t, "  %-8s %s\n", name, commands[name].Desc)
			}
			return false
		},
	}
}

// Bucle del panel
func adminLoop(t *term.Terminal, user string) {
	fmt.Fprintln(t, "akariNET")
	fmt.Fprintln(t, "Escribe 'help' para ver comandos.")

	for {
		line, err := t.ReadLine()
		if err != nil {
			return // ctrl+d o desconexion
		}
		args := strings.Fields(line)
		if len(args) == 0 {
			continue
		}

		cmd, ok := commands[args[0]]
		if !ok {
			fmt.Fprintf(t, "Comando desconocido: %s\n", args[0])
			continue
		}
		if cmd.Run(t, user, args[1:]) {
			return
		}
	}
}

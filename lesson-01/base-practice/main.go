package main

import (
	"github.com/mynameistp/golang/lesson-01/base-practice/cli"
	"github.com/mynameistp/golang/lesson-01/base-practice/service"
	"github.com/mynameistp/golang/lesson-01/base-practice/store"
)

func main() {
	memory := store.NewMemoryStroe()
	stv := service.NewStudentService(memory)
	cli.NewCli(stv).Run()
}

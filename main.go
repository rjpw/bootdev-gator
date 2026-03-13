package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"
	"github.com/rjpw/bootdev-gator/internal/config"
	"github.com/rjpw/bootdev-gator/internal/database"
)

func main() {

	cfg, err := config.Read()
	if err != nil {
		fmt.Printf("Error reading config %v", err)

	}

	db, err := sql.Open("postgres", cfg.DBURL)
	dbQueries := database.New(db)

	s := state{dbQueries, &cfg}

	cmds := commands{
		handlers: make(map[string]func(*state, command) error),
	}

	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handleReset)
	cmds.register("users", handleUsers)
	cmds.register("agg", handleAgg)
	cmds.register("addfeed", handleAddFeed)
	cmds.register("feeds", handleFeeds)
	cmds.register("follow", handleFollow)
	cmds.register("following", handleFollowing)

	if len(os.Args) < 2 {
		fmt.Println("Usage: gator <commmand> [args]")
		os.Exit(1)
	}

	args := os.Args[1:]
	err = cmds.run(&s, command{args[0], args[1:]})
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	os.Exit(0)

}

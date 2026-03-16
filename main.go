package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"
	"github.com/rjpw/bootdev-gator/internal/app"
	"github.com/rjpw/bootdev-gator/internal/config"
	"github.com/rjpw/bootdev-gator/internal/database"
	"github.com/rjpw/bootdev-gator/internal/handler"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Printf("Error reading config %v", err)
	}

	db, err := sql.Open("postgres", cfg.DBURL)
	dbQueries := database.New(db)

	s := &app.State{DB: dbQueries, Config: &cfg}

	cmds := app.NewRegistry()

	// public commands
	cmds.Register("login", handler.Login)
	cmds.Register("register", handler.Register)

	// authenticated commands
	cmds.Register("reset", app.RequireLogin(handler.Reset))
	cmds.Register("users", app.RequireLogin(handler.Users))
	cmds.Register("agg", app.RequireLogin(handler.Agg))
	cmds.Register("addfeed", app.RequireLogin(handler.AddFeed))
	cmds.Register("feeds", app.RequireLogin(handler.Feeds))
	cmds.Register("follow", app.RequireLogin(handler.Follow))
	cmds.Register("unfollow", app.RequireLogin(handler.Unfollow))
	cmds.Register("following", app.RequireLogin(handler.Following))
	cmds.Register("browse", app.RequireLogin(handler.Browse))

	if len(os.Args) < 2 {
		fmt.Println("Usage: gator <command> [args]")
		os.Exit(1)
	}

	args := os.Args[1:]
	err = cmds.Run(s, app.Command{Name: args[0], Args: args[1:]})
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

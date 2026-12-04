// Command sshfixture runs a throwaway SSH server for trying sshterm without a
// machine to connect to: a shell that answers with what it is told, a file
// root to browse, and forwards in both directions. It prints where it listens
// and keeps serving until it is killed.
//
//	go run ./cmd/sshfixture -root .
//	sshterm -host 127.0.0.1 -port 2222 -user test -password test -insecure-hostkey
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"

	"golang.org/x/crypto/ssh"

	"sshterm/internal/sshfixture"
)

func main() {
	var (
		o    sshfixture.Options
		addr = flag.String("addr", "127.0.0.1:0", "address to listen on; port 0 takes a free one")
		bare = flag.Bool("quiet", false, "print only the address, for scripts")
	)
	flag.StringVar(&o.User, "user", "test", "user name to accept")
	flag.StringVar(&o.Password, "password", "test", "password to accept")
	flag.StringVar(&o.Root, "root", "", "directory to serve over SFTP; empty makes a temporary one")
	flag.StringVar(&o.Banner, "banner", "", "message the shell prints first")
	flag.Parse()

	o.Addr = *addr
	srv, err := sshfixture.Start(o)
	if err != nil {
		log.Fatalf("sshfixture: %v", err)
	}
	defer srv.Close()

	if *bare {
		fmt.Println(srv.Addr())
	} else {
		fmt.Printf("sshfixture listening on %s\n", srv.Addr())
		fmt.Printf("  user     %s\n", o.User)
		fmt.Printf("  password %s\n", o.Password)
		fmt.Printf("  host key %s\n", string(ssh.MarshalAuthorizedKey(srv.HostKey())))
	}
	os.Stdout.Sync()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	<-stop
}

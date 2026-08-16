package main

import (
	"flag"
	"fmt"

	"github.com/kkye69/docvault/internal/vault"
	"github.com/kkye69/docvault/internal/web"
)

func main() {
	addr := flag.String("addr", ":8080", "监听地址")
	flag.Parse()

	v := vault.New()
	srv := web.New(v)
	fmt.Printf("docvault 监听 %s\n", *addr)
	if err := srv.Listen(*addr); err != nil {
		fmt.Fprintf(flag.CommandLine.Output(), "服务挂了: %v\n", err)
	}
}
